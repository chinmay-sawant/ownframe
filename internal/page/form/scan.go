package form

import "strings"

// HasControls reports whether source may hold form controls. The tag probe
// folds ASCII case, so mixed-case tags such as <Input> count.
func HasControls(source string) bool {
	for _, needle := range []string{"<input", "<textarea", "<select", "<button", "tabindex"} {
		if containsFold(source, needle) {
			return true
		}
	}

	return false
}

// containsFold reports whether s holds the lowercase needle ignoring ASCII
// case. It allocates nothing.
func containsFold(s, needle string) bool {
	n := len(needle)
	for i := 0; i+n <= len(s); i++ {
		if s[i]|0x20 != needle[0] && s[i] != needle[0] {
			continue
		}
		if strings.EqualFold(s[i:i+n], needle) {
			return true
		}
	}

	return false
}

// Scan reads input, textarea, select, and button controls from source.
// A control with an empty id is skipped. Script, style, and comments are not.
func Scan(source string) []Span {
	spans, _ := ScanSingle(source)

	return spans
}

// CloseSpan returns the indexes of the matching close tag, searching from i.
// The first result is the '<' of the close tag. The second is the index after it.
// Both are len(s) when the close tag is missing.
func CloseSpan(s string, i int, tag string) (int, int) {
	n := len(tag)
	for i < len(s) {
		j := strings.Index(s[i:], "</")
		if j < 0 {
			return len(s), len(s)
		}
		i += j
		k := i + CloseTagLen
		for k < len(s) && isSpaceByte(s[k]) {
			k++
		}
		if k+n > len(s) || !strings.EqualFold(s[k:k+n], tag) {
			i += CloseTagLen
			continue
		}
		k += n
		if k < len(s) && !isSpaceByte(s[k]) && s[k] != '>' {
			i += CloseTagLen
			continue
		}
		for k < len(s) && s[k] != '>' {
			k++
		}
		if k < len(s) {
			k++
		}

		return i, k
	}

	return len(s), len(s)
}
