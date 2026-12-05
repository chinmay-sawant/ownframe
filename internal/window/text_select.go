package window

import (
	"image/color"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/host"
	"github.com/chinmay-sawant/ownframe/internal/textrun"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// textSelectColor is the translucent Chrome-like highlight tint painted over
// selected page text. NRGBA premultiplies cleanly inside vector.FillRect.
func textSelectColor() color.NRGBA {
	const r, g, b, a = 59, 130, 246, 80

	return color.NRGBA{R: r, G: g, B: b, A: a}
}

const (
	textFallbackAscentRatio  = 0.8
	textFallbackDescentRatio = 0.25
	textLineMergeRatio       = 0.5
	textSpaceGapPx           = 2.0
	textLineScoreWeight      = 1000
	textLineMergeMinPx       = 4
	textMidlineRatio         = 0.5
	textSymbolClass          = 2
)

// textSpan is one selectable DisplayOpText run cached in CSS pixels.
type textSpan struct {
	op      *layout.DisplayOp
	text    string
	runes   int
	x, y    float64 // top-left in CSS pixels (viewport space when fixed, page space otherwise)
	w, h    float64 // size in CSS pixels
	fixed   bool
	clipped bool
	cx, cy  float64 // overflow clip rect in CSS pixels
	cw, ch  float64
}

// textPos identifies a caret boundary inside textSelectState.spans.
type textPos struct {
	span int
	rune int
}

func (a textPos) less(b textPos) bool {
	if a.span != b.span {
		return a.span < b.span
	}

	return a.rune < b.rune
}

// textSelectState implements Chrome-style page text selection as a lightweight
// GPU overlay over the existing layout.Display. The span index is built lazily
// only when the user interacts with page text and cleared when the display
// content changes, keeping idle and non-selecting frames at zero overhead.
type textSelectState struct {
	display  *layout.Display
	seq      uint64
	layerGen uint64
	pxPerPt  float64
	spans    []textSpan
	built    bool

	active      bool
	dragging    bool
	anchorFixed bool
	anchor      textPos
	focus       textPos
	pressX      float64
	pressY      float64
}

func (ts *textSelectState) clear() {
	ts.active = false
	ts.dragging = false
	ts.anchorFixed = false
	ts.anchor = textPos{}
	ts.focus = textPos{}
}

type spanRef struct {
	text  string
	x, y  float64
	fixed bool
	rune  int
}

func (ts *textSelectState) refFor(pos textPos) (spanRef, bool) {
	if !ts.built || pos.span < 0 || pos.span >= len(ts.spans) {
		return spanRef{}, false
	}
	sp := &ts.spans[pos.span]

	return spanRef{
		text:  sp.text,
		x:     sp.x,
		y:     sp.y,
		fixed: sp.fixed,
		rune:  pos.rune,
	}, true
}

func (ts *textSelectState) matchRef(ref spanRef) (textPos, bool) {
	const posTolerance = 4.0

	bestIdx := -1
	bestDist := math.MaxFloat64
	for i := range ts.spans {
		sp := &ts.spans[i]
		if sp.fixed != ref.fixed || sp.text != ref.text {
			continue
		}
		dx := math.Abs(sp.x - ref.x)
		dy := math.Abs(sp.y - ref.y)
		if dx > posTolerance || dy > posTolerance {
			continue
		}
		if d := dx + dy; d < bestDist {
			bestDist = d
			bestIdx = i
		}
	}
	if bestIdx < 0 {
		return textPos{}, false
	}

	r := max(0, min(ref.rune, ts.spans[bestIdx].runes))

	return textPos{span: bestIdx, rune: r}, true
}

// rebind updates the cached span index after a display change. When no
// selection or drag is active, it only marks the cache stale at zero cost.
// When a selection or drag is active (for example while a blinking caret or
// timer ticks elsewhere on the page via PatchElements), it preserves the
// selection if the anchored text is still present at the same position, and
// clears it on real navigation.
func (ts *textSelectState) rebind(d *layout.Display, seq, layerGen uint64) {
	if !ts.active && !ts.dragging {
		ts.invalidate()
		return
	}

	wasActive := ts.active
	wasDragging := ts.dragging
	wasFixed := ts.anchorFixed
	pressX, pressY := ts.pressX, ts.pressY

	aRef, okA := ts.refFor(ts.anchor)
	fRef, okF := ts.refFor(ts.focus)
	if !okA || !okF || d == nil {
		ts.invalidate()
		return
	}

	ts.invalidate()
	if !ts.ensureIndex(d, seq, layerGen) {
		return
	}

	newAnchor, okA := ts.matchRef(aRef)
	newFocus, okF := ts.matchRef(fRef)
	if !okA || !okF {
		ts.clear()
		return
	}

	ts.anchorFixed = wasFixed
	ts.anchor = newAnchor
	ts.focus = newFocus
	ts.active = wasActive
	ts.dragging = wasDragging
	ts.pressX = pressX
	ts.pressY = pressY
}

func (ts *textSelectState) invalidate() {
	ts.clear()
	ts.display = nil
	ts.seq = 0
	ts.layerGen = 0
	ts.spans = ts.spans[:0]
	ts.built = false
}

func (ts *textSelectState) hasRange() bool {
	return ts.active && ts.built && len(ts.spans) > 0 && ts.anchor != ts.focus
}

func (ts *textSelectState) ordered() (start, end textPos) {
	if ts.anchor.less(ts.focus) {
		return ts.anchor, ts.focus
	}

	return ts.focus, ts.anchor
}

// ensureIndex lazily collects selectable DisplayOpText ops from d once per
// display generation.
func (ts *textSelectState) ensureIndex(d *layout.Display, seq, layerGen uint64) bool {
	if d == nil {
		return false
	}

	if ts.built && ts.display == d && ts.seq == seq && ts.layerGen == layerGen {
		return len(ts.spans) > 0
	}

	ts.clear()
	ts.display = d
	ts.seq = seq
	ts.layerGen = layerGen
	ts.spans = ts.spans[:0]

	pxPerPt := d.PixelPerPoint
	if pxPerPt <= 0 {
		if d.PointsPerPixel > 0 {
			pxPerPt = 1 / d.PointsPerPixel
		} else {
			pxPerPt = 1
		}
	}
	ts.pxPerPt = pxPerPt

	nonSelectable := buildNonSelectableOwners(d.Boxes)

	order := d.Order
	n := len(order)
	if n == 0 {
		n = len(d.Ops)
	}

	for k := 0; k < n; k++ {
		idx := k
		if len(order) != 0 {
			idx = order[k]
		}
		if idx < 0 || idx >= len(d.Ops) {
			continue
		}

		op := &d.Ops[idx]
		if op.Kind != layout.DisplayOpText || op.Text == "" {
			continue
		}

		if idx < len(d.OpOwners) {
			if owner := d.OpOwners[idx]; owner >= 0 && owner < len(nonSelectable) && nonSelectable[owner] {
				continue
			}
		}

		x, y, w, h := textOpCSSBounds(op, pxPerPt)
		if w <= 0 || h <= 0 {
			continue
		}

		sp := textSpan{
			op:    op,
			text:  op.Text,
			runes: utf8.RuneCountInString(op.Text),
			x:     x,
			y:     y,
			w:     w,
			h:     h,
			fixed: op.Fixed,
		}
		if cx, cy, cw, ch, ok := op.OverflowClip(); ok {
			sp.clipped = true
			sp.cx = cx * pxPerPt
			sp.cy = cy * pxPerPt
			sp.cw = cw * pxPerPt
			sp.ch = ch * pxPerPt
		}

		ts.spans = append(ts.spans, sp)
	}

	ts.built = true

	return len(ts.spans) > 0
}

// buildNonSelectableOwners marks boxes that must not participate in page text
// selection: user-select: none, editable form fields, and buttons.
func buildNonSelectableOwners(boxes []layout.Box) []bool {
	if len(boxes) == 0 {
		return nil
	}

	out := make([]bool, len(boxes))
	for i := range boxes {
		for cur, steps := i, 0; cur >= 0 && cur < len(boxes) && steps < len(boxes); steps++ {
			if out[cur] || isBoxNonSelectable(&boxes[cur]) {
				out[i] = true
				break
			}
			cur = boxes[cur].ParentIndex
		}
	}

	return out
}

func isBoxNonSelectable(b *layout.Box) bool {
	if b == nil {
		return false
	}
	if b.Action != "" {
		return true
	}
	if b.Declared != nil {
		for _, prop := range [...]string{"user-select", "-webkit-user-select"} {
			if strings.EqualFold(strings.TrimSpace(b.Declared[prop]), "none") {
				return true
			}
		}
		if strings.EqualFold(strings.TrimSpace(b.Declared["visibility"]), "hidden") {
			return true
		}
		if strings.TrimSpace(b.Declared["opacity"]) == "0" {
			return true
		}
	}
	switch strings.ToLower(b.Tag) {
	case "input", "textarea", "select", "button":
		return true
	}

	return false
}

// isPressSelectable reports whether a pointer press at (px, py) is eligible to
// start a page text selection (not over an editable control, button, action,
// or user-select: none element).
func (s *shell) isPressSelectable(px, py float64) bool {
	if s.display == nil {
		return false
	}

	if fr, ok := s.app.(focusedFieldReader); ok && fr.FocusedField() != "" {
		return false
	}

	box, ok := s.boxAt(px, py)
	if !ok {
		return true
	}

	if box.Action != "" || isBoxNonSelectable(&box) {
		return false
	}

	return true
}

func textOpCSSBounds(op *layout.DisplayOp, pxPerPt float64) (x, y, w, h float64) {
	var ascent float64

	switch {
	case op.Font != nil && op.Font.UnitsPerEm() > 0:
		ascent = float64(op.Font.Ascent()) * op.Size / float64(op.Font.UnitsPerEm())
	case op.H > 0:
		ascent = op.H - op.InkDescent
	default:
		ascent = op.Size * textFallbackAscentRatio
	}

	descent := op.InkDescent
	if descent <= 0 && op.H <= 0 {
		descent = op.Size * textFallbackDescentRatio
	}

	topPt := op.Y - ascent
	botPt := op.Y + descent
	hPt := botPt - topPt
	if op.H > hPt {
		hPt = op.H
	}

	return op.X * pxPerPt, topPt * pxPerPt, op.W * pxPerPt, hPt * pxPerPt
}

// pointForSpan maps page-space (px, py) and viewport-space (vx, vy) into sp's
// coordinate space.
func pointForSpan(sp *textSpan, px, py, vx, vy float64) (float64, float64) {
	if sp.fixed {
		return vx, vy
	}

	return px, py
}

// hitExact returns the span index and rune offset if the point lies directly
// inside a selectable text span (and inside its overflow clip, if any).
func (ts *textSelectState) hitExact(px, py, vx, vy float64) (textPos, bool) {
	// Walk in reverse paint order so top-most (e.g. fixed) text wins.
	for i := len(ts.spans) - 1; i >= 0; i-- {
		sp := &ts.spans[i]
		x, y := pointForSpan(sp, px, py, vx, vy)
		if sp.clipped && (x < sp.cx || x > sp.cx+sp.cw || y < sp.cy || y > sp.cy+sp.ch) {
			continue
		}
		if x >= sp.x && x <= sp.x+sp.w && y >= sp.y && y <= sp.y+sp.h {
			off := textrun.OffsetInOp(sp.op, x-sp.x, ts.pxPerPt)
			return textPos{span: i, rune: off}, true
		}
	}

	return textPos{}, false
}

// hitNearest maps any pointer position (including margins and blank lines) to
// the nearest caret boundary within the requested fixed layer, matching Chrome
// drag-selection feel without ever jumping between scrolling page content and
// fixed chrome (headers/sidebars).
func (ts *textSelectState) hitNearest(px, py, vx, vy float64, fixed bool) (textPos, bool) {
	if len(ts.spans) == 0 {
		return textPos{}, false
	}

	// Exact hit within the same layer first.
	for i := len(ts.spans) - 1; i >= 0; i-- {
		sp := &ts.spans[i]
		if sp.fixed != fixed {
			continue
		}
		x, y := pointForSpan(sp, px, py, vx, vy)
		if sp.clipped && (x < sp.cx || x > sp.cx+sp.cw || y < sp.cy || y > sp.cy+sp.ch) {
			continue
		}
		if x >= sp.x && x <= sp.x+sp.w && y >= sp.y && y <= sp.y+sp.h {
			off := textrun.OffsetInOp(sp.op, x-sp.x, ts.pxPerPt)
			return textPos{span: i, rune: off}, true
		}
	}

	// First check spans whose vertical band contains the pointer.
	bestIdx := -1
	bestDist := math.MaxFloat64
	bestRune := 0

	for i := range ts.spans {
		sp := &ts.spans[i]
		if sp.fixed != fixed {
			continue
		}
		x, y := pointForSpan(sp, px, py, vx, vy)
		if sp.clipped && (y < sp.cy || y > sp.cy+sp.ch) {
			continue
		}
		if y >= sp.y && y <= sp.y+sp.h {
			var dist float64
			var r int
			switch {
			case x < sp.x:
				dist = sp.x - x
				r = 0
			case x > sp.x+sp.w:
				dist = x - (sp.x + sp.w)
				r = sp.runes
			default:
				dist = 0
				r = textrun.OffsetInOp(sp.op, x-sp.x, ts.pxPerPt)
			}
			if dist < bestDist {
				bestDist = dist
				bestIdx = i
				bestRune = r
			}
		}
	}

	if bestIdx >= 0 {
		return textPos{span: bestIdx, rune: bestRune}, true
	}

	// Otherwise snap to the closest line vertically within the same layer.
	for i := range ts.spans {
		sp := &ts.spans[i]
		if sp.fixed != fixed {
			continue
		}
		x, y := pointForSpan(sp, px, py, vx, vy)
		if sp.clipped && (sp.y+sp.h < sp.cy || sp.y > sp.cy+sp.ch) {
			continue
		}

		var dy float64
		var r int
		if y < sp.y {
			dy = sp.y - y
			r = 0
		} else {
			dy = y - (sp.y + sp.h)
			r = sp.runes
		}

		dx := 0.0
		if x < sp.x {
			dx = sp.x - x
		} else if x > sp.x+sp.w {
			dx = x - (sp.x + sp.w)
		}

		score := dy*textLineScoreWeight + dx
		if score < bestDist {
			bestDist = score
			bestIdx = i
			bestRune = r
		}
	}

	if bestIdx < 0 {
		return textPos{}, false
	}

	return textPos{span: bestIdx, rune: bestRune}, true
}

func (ts *textSelectState) beginPress(px, py, vx, vy float64, shift bool) bool {
	if shift && ts.active {
		pos, ok := ts.hitNearest(px, py, vx, vy, ts.anchorFixed)
		if !ok {
			return false
		}
		ts.focus = pos
		ts.dragging = true
		ts.pressX, ts.pressY = px, py
		return true
	}

	// Lock the selection layer to whatever the pointer actually pressed on.
	// Pressing on empty space defaults to unfixed page content so dragging in
	// the page never jumps into fixed headers or sidebars.
	fixed := false
	pos, ok := ts.hitExact(px, py, vx, vy)
	if ok {
		fixed = ts.spans[pos.span].fixed
	} else {
		pos, ok = ts.hitNearest(px, py, vx, vy, false)
		if !ok {
			fixed = true
			pos, ok = ts.hitNearest(px, py, vx, vy, true)
		}
	}
	if !ok {
		ts.clear()
		return false
	}

	ts.anchorFixed = fixed
	ts.anchor = pos
	ts.focus = pos
	ts.active = false
	ts.dragging = true
	ts.pressX, ts.pressY = px, py

	return true
}

func (ts *textSelectState) dragTo(px, py, vx, vy float64) bool {
	if !ts.dragging {
		return false
	}

	if !ts.active && math.Abs(px-ts.pressX) <= clickSlop && math.Abs(py-ts.pressY) <= clickSlop {
		return false
	}

	pos, ok := ts.hitNearest(px, py, vx, vy, ts.anchorFixed)
	if !ok {
		return false
	}

	ts.active = true
	changed := pos != ts.focus
	ts.focus = pos

	return changed
}

func (ts *textSelectState) endDrag() {
	ts.dragging = false
	if ts.anchor == ts.focus {
		ts.active = false
	}
}

func (ts *textSelectState) selectWordAt(px, py, vx, vy float64) bool {
	pos, ok := ts.hitExact(px, py, vx, vy)
	if !ok {
		return false
	}

	runes := []rune(ts.spans[pos.span].text)
	if len(runes) == 0 {
		return false
	}

	idx := pos.rune
	if idx >= len(runes) {
		idx = len(runes) - 1
	}

	cls := runeClass(runes[idx])
	start, end := idx, idx+1
	for start > 0 && runeClass(runes[start-1]) == cls {
		start--
	}
	for end < len(runes) && runeClass(runes[end]) == cls {
		end++
	}

	ts.anchorFixed = ts.spans[pos.span].fixed
	ts.anchor = textPos{span: pos.span, rune: start}
	ts.focus = textPos{span: pos.span, rune: end}
	ts.active = true
	ts.dragging = false

	return true
}

func (ts *textSelectState) selectLineAt(px, py, vx, vy float64) bool {
	pos, ok := ts.hitExact(px, py, vx, vy)
	if !ok {
		return false
	}

	ref := &ts.spans[pos.span]
	first, last := pos.span, pos.span
	for first > 0 && sameVisualLine(&ts.spans[first-1], ref) {
		first--
	}
	for last+1 < len(ts.spans) && sameVisualLine(ref, &ts.spans[last+1]) {
		last++
	}

	ts.anchorFixed = ref.fixed
	ts.anchor = textPos{span: first, rune: 0}
	ts.focus = textPos{span: last, rune: ts.spans[last].runes}
	ts.active = true
	ts.dragging = false

	return true
}

func (ts *textSelectState) selectAll(d *layout.Display, seq, layerGen uint64) bool {
	if !ts.ensureIndex(d, seq, layerGen) {
		return false
	}

	first, last := -1, -1
	fixed := false
	for i := range ts.spans {
		if !ts.spans[i].fixed {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	if first < 0 {
		fixed = true
		first, last = 0, len(ts.spans)-1
	}

	ts.anchorFixed = fixed
	ts.anchor = textPos{span: first, rune: 0}
	ts.focus = textPos{span: last, rune: ts.spans[last].runes}
	ts.active = true
	ts.dragging = false

	return true
}

func runeClass(r rune) int {
	if unicode.IsSpace(r) {
		return 0
	}
	if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
		return 1
	}

	return textSymbolClass
}

func sameVisualLine(a, b *textSpan) bool {
	if a.fixed != b.fixed {
		return false
	}
	tol := max(a.h, b.h) * textLineMergeRatio
	tol = max(tol, textLineMergeMinPx)
	midA := a.y + a.h*textMidlineRatio
	midB := b.y + b.h*textMidlineRatio

	return math.Abs(midA-midB) <= tol
}

// selectedText returns the plain text covered by the current selection,
// joining spans on the same visual line with a space when separated and
// distinct visual lines with a newline.
func (ts *textSelectState) selectedText() string {
	if !ts.hasRange() {
		return ""
	}

	start, end := ts.ordered()
	var b strings.Builder

	var prev *textSpan
	var prevText string

	for i := start.span; i <= end.span; i++ {
		sp := &ts.spans[i]
		if sp.fixed != ts.anchorFixed {
			continue
		}
		r0, r1 := 0, sp.runes
		if i == start.span {
			r0 = start.rune
		}
		if i == end.span {
			r1 = end.rune
		}
		r0 = max(0, min(r0, sp.runes))
		r1 = max(r0, min(r1, sp.runes))
		if r0 == r1 {
			continue
		}

		chunk := sliceRunes(sp.text, r0, r1)
		if prev != nil {
			if sameVisualLine(prev, sp) && sp.x >= prev.x {
				if sp.x-(prev.x+prev.w) > textSpaceGapPx &&
					!endsWithSpace(prevText) && !startsWithSpace(chunk) {
					b.WriteByte(' ')
				}
			} else {
				b.WriteByte('\n')
			}
		}

		b.WriteString(chunk)
		prev = sp
		prevText = chunk
	}

	return b.String()
}

func sliceRunes(s string, start, end int) string {
	if start == 0 && end == utf8.RuneCountInString(s) {
		return s
	}

	runes := []rune(s)
	start = max(0, min(start, len(runes)))
	end = max(start, min(end, len(runes)))

	return string(runes[start:end])
}

func startsWithSpace(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return r != utf8.RuneError && unicode.IsSpace(r)
}

func endsWithSpace(s string) bool {
	r, _ := utf8.DecodeLastRuneInString(s)
	return r != utf8.RuneError && unicode.IsSpace(r)
}

// viewportPoint converts page-space (px, py) to viewport-space CSS pixels.
func (s *shell) viewportPoint(px, py float64) (float64, float64) {
	return px - float64(s.scrollX), py - float64(s.scrollY)
}

// hoverOverSelectableText reports whether the pointer is directly over a
// selectable text span (used to show the I-beam cursor when the app cursor is
// default).
func (s *shell) hoverOverSelectableText(px, py float64) bool {
	if s.display == nil || !s.isPressSelectable(px, py) {
		return false
	}

	if !s.textSel.ensureIndex(s.display, s.seq, s.displayLayerGen) {
		return false
	}

	vx, vy := s.viewportPoint(px, py)
	_, ok := s.textSel.hitExact(px, py, vx, vy)

	return ok
}

// drawTextSelection paints translucent highlight rectangles over the selected
// text runs and notes each painted rect for partial-frame restoration.
func (s *shell) drawTextSelection(screen *ebiten.Image) {
	if !s.textSel.hasRange() || screen == nil {
		return
	}

	bounds := screen.Bounds()
	if bounds.Empty() {
		return
	}

	start, end := s.textSel.ordered()
	for i := start.span; i <= end.span; i++ {
		sp := &s.textSel.spans[i]
		if sp.fixed != s.textSel.anchorFixed {
			continue
		}
		r0, r1 := 0, sp.runes
		if i == start.span {
			r0 = start.rune
		}
		if i == end.span {
			r1 = end.rune
		}
		if r0 >= r1 {
			continue
		}

		x0 := sp.x
		if r0 > 0 {
			x0 += textrun.AdvanceOp(sp.op, r0, s.textSel.pxPerPt)
		}

		x1 := sp.x + sp.w
		if r1 < sp.runes {
			x1 = sp.x + textrun.AdvanceOp(sp.op, r1, s.textSel.pxPerPt)
		}
		if x1 <= x0 {
			continue
		}

		sx := x0
		sy := sp.y
		sw := x1 - x0
		sh := sp.h

		if !sp.fixed {
			sx -= float64(s.scrollX)
			sy -= float64(s.scrollY)
		}

		rect := frameRect(sx, sy, sw, sh)
		if sp.clipped {
			cx := sp.cx
			cy := sp.cy
			if !sp.fixed {
				cx -= float64(s.scrollX)
				cy -= float64(s.scrollY)
			}
			rect = rect.Intersect(frameRect(cx, cy, sp.cw, sp.ch))
		}
		rect = rect.Intersect(bounds)
		if rect.Empty() {
			continue
		}

		vector.FillRect(
			screen,
			float32(rect.Min.X), float32(rect.Min.Y),
			float32(rect.Dx()), float32(rect.Dy()),
			textSelectColor(), false,
		)
		s.frameNote(rect)
	}
}

type focusedFieldReader interface {
	FocusedField() string
}

func (s *shell) hasFocusedEditable() bool {
	fr, ok := s.app.(focusedFieldReader)
	return ok && fr.FocusedField() != ""
}

// beginPageTextSelect starts, extends, or updates page text selection on a
// pointer press. It returns true when page text selection handled the press.
func (s *shell) beginPageTextSelect(px, py float64, count int) bool {
	if !s.isPressSelectable(px, py) {
		s.textSel.clear()
		return false
	}

	if !s.textSel.ensureIndex(s.display, s.seq, s.displayLayerGen) {
		return false
	}

	vx, vy := s.viewportPoint(px, py)
	if count == doubleClickCount {
		return s.textSel.selectWordAt(px, py, vx, vy)
	}
	if count >= tripleClickCount {
		return s.textSel.selectLineAt(px, py, vx, vy)
	}

	return s.textSel.beginPress(px, py, vx, vy, readModifiers().Shift)
}

// applyTextSelectionMenu enables Copy/Select All in an existing context menu
// when page text is selected, or supplies a minimal Copy/Select All menu when
// the page has no custom menu. When no page text is selected, items are
// returned unchanged.
func (s *shell) applyTextSelectionMenu(items []host.MenuItem) []host.MenuItem {
	if !s.textSel.hasRange() {
		return items
	}

	if len(items) == 0 {
		return []host.MenuItem{
			{ID: "copy", Label: "Copy", Enabled: true},
			{ID: "select-all", Label: "Select All", Enabled: true},
		}
	}

	out := make([]host.MenuItem, len(items))
	copy(out, items)
	for i := range out {
		if out[i].ID == "copy" || out[i].ID == "select-all" {
			out[i].Enabled = true
		}
	}

	return out
}
