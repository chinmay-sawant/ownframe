package page

import (
	"bytes"
	"strings"
)

// maxExecBuffer caps the template scratch buffer one page keeps.
const maxExecBuffer = 1 << 20

// plainBody lets a redraw that changed one label skip the passes that read the
// whole body again. Its strings are template outputs and what was proven about
// them, so nothing has to invalidate them.
type plainBody struct {
	// checked is the last output that passed the DOM limits.
	checked string
	// body also holds no form control and came through the emoji pass
	// unchanged. next is the output of the current redraw when it inherits that
	// from body, and empty otherwise.
	body string
	next string
}

// checkBody applies the DOM limits to one template output. An output that
// differs from a checked one only by plain text has the same tags.
func (b *plainBody) checkBody(body string) error {
	b.next = ""
	if b.checked != "" && plainTextChange(b.checked, body) {
		if sameSourceBytes(b.body, b.checked) {
			b.next = body
		}
		b.checked = body

		return nil
	}

	b.checked = ""
	if err := checkDOMLimits(body); err != nil {
		return err
	}
	b.checked = body

	return nil
}

// plain reports that body needs no control scan and no emoji pass.
func (b *plainBody) plain(body string) bool { return sameSourceBytes(body, b.next) }

// plainTextChange reports whether next is prev with one run of plain bytes
// replaced, at a place where such a run cannot move a tag, comment, or quote
// boundary in either string.
//
// The nearest of < > " ' before the run has to be '>'. A scanner standing
// there is in text, in a comment or a raw text element, or inside a quoted
// value that holds the '>' itself. The run has none of those four bytes, so it
// cannot leave that state, and the tail is read the same way in both strings.
// The only longer token that could form across its edges is the "-->" of a
// comment, which needs the tail to start with '-' or '>'. Bytes outside ASCII
// are refused, because an emoji sequence can span the edge.
func plainTextChange(prev, next string) bool {
	start := commonPrefixLen(prev, next)
	if start == len(prev) && start == len(next) {
		return true
	}

	same := commonSuffixLen(prev[start:], next[start:])
	if !plainBytes(prev[start:len(prev)-same]) || !plainBytes(next[start:len(next)-same]) {
		return false
	}

	if same == 0 || next[len(next)-same] == '-' || next[len(next)-same] == '>' {
		return false
	}

	if start == 0 || prev[start-1] >= asciiEnd {
		return false
	}

	edge := strings.LastIndexAny(prev[:start], `<>"'`)

	return edge >= 0 && prev[edge] == '>'
}

// asciiEnd is the first byte value outside ASCII.
const asciiEnd = 0x80

func plainBytes(s string) bool {
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c >= asciiEnd, c == '<', c == '>', c == '"', c == '\'':
			return false
		}
	}

	return true
}

// commonSuffixLen is the number of equal bytes at the end of a and b.
func commonSuffixLen(a, b string) int {
	n := min(len(a), len(b))
	i := 0
	for i+64 <= n && a[len(a)-i-64:len(a)-i] == b[len(b)-i-64:len(b)-i] {
		i += 64
	}
	for i < n && a[len(a)-i-1] == b[len(b)-i-1] {
		i++
	}

	return i
}

// takeExecBuffer hands out the page's template scratch buffer. The page holds
// none until putExecBuffer, so a template function that redraws the page
// writes into a buffer of its own.
func takeExecBuffer(p *Page, hint int) *bytes.Buffer {
	buf := p.execBuf
	p.execBuf = nil
	if buf == nil {
		buf = &bytes.Buffer{}
	}
	buf.Reset()
	buf.Grow(hint)

	return buf
}

// putExecBuffer keeps buf for the next redraw unless it is large, on its own or
// for the body it just held.
func putExecBuffer(p *Page, buf *bytes.Buffer, used int) {
	if buf.Cap() <= min(maxExecBuffer, 4*used+bytes.MinRead) {
		p.execBuf = buf
	}
}
