package page

import "strings"

// labelDiff remembers where the last source diff found its one changed
// element, so a label that changes on every frame is found again without
// scanning the tags before it. The zero value remembers nothing.
type labelDiff struct {
	// source is the newer source of that diff. start and end bound the
	// element's content in it.
	source     string
	start, end int
	id         string
	ancestors  []string
}

// diff returns what diffIDSubtrees returns for the same pair.
func (l *labelDiff) diff(prev, next string) ([]recordedSubtreePatch, bool) {
	if rec, ok := l.again(prev, next); ok {
		return []recordedSubtreePatch{rec}, true
	}

	recorded, ok := diffIDSubtrees(prev, next)
	*l = labelDiff{}
	if ok && len(recorded) == 1 && recorded[0].nextEnd > 0 {
		rec := recorded[0]
		*l = labelDiff{source: next, start: rec.nextStart, end: rec.nextEnd, id: rec.id, ancestors: rec.ancestors}
	}

	return recorded, ok
}

// again reports the remembered element when prev is the remembered source and
// every changed byte is in that element's content. The content may hold no tag
// in either source, so the change cannot belong to a child element, and no '='
// in the newer one, so it cannot look like a second id attribute. The id was
// proven unique in prev when it was remembered.
func (l *labelDiff) again(prev, next string) (recordedSubtreePatch, bool) {
	if !sameSourceBytes(prev, l.source) {
		return recordedSubtreePatch{}, false
	}

	start := commonPrefixLen(prev, next)
	same := commonSuffixLen(prev[start:], next[start:])
	if start < l.start || len(prev)-same > l.end || start+same == max(len(prev), len(next)) {
		return recordedSubtreePatch{}, false
	}

	end := l.end + len(next) - len(prev)
	inner := next[l.start:end]
	if strings.IndexByte(prev[l.start:l.end], '<') >= 0 || strings.ContainsAny(inner, "<=") ||
		tooLargeForReuse(next, inner) {
		return recordedSubtreePatch{}, false
	}

	l.source, l.end = next, end

	return recordedSubtreePatch{
		id:        l.id,
		openStart: l.start,
		nextStart: l.start,
		nextEnd:   end,
		edits:     []ElementEdit{contentEdit(inner)},
		ancestors: l.ancestors,
	}, true
}

// tooLargeForReuse reports a content change that covers most of a large page,
// where a full layout costs less than the patch.
func tooLargeForReuse(next, inner string) bool {
	return len(next) > minLargeDocForRatioCap && len(inner) > len(next)/2
}

// contentEdit replaces an element's content with inner, as plain text when the
// parser would read it that way.
func contentEdit(inner string) ElementEdit {
	if inner == "" || !strings.ContainsAny(inner, "<&\r") {
		return ElementEdit{Text: &inner}
	}

	return ElementEdit{InnerHTML: &inner}
}
