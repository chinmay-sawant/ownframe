package page

import (
	"context"
	stdhtml "html"
	"strings"
	"time"

	"github.com/chinmay-sawant/blinkless/css"
	"github.com/chinmay-sawant/ownframe/internal/page/draw"
	"github.com/chinmay-sawant/ownframe/internal/page/patch"
	"github.com/chinmay-sawant/ownframe/internal/render"
)

const (
	maxSubtreeReusePatches = 64
	minLargeDocForRatioCap = 4096
	initialScannerStackCap = 16
	initialAttrMapCap      = 4
	minIDOpenTagLen        = len("<a id=b>") - 1
	htmlCommentOpenLen     = len("<!--")
	htmlCommentCloseLen    = len("-->")
	htmlCloseTagPrefixLen  = len("</")
)

type subtreePatchPlan struct {
	patches   []ElementPatch
	relayouts []string
	source    string
}

type recordedSubtreePatch struct {
	id        string
	openStart int
	edits     []ElementEdit
	ancestors []string
	// nextStart and nextEnd bound the replaced content in the newer source.
	// Both are zero for an attribute patch.
	nextStart, nextEnd int
}

// tryPrepareSubtreeReuse checks whether a Redraw whose synced HTML changed can
// apply targeted ID-subtree edits to the cached tree and re-cascade once
// instead of reparsing and recascading the entire document.
func tryPrepareSubtreeReuse(
	ctx context.Context,
	p *Page,
	track bool,
	source string,
	state render.State,
) (*css.Document, *subtreePatchPlan, bool) {
	if !canAttemptSubtreeReuse(p, source, state) {
		return nil, nil, false
	}

	ds := draw.Clock(track)
	recorded, ok := p.labels.diff(p.committedSource, source)
	if !ok || len(recorded) == 0 {
		return nil, nil, false
	}

	patches, relayouts := buildSubtreePatches(recorded)
	if len(patches) == 0 || len(relayouts) == 0 {
		return nil, nil, false
	}

	clear(p.hoverScopes)
	p.tickMutated.Store(true)

	touched := make([]bool, len(patches))
	changed := false
	for i := range patches {
		did, err := patch.Apply(p.cache, patches[i].ID, patches[i].Edits)
		if err != nil {
			if changed || did {
				rollbackPatch(p)
			}
			return nil, nil, false
		}
		if did {
			touched[i] = true
			changed = true
		}
	}
	if !changed {
		return nil, nil, false
	}

	// Only relayout IDs that actually had edits applied.
	activeRelayouts := filterTouchedRelayouts(patches, touched, relayouts)
	if len(activeRelayouts) == 0 {
		rollbackPatch(p)
		return nil, nil, false
	}

	styled, err := p.cache.RelayoutFor(ctx, p.width, p.height, state)
	if err != nil {
		rollbackPatch(p)
		return nil, nil, false
	}

	draw.Note(track, &p.stats.styleTime, ds)
	return styled, &subtreePatchPlan{
		patches:   patches,
		relayouts: activeRelayouts,
		source:    source,
	}, true
}

// retainForUpdates turns retained layout on for a page whose committed HTML
// changed in a way subtree reuse can patch, or whose pointer moved to another
// box on a sheet that styles :hover. It runs before the render state is
// built, so this redraw lays out retained and the next one can patch. A page
// that never changes that way keeps paying nothing.
func retainForUpdates(p *Page, source string) {
	if p.retainState || !p.hasLast || p.draw.Display == nil || p.draw.FallbackDisplay != nil {
		return
	}
	if p.committedSource == "" || subtreeCSSRisky(p) {
		return
	}
	if p.statePseudos.Hover && p.HoverID() != p.last.Hover {
		p.retainState = true
		return
	}
	if p.committedSource == source {
		return
	}
	if recorded, ok := diffIDSubtrees(p.committedSource, source); ok && len(recorded) > 0 {
		p.retainState = true
	}
}

func canAttemptSubtreeReuse(p *Page, source string, state render.State) bool {
	if p == nil || p.cache == nil || p.draw.Display == nil || p.draw.FallbackDisplay != nil {
		return false
	}
	if !p.retainState || !p.lastRetain || p.restampRedraw || !p.hasLast {
		return false
	}
	if p.committedSource == "" || p.committedSource == source {
		return false
	}
	if p.width != p.last.Width || p.height != p.last.Height {
		return false
	}
	if p.imagesRev != p.last.Images || themeChanged(p, state) {
		return false
	}
	if p.cullWindow && (p.cullTop != p.lastCullTop || p.cullBottom != p.lastCullBottom) {
		return false
	}
	if _, ok := spliceBase(p); !ok {
		return false
	}
	prevState := render.State{Hover: p.last.Hover, Active: p.last.Active, Focus: p.last.Focus}
	if !state.SameStyleState(prevState, p.statePseudos) {
		return false
	}
	return !subtreeCSSRisky(p)
}

func subtreeCSSRisky(p *Page) bool {
	if p.subtreeRiskRev != 0 &&
		p.subtreeRiskRev == p.cacheRev &&
		p.subtreeRiskHash == p.cacheHash &&
		p.subtreeRiskLen == p.cacheLen &&
		p.subtreeRiskTheme == p.themeSrc {
		return p.subtreeRisky
	}

	risky := hasEscapingSubtreeCSS(p.themeSrc) || hasEscapingHTMLStyleCSS(p.committedSource)
	if p.cacheRev != 0 {
		p.subtreeRiskRev = p.cacheRev
		p.subtreeRiskHash = p.cacheHash
		p.subtreeRiskLen = p.cacheLen
		p.subtreeRiskTheme = p.themeSrc
		p.subtreeRisky = risky
	}
	return risky
}

// keepSubtreeRisk carries a clean verdict over to the source a subtree patch
// just committed. A patch runs only on a page whose sheets are clean, and it
// never adds, removes, or edits a style element: diffIDSubtrees refuses a
// change inside one and a fragment that holds one.
func keepSubtreeRisk(p *Page) {
	if p.subtreeRiskRev == 0 || p.subtreeRisky {
		return
	}
	p.subtreeRiskRev = p.cacheRev
	p.subtreeRiskHash = p.cacheHash
	p.subtreeRiskLen = p.cacheLen
}

func hasEscapingHTMLStyleCSS(src string) bool {
	pos := 0
	for {
		idx := indexFold(src[pos:], "<style")
		if idx < 0 {
			return false
		}
		tagStart := pos + idx
		openEnd, _, ok := findTagEnd(src, tagStart)
		if !ok {
			return true
		}
		closeStart, closeEnd, ok := findRawTextClose(src, openEnd, "style")
		if !ok {
			return true
		}
		if hasEscapingSubtreeCSS(src[openEnd:closeStart]) {
			return true
		}
		pos = closeEnd
	}
}

// hasEscapingSubtreeCSS reports whether cssText uses selectors or counters that
// can affect layout or styling outside a mutated #id element's subtree.
func hasEscapingSubtreeCSS(cssText string) bool {
	if cssText == "" {
		return false
	}
	const (
		modeSelector = iota
		modeBlock
		modeComment
		modeSingle
		modeDouble
	)
	mode := modeSelector
	prevMode := modeSelector
	blockDepth := 0

	for i := 0; i < len(cssText); {
		c := cssText[i]
		switch mode {
		case modeComment:
			if c == '*' && i+1 < len(cssText) && cssText[i+1] == '/' {
				mode = prevMode
				i += 2
				continue
			}
			i++
		case modeSingle:
			if c == '\\' {
				i += 2
				continue
			}
			if c == '\'' {
				mode = prevMode
			}
			i++
		case modeDouble:
			if c == '\\' {
				i += 2
				continue
			}
			if c == '"' {
				mode = prevMode
			}
			i++
		case modeBlock:
			switch {
			case c == '/' && i+1 < len(cssText) && cssText[i+1] == '*':
				prevMode, mode = modeBlock, modeComment
				i += 2
			case c == '\'':
				prevMode, mode = modeBlock, modeSingle
				i++
			case c == '"':
				prevMode, mode = modeBlock, modeDouble
				i++
			case c == '{':
				blockDepth++
				i++
			case c == '}':
				blockDepth--
				if blockDepth <= 0 {
					blockDepth = 0
					mode = modeSelector
				}
				i++
			case (c == 'c' || c == 'C') && (matchFoldAt(cssText, i, "counter-reset") ||
				matchFoldAt(cssText, i, "counter-increment") ||
				matchFoldAt(cssText, i, "counter(") ||
				matchFoldAt(cssText, i, "counters(")):
				return true
			default:
				i++
			}
		default: // modeSelector
			switch {
			case c == '/' && i+1 < len(cssText) && cssText[i+1] == '*':
				prevMode, mode = modeSelector, modeComment
				i += 2
			case c == '\'':
				prevMode, mode = modeSelector, modeSingle
				i++
			case c == '"':
				prevMode, mode = modeSelector, modeDouble
				i++
			case c == '{':
				blockDepth = 1
				mode = modeBlock
				i++
			case c == '+' || c == '~':
				return true
			case c == ':' && (matchFoldAt(cssText, i+1, "has(") || matchFoldAt(cssText, i+1, "empty")):
				return true
			default:
				i++
			}
		}
	}
	return false
}

func commitSubtreeRedrawDisplay(
	p *Page,
	display *Display,
	plan *subtreePatchPlan,
	previous, executed string,
	drawStart time.Time,
	state render.State,
) {
	p.commitRoots = append([]string{}, plan.relayouts...)
	paintOnly := p.draw.Display != nil && display != nil && sameBoxList(p.draw.Display.Boxes, display.Boxes)
	if paintOnly {
		carryDisplayDeclarations(p, p.draw.Display, display)
	}
	captures := captureTransitions(p, p.draw.Display, display)
	prev := adoptSplicedPatch(p, display, paintOnly)
	p.stats.lastDraw = time.Since(drawStart)
	bindMotion(p, prev, display)
	bindTransitions(p, captures)
	if prev != nil && prev != display {
		releaseDisplay(p, prev)
	}
	remember(p, state)
	commitAccessibilityChanges(p, previous, executed, plan)
	applyPending(p)
	runAfterRedraw(p)
}

func buildSubtreePatches(recorded []recordedSubtreePatch) ([]ElementPatch, []string) {
	byID := make(map[string]int, len(recorded))
	patches := make([]ElementPatch, 0, len(recorded))
	patchedSet := make(map[string]bool, len(recorded))

	for _, rec := range recorded {
		if idx, ok := byID[rec.id]; ok {
			patches[idx].Edits = append(patches[idx].Edits, rec.edits...)
		} else {
			byID[rec.id] = len(patches)
			patches = append(patches, ElementPatch{
				ID:    rec.id,
				Edits: append([]ElementEdit(nil), rec.edits...),
			})
			patchedSet[rec.id] = true
		}
	}

	relayouts := make([]string, 0, len(patches))
	seenRelayout := make(map[string]bool, len(patches))
	for _, rec := range recorded {
		if seenRelayout[rec.id] {
			continue
		}
		coveredByAncestor := false
		for _, ancID := range rec.ancestors {
			if patchedSet[ancID] {
				coveredByAncestor = true
				break
			}
		}
		if !coveredByAncestor {
			seenRelayout[rec.id] = true
			relayouts = append(relayouts, rec.id)
		}
	}
	return patches, relayouts
}

func filterTouchedRelayouts(patches []ElementPatch, touched []bool, relayouts []string) []string {
	touchedIDs := make(map[string]bool, len(patches))
	for i := range patches {
		if touched[i] {
			touchedIDs[patches[i].ID] = true
		}
	}
	out := make([]string, 0, len(relayouts))
	for _, id := range relayouts {
		if touchedIDs[id] {
			out = append(out, id)
		}
	}
	return out
}

type openTagElem struct {
	tag       string
	id        string
	openStart int
	openEnd   int
	nOpenEnd  int
	inSVG     bool
}

type htmlAttr struct {
	name  string
	value string
}

type scanState uint8

const (
	scanContent scanState = iota
	scanOpenTag
	scanUnsafe
)

type htmlScanner struct {
	src   string
	pos   int
	stack []openTagElem
}

func (s *htmlScanner) advanceTo(limit, delta int) (scanState, int) {
	for s.pos < limit {
		rel := strings.IndexByte(s.src[s.pos:limit], '<')
		if rel < 0 {
			s.pos = limit
			return scanContent, 0
		}
		lt := s.pos + rel
		if lt+1 >= len(s.src) {
			return scanUnsafe, 0
		}

		nextChar := s.src[lt+1]
		switch {
		case nextChar == '!':
			if strings.HasPrefix(s.src[lt:], "<!--") {
				endRel := strings.Index(s.src[lt+htmlCommentOpenLen:], "-->")
				if endRel < 0 {
					return scanUnsafe, 0
				}
				end := lt + htmlCommentOpenLen + endRel + htmlCommentCloseLen
				if end > limit {
					return scanContent, 0
				}
				s.pos = end
				continue
			}
			endRel := strings.IndexByte(s.src[lt+2:], '>')
			if endRel < 0 {
				return scanUnsafe, 0
			}
			end := lt + 2 + endRel + 1
			if end > limit {
				return scanUnsafe, 0
			}
			s.pos = end
		case nextChar == '?':
			endRel := strings.IndexByte(s.src[lt+2:], '>')
			if endRel < 0 {
				return scanUnsafe, 0
			}
			end := lt + 2 + endRel + 1
			if end > limit {
				return scanUnsafe, 0
			}
			s.pos = end
		case nextChar == '/':
			endRel := strings.IndexByte(s.src[lt+2:], '>')
			if endRel < 0 {
				return scanUnsafe, 0
			}
			end := lt + 2 + endRel + 1
			if end > limit {
				return scanContent, 0
			}
			closeTag := readTagNameLower(s.src[lt+2 : end-1])
			s.popMatching(closeTag)
			s.pos = end
		case isASCIIAlpha(nextChar):
			openEnd, selfClosing, ok := findTagEnd(s.src, lt)
			if !ok {
				return scanUnsafe, 0
			}
			if openEnd > limit {
				return scanOpenTag, lt
			}
			tag := readTagNameLower(s.src[lt+1 : openEnd-1])
			if isRawTextTag(tag) {
				_, closeEnd, ok := findRawTextClose(s.src, openEnd, tag)
				if !ok || closeEnd > limit {
					return scanUnsafe, 0
				}
				s.pos = closeEnd
				continue
			}
			inSVG := len(s.stack) > 0 && s.stack[len(s.stack)-1].inSVG
			if isVoidHTMLTag(tag) || (inSVG && selfClosing) {
				s.pos = openEnd
				continue
			}
			id := extractOpenTagID(s.src[lt:openEnd])
			s.stack = append(s.stack, openTagElem{
				tag:       tag,
				id:        id,
				openStart: lt,
				openEnd:   openEnd,
				nOpenEnd:  openEnd + delta,
				inSVG:     inSVG || tag == "svg",
			})
			s.pos = openEnd
		default:
			s.pos = lt + 1
		}
	}
	return scanContent, 0
}

func (s *htmlScanner) popMatching(tag string) {
	for i := len(s.stack) - 1; i >= 0; i-- {
		if s.stack[i].tag == tag {
			s.stack = s.stack[:i]
			return
		}
	}
}

func (s *htmlScanner) innermostIDIndex() int {
	for i := len(s.stack) - 1; i >= 0; i-- {
		if s.stack[i].id != "" {
			return i
		}
	}
	return -1
}

func (s *htmlScanner) ancestorIDs(idx int) []string {
	var ids []string
	for i := 0; i < idx; i++ {
		if s.stack[i].id != "" {
			ids = append(ids, s.stack[i].id)
		}
	}
	return ids
}

func diffIDSubtrees(prev, next string) ([]recordedSubtreePatch, bool) {
	sc := htmlScanner{src: prev, stack: make([]openTagElem, 0, initialScannerStackCap)}
	var patches []recordedSubtreePatch

	pi, ni := 0, 0
	for pi < len(prev) || ni < len(next) {
		common := commonPrefixLen(prev[pi:], next[ni:])
		pi += common
		ni += common
		if pi == len(prev) && ni == len(next) {
			break
		}
		if pi >= len(prev) || ni >= len(next) {
			return nil, false
		}

		delta := ni - pi
		state, pOpenStart := sc.advanceTo(pi, delta)
		if state == scanUnsafe {
			return nil, false
		}

		if state == scanOpenTag {
			nOpenStart := pOpenStart + delta
			pOpenEnd, pSelfClose, ok1 := findTagEnd(prev, pOpenStart)
			nOpenEnd, nSelfClose, ok2 := findTagEnd(next, nOpenStart)
			if ok1 && ok2 {
				pTag, pAttrs, pID, ok1 := parseOpenTag(prev[pOpenStart:pOpenEnd])
				nTag, nAttrs, nID, ok2 := parseOpenTag(next[nOpenStart:nOpenEnd])
				if ok1 && ok2 && pTag == nTag && pID != "" && pID == nID && pSelfClose == nSelfClose && !isDisallowedElementTag(pTag) {
					attrEdits := diffAttributes(pAttrs, nAttrs)
					if len(attrEdits) > 0 {
						if len(patches) >= maxSubtreeReusePatches {
							return nil, false
						}
						patches = append(patches, recordedSubtreePatch{
							id:        pID,
							openStart: pOpenStart,
							edits:     attrEdits,
							ancestors: sc.ancestorIDs(len(sc.stack)),
						})
					}
					inSVG := len(sc.stack) > 0 && sc.stack[len(sc.stack)-1].inSVG
					if !isVoidHTMLTag(pTag) && (!inSVG || !pSelfClose) {
						sc.stack = append(sc.stack, openTagElem{
							tag:       pTag,
							id:        pID,
							openStart: pOpenStart,
							openEnd:   pOpenEnd,
							nOpenEnd:  nOpenEnd,
							inSVG:     inSVG || pTag == "svg",
						})
					}
					sc.pos = pOpenEnd
					pi = pOpenEnd
					ni = nOpenEnd
					continue
				}
			}
			// Open tag changed its tag name, ID, turned into a closing tag, or
			// belongs to an un-ID'd element: fall through to patch the
			// innermost enclosing ID container.
		}

		ancIdx := sc.innermostIDIndex()
		if ancIdx < 0 {
			return nil, false
		}
		anc := sc.stack[ancIdx]
		if isDisallowedElementTag(anc.tag) || anc.inSVG {
			return nil, false
		}

		pCloseStart, pCloseEnd, ok1 := findClosingTag(prev, anc.openEnd, anc.tag, anc.inSVG)
		nCloseStart, nCloseEnd, ok2 := findClosingTag(next, anc.nOpenEnd, anc.tag, anc.inSVG)
		if !ok1 || !ok2 {
			return nil, false
		}

		prevInner := prev[anc.openEnd:pCloseStart]
		nextInner := next[anc.nOpenEnd:nCloseStart]
		if tooLargeForReuse(next, nextInner) {
			return nil, false
		}
		if containsDisallowedFragmentTag(prevInner) || containsDisallowedFragmentTag(nextInner) {
			return nil, false
		}

		// Any earlier patch recorded inside this container is subsumed by its
		// full inner replacement.
		kept := patches[:0]
		for _, p := range patches {
			if p.openStart < anc.openEnd {
				kept = append(kept, p)
			}
		}
		patches = kept
		if len(patches) >= maxSubtreeReusePatches {
			return nil, false
		}

		patches = append(patches, recordedSubtreePatch{
			id:        anc.id,
			openStart: anc.openEnd,
			edits:     []ElementEdit{contentEdit(nextInner)},
			ancestors: sc.ancestorIDs(ancIdx),
			nextStart: anc.nOpenEnd,
			nextEnd:   nCloseStart,
		})

		sc.stack = sc.stack[:ancIdx]
		sc.pos = pCloseEnd
		pi = pCloseEnd
		ni = nCloseEnd
	}

	if len(patches) == 0 {
		return nil, false
	}

	// Ensure no patched ID is duplicated in either source.
	ids := make(map[string]int, len(patches))
	for _, rec := range patches {
		if rec.id == "" {
			return nil, false
		}
		ids[rec.id] = 0
	}
	if hasDuplicateAttrID(prev, ids) || hasDuplicateAttrID(next, ids) {
		return nil, false
	}

	return patches, true
}

func commonPrefixLen(a, b string) int {
	n := min(len(a), len(b))
	i := 0
	for i+64 <= n && a[i:i+64] == b[i:i+64] {
		i += 64
	}
	for i < n && a[i] == b[i] {
		i++
	}
	return i
}

func findTagEnd(src string, lt int) (end int, selfClosing, ok bool) {
	i := lt + 1
	if i >= len(src) || !isASCIIAlpha(src[i]) {
		return 0, false, false
	}
	var quote byte
	for i < len(src) {
		c := src[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			i++
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
			i++
		case '>':
			selfClosing = i > lt+1 && src[i-1] == '/'
			return i + 1, selfClosing, true
		default:
			i++
		}
	}
	return 0, false, false
}

func findRawTextClose(src string, start int, tag string) (closeStart, closeEnd int, ok bool) {
	i := start
	for i < len(src) {
		rel := strings.IndexByte(src[i:], '<')
		if rel < 0 {
			return 0, 0, false
		}
		lt := i + rel
		if lt+htmlCloseTagPrefixLen+len(tag) <= len(src) && src[lt+1] == '/' && matchFoldAt(src, lt+htmlCloseTagPrefixLen, tag) {
			after := lt + htmlCloseTagPrefixLen + len(tag)
			if after < len(src) && (src[after] == '>' || isHTMLSpace(src[after])) {
				endRel := strings.IndexByte(src[after:], '>')
				if endRel < 0 {
					return 0, 0, false
				}
				return lt, after + endRel + 1, true
			}
		}
		i = lt + 1
	}
	return 0, 0, false
}

func findClosingTag(src string, start int, targetTag string, inSVG bool) (closeStart, closeEnd int, ok bool) {
	depth := 1
	svgDepth := 0
	if inSVG {
		svgDepth = 1
	}
	i := start
	for i < len(src) {
		rel := strings.IndexByte(src[i:], '<')
		if rel < 0 {
			return 0, 0, false
		}
		lt := i + rel
		if lt+1 >= len(src) {
			return 0, 0, false
		}
		nextChar := src[lt+1]
		switch {
		case nextChar == '!':
			if strings.HasPrefix(src[lt:], "<!--") {
				endRel := strings.Index(src[lt+htmlCommentOpenLen:], "-->")
				if endRel < 0 {
					return 0, 0, false
				}
				i = lt + htmlCommentOpenLen + endRel + htmlCommentCloseLen
				continue
			}
			endRel := strings.IndexByte(src[lt+2:], '>')
			if endRel < 0 {
				return 0, 0, false
			}
			i = lt + 2 + endRel + 1
		case nextChar == '?':
			endRel := strings.IndexByte(src[lt+2:], '>')
			if endRel < 0 {
				return 0, 0, false
			}
			i = lt + 2 + endRel + 1
		case nextChar == '/':
			endRel := strings.IndexByte(src[lt+2:], '>')
			if endRel < 0 {
				return 0, 0, false
			}
			end := lt + 2 + endRel + 1
			closeTag := readTagNameLower(src[lt+2 : end-1])
			if closeTag == "svg" && svgDepth > 0 {
				svgDepth--
			}
			if closeTag == targetTag {
				depth--
				if depth == 0 {
					return lt, end, true
				}
			}
			i = end
		case isASCIIAlpha(nextChar):
			openEnd, selfClosing, ok := findTagEnd(src, lt)
			if !ok {
				return 0, 0, false
			}
			tag := readTagNameLower(src[lt+1 : openEnd-1])
			if isRawTextTag(tag) {
				_, cEnd, ok := findRawTextClose(src, openEnd, tag)
				if !ok {
					return 0, 0, false
				}
				i = cEnd
				continue
			}
			if !isVoidHTMLTag(tag) && (svgDepth == 0 || !selfClosing) {
				if tag == "svg" {
					svgDepth++
				}
				if tag == targetTag {
					depth++
				}
			}
			i = openEnd
		default:
			i = lt + 1
		}
	}
	return 0, 0, false
}

func parseOpenTag(tagHTML string) (tag string, attrs []htmlAttr, id string, ok bool) {
	if len(tagHTML) < 3 || tagHTML[0] != '<' || tagHTML[len(tagHTML)-1] != '>' {
		return "", nil, "", false
	}
	body := tagHTML[1 : len(tagHTML)-1]
	if len(body) > 0 && body[len(body)-1] == '/' {
		body = body[:len(body)-1]
	}
	i := 0
	for i < len(body) && isTagNameChar(body[i]) {
		i++
	}
	if i == 0 {
		return "", nil, "", false
	}
	tag = asciiLower(body[:i])
	seen := make(map[string]bool, initialAttrMapCap)

	for i < len(body) {
		for i < len(body) && (isHTMLSpace(body[i]) || body[i] == '/') {
			i++
		}
		if i >= len(body) {
			break
		}
		nameStart := i
		for i < len(body) && !isHTMLSpace(body[i]) && body[i] != '=' && body[i] != '/' {
			i++
		}
		if i == nameStart {
			i++
			continue
		}
		name := asciiLower(body[nameStart:i])
		for i < len(body) && isHTMLSpace(body[i]) {
			i++
		}
		val := ""
		if i < len(body) && body[i] == '=' {
			i++
			for i < len(body) && isHTMLSpace(body[i]) {
				i++
			}
			if i < len(body) && (body[i] == '"' || body[i] == '\'') {
				q := body[i]
				i++
				vStart := i
				for i < len(body) && body[i] != q {
					i++
				}
				val = unescapeAttr(body[vStart:i])
				if i < len(body) {
					i++
				}
			} else {
				vStart := i
				for i < len(body) && !isHTMLSpace(body[i]) {
					i++
				}
				val = unescapeAttr(body[vStart:i])
			}
		}
		if !seen[name] {
			seen[name] = true
			attrs = append(attrs, htmlAttr{name: name, value: val})
			if name == "id" {
				id = val
			}
		}
	}
	return tag, attrs, id, true
}

func extractOpenTagID(tagHTML string) string {
	// Fast scan for the first id attribute without allocating attribute maps/slices.
	if len(tagHTML) < minIDOpenTagLen {
		return ""
	}
	body := tagHTML[1 : len(tagHTML)-1]
	if len(body) > 0 && body[len(body)-1] == '/' {
		body = body[:len(body)-1]
	}
	i := 0
	for i < len(body) && isTagNameChar(body[i]) {
		i++
	}
	for i < len(body) {
		for i < len(body) && (isHTMLSpace(body[i]) || body[i] == '/') {
			i++
		}
		if i >= len(body) {
			break
		}
		nameStart := i
		for i < len(body) && !isHTMLSpace(body[i]) && body[i] != '=' && body[i] != '/' {
			i++
		}
		if i == nameStart {
			i++
			continue
		}
		isID := i-nameStart == 2 &&
			(body[nameStart] == 'i' || body[nameStart] == 'I') &&
			(body[nameStart+1] == 'd' || body[nameStart+1] == 'D')
		for i < len(body) && isHTMLSpace(body[i]) {
			i++
		}
		if i < len(body) && body[i] == '=' {
			i++
			for i < len(body) && isHTMLSpace(body[i]) {
				i++
			}
			var raw string
			if i < len(body) && (body[i] == '"' || body[i] == '\'') {
				q := body[i]
				i++
				vStart := i
				for i < len(body) && body[i] != q {
					i++
				}
				raw = body[vStart:i]
				if i < len(body) {
					i++
				}
			} else {
				vStart := i
				for i < len(body) && !isHTMLSpace(body[i]) {
					i++
				}
				raw = body[vStart:i]
			}
			if isID {
				return unescapeAttr(raw)
			}
		} else if isID {
			return ""
		}
	}
	return ""
}

func diffAttributes(prevAttrs, nextAttrs []htmlAttr) []ElementEdit {
	var edits []ElementEdit
	for _, na := range nextAttrs {
		if na.name == "id" {
			continue
		}
		found := false
		changed := false
		for _, pa := range prevAttrs {
			if pa.name == na.name {
				found = true
				changed = pa.value != na.value
				break
			}
		}
		if !found || changed {
			edits = append(edits, ElementEdit{Attribute: na.name, Value: na.value})
		}
	}
	for _, pa := range prevAttrs {
		if pa.name == "id" {
			continue
		}
		stillPresent := false
		for _, na := range nextAttrs {
			if na.name == pa.name {
				stillPresent = true
				break
			}
		}
		if !stillPresent {
			edits = append(edits, ElementEdit{RemoveAttribute: pa.name})
		}
	}
	return edits
}

func containsDisallowedFragmentTag(frag string) bool {
	if !strings.ContainsRune(frag, '<') {
		return false
	}
	pos := 0
	for {
		rel := strings.IndexByte(frag[pos:], '<')
		if rel < 0 {
			return false
		}
		i := pos + rel + 1
		if i >= len(frag) {
			return false
		}
		if frag[i] == '/' {
			i++
		}
		start := i
		for i < len(frag) && isTagNameChar(frag[i]) {
			i++
		}
		if i > start {
			tag := asciiLower(frag[start:i])
			if isDisallowedElementTag(tag) || tag == "svg" {
				return true
			}
		}
		pos = i
	}
}

// hasDuplicateAttrID reports whether any key of ids is written as an id
// attribute more than once in src, in one pass whatever the number of ids. It
// also reports true for a non-lowercase "ID=" spelling, to fall back
// conservatively. The counts in ids are overwritten.
func hasDuplicateAttrID(src string, ids map[string]int) bool {
	for id := range ids {
		ids[id] = 0
	}
	seen := func(id string) bool {
		count, wanted := ids[id]
		if wanted {
			ids[id] = count + 1
		}
		return wanted && count > 0
	}
	const n = len("id")
	for pos := 0; ; {
		rel := strings.IndexByte(src[pos:], '=')
		if rel < 0 {
			return false
		}
		eq := pos + rel
		pos = eq + 1
		if eq < n || !matchFoldAt(src, eq-n, "id") {
			continue
		}
		if src[eq-n:eq] != "id" {
			return true
		}
		if (eq > n && !isHTMLSpace(src[eq-n-1])) || pos == len(src) {
			continue
		}
		value := src[pos:]
		if quote := value[0]; quote == '"' || quote == '\'' {
			if end := strings.IndexByte(value[1:], quote); end >= 0 && seen(value[1:end+1]) {
				return true
			}
			continue
		}
		if end := strings.IndexAny(value, " \t\n\r\f>"); end >= 0 {
			value = value[:end]
		}
		bare, _, slashed := strings.Cut(value, "/")
		if seen(value) || (slashed && seen(bare)) {
			return true
		}
	}
}

func unescapeAttr(raw string) string {
	if !strings.ContainsRune(raw, '&') {
		return raw
	}
	return stdhtml.UnescapeString(raw)
}

func readTagNameLower(inside string) string {
	i := 0
	for i < len(inside) && isHTMLSpace(inside[i]) {
		i++
	}
	start := i
	for i < len(inside) && isTagNameChar(inside[i]) {
		i++
	}
	return asciiLower(inside[start:i])
}

func isDisallowedElementTag(tag string) bool {
	switch tag {
	case "html", "head", "body", "style", "link", "script", "meta", "base", "title",
		"input", "textarea", "select", "option", "xmp":
		return true
	default:
		return false
	}
}

func isRawTextTag(tag string) bool {
	switch tag {
	case "style", "script", "textarea", "title", "xmp":
		return true
	default:
		return false
	}
}

func isVoidHTMLTag(tag string) bool {
	switch tag {
	case "area", "base", "br", "col", "embed", "hr", "img", "input",
		"link", "meta", "param", "source", "track", "wbr":
		return true
	default:
		return false
	}
}

func isHTMLSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f'
}

func isASCIIAlpha(c byte) bool {
	return ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
}

func isTagNameChar(c byte) bool {
	return isASCIIAlpha(c) || ('0' <= c && c <= '9') || c == '-' || c == '_' || c == ':'
}

func asciiLower(s string) string {
	for i := 0; i < len(s); i++ {
		if 'A' <= s[i] && s[i] <= 'Z' {
			b := []byte(s)
			for j := i; j < len(b); j++ {
				if 'A' <= b[j] && b[j] <= 'Z' {
					b[j] += 'a' - 'A'
				}
			}
			return string(b)
		}
	}
	return s
}

func matchFoldAt(s string, i int, prefix string) bool {
	if i < 0 || len(s)-i < len(prefix) {
		return false
	}
	for j := 0; j < len(prefix); j++ {
		c := s[i+j]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != prefix[j] {
			return false
		}
	}
	return true
}

func indexFold(s, sub string) int {
	if len(sub) == 0 {
		return 0
	}
	if len(sub) > len(s) {
		return -1
	}
	firstLower := sub[0]
	if 'A' <= firstLower && firstLower <= 'Z' {
		firstLower += 'a' - 'A'
	}
	firstUpper := firstLower - ('a' - 'A')
	for i := 0; i <= len(s)-len(sub); i++ {
		c := s[i]
		if c == firstLower || c == firstUpper {
			if matchFoldAt(s, i, sub) {
				return i
			}
		}
	}
	return -1
}
