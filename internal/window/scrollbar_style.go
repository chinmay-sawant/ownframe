package window

import (
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/chinmay-sawant/blinkless/layout"
	"golang.org/x/image/colornames"
)

const (
	scrollbarThinThickness  = 5
	scrollGutterDefaultHex  = 0xe2e8f0ff
	rebeccaPurpleHex        = 0x663399ff
	scrollbarColorPairCount = 2
	hexShortRGB             = 3
	hexShortRGBA            = 4
	hexFullRGB              = 6
	hexFullRGBA             = 8
	hexNibbleShift          = 4
	hexBaseTen              = 10
	hexByteMask             = 0xff
	hexShift24              = 24
	hexShift16              = 16
	hexShift8               = 8
	rgbPartsMin             = 3
	rgbPartsMax             = 4
	percentToByteScale      = 2.55
	byteMaxFloat            = 255
)

// scrollbarStyle holds the resolved viewport scrollbar appearance from CSS
// scrollbar-width, scrollbar-color, and scrollbar-gutter declarations.
type scrollbarStyle struct {
	width        int
	thumbColor   color.RGBA
	trackColor   color.RGBA
	hasTrack     bool
	gutterStable bool
	gutterBoth   bool
}

func defaultScrollbarStyle() scrollbarStyle {
	return scrollbarStyle{
		width:      scrollbarThickness,
		thumbColor: scrollThumb,
	}
}

// scrollbarStyle resolves the viewport's scrollbar styling from the document
// root (html) or body box, matching CSS viewport propagation rules.
func (s *shell) scrollbarStyle() scrollbarStyle {
	return resolveScrollbarStyle(s.boxes())
}

// scrollbarGutterInsets returns the reserved left and right gutter widths in
// CSS pixels for scrollbar-gutter: stable [both-edges].
func (s *shell) scrollbarGutterInsets() (left, right int) {
	if !s.scrollbarsEnabled() {
		return 0, 0
	}

	st := s.scrollbarStyle()
	if !st.gutterStable || st.width <= 0 {
		return 0, 0
	}

	right = st.width
	if st.gutterBoth {
		left = st.width
	}

	return left, right
}

// viewportDeclared looks up a viewport-propagating CSS property from html
// first, then body, then an untagged root box (used by synthetic tests).
//
// html and body come before every other element of a document, so the walk
// stops at body: the scrollbar style is read several times a frame, and a page
// of thousands of boxes whose html and body declare nothing would otherwise be
// walked to its end each time.
func viewportDeclared(boxes []layout.Box, prop string) string {
	var bodyVal, fallback string

	for i := range boxes {
		b := &boxes[i]
		isBody := strings.EqualFold(b.Tag, "body")

		if v := strings.TrimSpace(b.Declared[prop]); v != "" {
			switch {
			case strings.EqualFold(b.Tag, "html"):
				return v
			case isBody:
				if bodyVal == "" {
					bodyVal = v
				}
			case b.Tag == "":
				if fallback == "" {
					fallback = v
				}
			}
		}

		if isBody {
			break
		}
	}

	if bodyVal != "" {
		return bodyVal
	}

	return fallback
}

func resolveScrollbarStyle(boxes []layout.Box) scrollbarStyle {
	st := defaultScrollbarStyle()

	switch strings.ToLower(viewportDeclared(boxes, "scrollbar-width")) {
	case "thin":
		st.width = scrollbarThinThickness
	case "none":
		st.width = 0
	}

	if raw := viewportDeclared(boxes, "scrollbar-color"); raw != "" && !strings.EqualFold(raw, "auto") {
		if thumb, track, ok := parseScrollbarColors(raw); ok {
			st.thumbColor = thumb
			st.trackColor = track
			st.hasTrack = track.A > 0
		}
	}

	if raw := strings.ToLower(viewportDeclared(boxes, "scrollbar-gutter")); raw != "" && raw != "auto" {
		fields := strings.Fields(raw)
		for _, f := range fields {
			if f == "stable" {
				st.gutterStable = true
			}

			if f == "both-edges" {
				st.gutterBoth = true
			}
		}

		if !st.gutterStable {
			st.gutterBoth = false
		}
	}

	return st
}

// parseScrollbarColors splits a CSS scrollbar-color value into two colors,
// keeping parenthesized functional notations like rgb(...) intact.
func parseScrollbarColors(raw string) (thumb, track color.RGBA, ok bool) {
	tokens := splitCSSTokens(raw)
	if len(tokens) != scrollbarColorPairCount {
		return color.RGBA{}, color.RGBA{}, false
	}

	c1, ok1 := parseCSSColor(tokens[0])
	c2, ok2 := parseCSSColor(tokens[1])
	if !ok1 || !ok2 {
		return color.RGBA{}, color.RGBA{}, false
	}

	return c1, c2, true
}

func splitCSSTokens(s string) []string {
	var out []string
	depth := 0
	start := -1

	for i := range len(s) {
		ch := s[i]
		switch ch {
		case '(':
			if start < 0 {
				start = i
			}
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ' ', '\t', '\n', '\r':
			if depth == 0 && start >= 0 {
				out = append(out, s[start:i])
				start = -1
			}
		default:
			if start < 0 {
				start = i
			}
		}
	}

	if start >= 0 {
		out = append(out, s[start:])
	}

	return out
}

func parseCSSColor(tok string) (color.RGBA, bool) {
	s := strings.ToLower(strings.TrimSpace(tok))
	if s == "" {
		return color.RGBA{}, false
	}

	if s == "transparent" {
		return color.RGBA{}, true
	}

	if s == "rebeccapurple" {
		return devRGBA(rebeccaPurpleHex), true
	}

	if named, ok := colornames.Map[s]; ok {
		return named, true
	}

	if strings.HasPrefix(s, "#") {
		return parseHexColor(s[1:])
	}

	if strings.HasPrefix(s, "rgb(") || strings.HasPrefix(s, "rgba(") {
		return parseRGBColor(s)
	}

	return color.RGBA{}, false
}

func parseHexColor(hex string) (color.RGBA, bool) {
	switch len(hex) {
	case hexShortRGB, hexShortRGBA:
		r, ok1 := hexNibble(hex[0])
		g, ok2 := hexNibble(hex[1])
		b, ok3 := hexNibble(hex[2])
		a := byte(hexByteMask)
		ok4 := true
		if len(hex) == hexShortRGBA {
			a, ok4 = hexNibble(hex[3])
			a |= a << hexNibbleShift
		}
		if !ok1 || !ok2 || !ok3 || !ok4 {
			return color.RGBA{}, false
		}
		return color.RGBA{
			R: r | (r << hexNibbleShift),
			G: g | (g << hexNibbleShift),
			B: b | (b << hexNibbleShift),
			A: a,
		}, true
	case hexFullRGB, hexFullRGBA:
		v, err := strconv.ParseUint(hex, 16, 32)
		if err != nil {
			return color.RGBA{}, false
		}
		if len(hex) == hexFullRGB {
			return color.RGBA{
				R: byte((v >> hexShift16) & hexByteMask),
				G: byte((v >> hexShift8) & hexByteMask),
				B: byte(v & hexByteMask),
				A: hexByteMask,
			}, true
		}
		return color.RGBA{
			R: byte((v >> hexShift24) & hexByteMask),
			G: byte((v >> hexShift16) & hexByteMask),
			B: byte((v >> hexShift8) & hexByteMask),
			A: byte(v & hexByteMask),
		}, true
	default:
		return color.RGBA{}, false
	}
}

func hexNibble(b byte) (byte, bool) {
	switch {
	case b >= '0' && b <= '9':
		return b - '0', true
	case b >= 'a' && b <= 'f':
		return b - 'a' + hexBaseTen, true
	default:
		return 0, false
	}
}

func parseRGBColor(s string) (color.RGBA, bool) {
	open := strings.IndexByte(s, '(')
	if open < 0 || !strings.HasSuffix(s, ")") {
		return color.RGBA{}, false
	}

	inner := s[open+1 : len(s)-1]
	inner = strings.ReplaceAll(inner, "/", " ")
	inner = strings.ReplaceAll(inner, ",", " ")
	parts := strings.Fields(inner)
	if len(parts) != rgbPartsMin && len(parts) != rgbPartsMax {
		return color.RGBA{}, false
	}

	r, ok1 := parseChannel(parts[0])
	g, ok2 := parseChannel(parts[1])
	b, ok3 := parseChannel(parts[2])
	if !ok1 || !ok2 || !ok3 {
		return color.RGBA{}, false
	}

	a := byte(hexByteMask)
	if len(parts) == rgbPartsMax {
		af, ok := parseAlpha(parts[3])
		if !ok {
			return color.RGBA{}, false
		}
		a = af
	}

	return color.RGBA{R: r, G: g, B: b, A: a}, true
}

func parseChannel(tok string) (byte, bool) {
	if strings.HasSuffix(tok, "%") {
		v, err := strconv.ParseFloat(strings.TrimSuffix(tok, "%"), 64)
		if err != nil {
			return 0, false
		}
		return clampByte(v * percentToByteScale), true
	}

	v, err := strconv.ParseFloat(tok, 64)
	if err != nil {
		return 0, false
	}

	return clampByte(v), true
}

func parseAlpha(tok string) (byte, bool) {
	if strings.HasSuffix(tok, "%") {
		v, err := strconv.ParseFloat(strings.TrimSuffix(tok, "%"), 64)
		if err != nil {
			return 0, false
		}
		return clampByte(v * percentToByteScale), true
	}

	v, err := strconv.ParseFloat(tok, 64)
	if err != nil {
		return 0, false
	}

	return clampByte(v * byteMaxFloat), true
}

func clampByte(v float64) byte {
	if v <= 0 {
		return 0
	}
	if v >= byteMaxFloat {
		return hexByteMask
	}

	return byte(math.Round(v))
}
