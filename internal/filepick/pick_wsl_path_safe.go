//go:build linux && !android

package filepick

import (
	"strings"
	"unicode"
)

// safeWindowsPath rejects empty paths, control characters, and Unicode line
// or paragraph separators before a Windows path is reused or converted.
func safeWindowsPath(picked string) bool {
	if picked == "" {
		return false
	}

	for _, r := range picked {
		if unicode.IsControl(r) ||
			unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r) {
			return false
		}
	}

	return true
}

func hasDotSegment(path string) bool {
	for part := range strings.SplitSeq(path, "/") {
		if part == "." || part == ".." {
			return true
		}
	}

	return false
}
