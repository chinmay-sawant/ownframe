package gesture

import (
	"strings"

	"github.com/chinmay-sawant/ownframe/internal/host"
)

// DeclaredCursor maps the CSS cursor value blinkless exports as
// Box.Declared["cursor"] to a window shape. The value is an optional list of
// images and then one keyword; the keyword after the last comma decides.
// ok is false for an empty value, auto, or a keyword the window has no shape
// for, so the caller falls back to the control and link rules.
func DeclaredCursor(value string) (host.Shape, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return host.ShapeDefault, false
	}

	if i := strings.LastIndexByte(value, ','); i >= 0 {
		value = value[i+1:]
	}

	switch strings.ToLower(strings.TrimSpace(value)) {
	case "default":
		return host.ShapeDefault, true
	case "pointer":
		return host.ShapePointer, true
	case "text":
		return host.ShapeText, true
	case "crosshair":
		return host.ShapeCrosshair, true
	case "move":
		return host.ShapeMove, true
	case "not-allowed":
		return host.ShapeNotAllowed, true
	case "e-resize", "w-resize", "ew-resize", "col-resize":
		return host.ShapeResizeEW, true
	case "n-resize", "s-resize", "ns-resize", "row-resize":
		return host.ShapeResizeNS, true
	}

	return host.ShapeDefault, false
}
