package gesture

import (
	"strconv"
	"strings"
)

// CursorCandidate is one url() entry of a CSS cursor value.
type CursorCandidate struct {
	Src        string
	HotX, HotY float64
	// HasHotspot is true when the entry spelled its own hotspot.
	HasHotspot bool
}

// ParseCursorImages splits a CSS cursor value, as blinkless exports it in
// Box.Declared["cursor"], into its url() entries in order and the trailing
// keyword. Entries that are not url() (image-set, gradients) are skipped.
// keyword is empty when the value ends in an entry that is not a bare word.
func ParseCursorImages(value string) (cands []CursorCandidate, keyword string) {
	parts := splitTop(value)
	for i, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		if !hasURLPrefix(part) {
			if i == len(parts)-1 && !strings.ContainsAny(part, "( ") {
				keyword = strings.ToLower(part)
			}

			continue
		}

		if c, ok := parseURLEntry(part); ok {
			cands = append(cands, c)
		}
	}

	return cands, keyword
}

// splitTop splits on commas that sit outside parentheses and quotes.
func splitTop(s string) []string {
	var out []string
	depth, start := 0, 0
	var quote byte

	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '(':
			depth++
		case c == ')':
			if depth > 0 {
				depth--
			}
		case c == ',' && depth == 0:
			out = append(out, s[start:i])
			start = i + 1
		}
	}

	return append(out, s[start:])
}

const urlPrefix = "url("

func hasURLPrefix(s string) bool {
	return len(s) >= len(urlPrefix) && strings.EqualFold(s[:len(urlPrefix)], urlPrefix)
}

// hotspotFields is the count of numbers after url(): x then y.
const hotspotFields = 2

// parseURLEntry reads `url(src) [x y]`.
func parseURLEntry(entry string) (CursorCandidate, bool) {
	end := strings.LastIndexByte(entry, ')')
	if end < len(urlPrefix) {
		return CursorCandidate{}, false
	}

	src := strings.TrimSpace(entry[len(urlPrefix):end])
	if len(src) >= 2 && (src[0] == '"' || src[0] == '\'') && src[len(src)-1] == src[0] {
		src = src[1 : len(src)-1]
	}
	if src == "" {
		return CursorCandidate{}, false
	}

	c := CursorCandidate{Src: src}
	rest := strings.Fields(entry[end+1:])
	if len(rest) == hotspotFields {
		x, errX := strconv.ParseFloat(rest[0], 64)
		y, errY := strconv.ParseFloat(rest[1], 64)
		if errX == nil && errY == nil {
			c.HotX, c.HotY, c.HasHotspot = x, y, true
		}
	}

	return c, true
}
