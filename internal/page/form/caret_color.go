package form

import (
	"image/color"
	"strconv"
	"strings"

	"github.com/chinmay-sawant/blinkless/layout"
	"golang.org/x/image/colornames"
)

// Hex and channel constants for caret color parsing.
const (
	hexShort     = 3
	hexShortA    = 4
	hexLong      = 6
	hexLongA     = 8
	hexBits      = 32
	hexBase      = 16
	byteMask     = 0xff
	shift8       = 8
	shift16      = 16
	shift24      = 24
	channelMax   = 255.0
	roundHalf    = 0.5
	rgbChannels  = 3
	rgbaChannels = 4
)

// caretColorOp copies the caret color that CSS caret-color gave box onto op.
// blinkless exports the checked value as Box.Declared["caret-color"] (one
// color or a pair, or auto). The first field names the caret. The second is
// the draft CSS UI 4 color for a block-shaped caret in overwrite mode, which
// ownframe never draws: it only draws the bar caret, so the second field has
// nothing to color here. auto, a color this host cannot read, or no
// declaration leaves op with the text color it already carries.
func caretColorOp(op *layout.DisplayOp, box layout.Box) {
	raw := strings.TrimSpace(box.Declared["caret-color"])
	if raw == "" {
		return
	}

	first := raw
	if i := strings.IndexAny(raw, " \t"); i >= 0 && !strings.Contains(raw[:i], "(") {
		first = raw[:i]
	} else if strings.Contains(raw, ")") {
		first = raw[:strings.IndexByte(raw, ')')+1]
	}

	c, ok := caretCSSColor(first)
	if !ok {
		return
	}

	op.R, op.G, op.B = float64(c.R)/channelMax, float64(c.G)/channelMax, float64(c.B)/channelMax
	op.Alpha = float64(c.A) / channelMax
}

func caretCSSColor(tok string) (color.RGBA, bool) {
	s := strings.ToLower(strings.TrimSpace(tok))

	switch {
	case s == "" || s == "auto" || s == "currentcolor":
		return color.RGBA{}, false
	case s == "transparent":
		return color.RGBA{}, true
	case strings.HasPrefix(s, "#"):
		return caretHex(s[1:])
	case strings.HasPrefix(s, "rgb(") || strings.HasPrefix(s, "rgba("):
		return caretRGB(s)
	}

	named, ok := colornames.Map[s]

	return named, ok
}

// caretHex reads the digits after '#': rgb, rgba, rrggbb, or rrggbbaa.
func caretHex(h string) (color.RGBA, bool) {
	if len(h) == hexShort || len(h) == hexShortA {
		var long strings.Builder

		for i := 0; i < len(h); i++ {
			long.WriteByte(h[i])
			long.WriteByte(h[i])
		}

		h = long.String()
	}

	if len(h) != hexLong && len(h) != hexLongA {
		return color.RGBA{}, false
	}

	v, err := strconv.ParseUint(h, hexBase, hexBits)
	if err != nil {
		return color.RGBA{}, false
	}

	if len(h) == hexLong {
		return color.RGBA{
			R: byte((v >> shift16) & byteMask),
			G: byte((v >> shift8) & byteMask),
			B: byte(v & byteMask),
			A: byteMask,
		}, true
	}

	return color.RGBA{
		R: byte((v >> shift24) & byteMask),
		G: byte((v >> shift16) & byteMask),
		B: byte((v >> shift8) & byteMask),
		A: byte(v & byteMask),
	}, true
}

// caretRGB reads rgb(r, g, b) and rgba(r, g, b, a) with 0..255 channels.
func caretRGB(s string) (color.RGBA, bool) {
	open := strings.IndexByte(s, '(')
	if open < 0 || !strings.HasSuffix(s, ")") {
		return color.RGBA{}, false
	}

	parts := strings.FieldsFunc(s[open+1:len(s)-1], func(r rune) bool { return r == ',' || r == ' ' || r == '/' })
	if len(parts) != rgbChannels && len(parts) != rgbaChannels {
		return color.RGBA{}, false
	}

	var ch [rgbChannels]byte

	for i := 0; i < rgbChannels; i++ {
		n, err := strconv.ParseFloat(parts[i], 64)
		if err != nil || n < 0 || n > channelMax {
			return color.RGBA{}, false
		}

		ch[i] = byte(n + roundHalf)
	}

	alpha := 1.0

	if len(parts) == rgbaChannels {
		a, err := strconv.ParseFloat(parts[rgbChannels], 64)
		if err != nil || a < 0 || a > 1 {
			return color.RGBA{}, false
		}

		alpha = a
	}

	return color.RGBA{R: ch[0], G: ch[1], B: ch[2], A: byte(alpha*channelMax + roundHalf)}, true
}
