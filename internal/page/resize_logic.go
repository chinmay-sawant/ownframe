package page

import (
	"fmt"
	"strings"
)

// Resize grip geometry and the size rule, kept free of Page state so a table
// test can cover each piece.
const (
	// gripSize is the side of the square hit area in the bottom-right corner,
	// in CSS pixels.
	gripSize = 14.0
	// resizeMin is the smallest width or height a drag can set, in CSS pixels.
	resizeMin = 20.0
)

// resizeAxes reports which sizes CSS resize lets the user change. The block
// and inline keywords map to vertical and horizontal, the horizontal-tb
// writing mode. A textarea with no declaration is not resizable here: the
// engine exports only a declared resize.
func resizeAxes(value string) (horizontal, vertical bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "both":
		return true, true
	case "horizontal", "inline":
		return true, false
	case "vertical", "block":
		return false, true
	}

	return false, false
}

// gripRect is the grip hit area for a border box, clamped to the box so a
// tiny box does not get a grip larger than itself.
func gripRect(x, y, w, h float64) (gx, gy, gw, gh float64) {
	gw, gh = min(gripSize, w), min(gripSize, h)

	return x + w - gw, y + h - gh, gw, gh
}

// inGrip reports whether the point lies inside the grip of the border box.
func inGrip(px, py, x, y, w, h float64) bool {
	gx, gy, gw, gh := gripRect(x, y, w, h)

	return gw > 0 && gh > 0 && px >= gx && px < gx+gw && py >= gy && py < gy+gh
}

// clampSize returns start moved by delta, no smaller than resizeMin.
func clampSize(start, delta float64) float64 {
	return max(resizeMin, start+delta)
}

// Grip cursor kinds returned by gripShape.
const (
	gripNone = iota
	gripEW
	gripNS
	gripBoth
)

// gripShape names the cursor for the axes: none, east-west, north-south, or
// diagonal.
func gripShape(horizontal, vertical bool) int {
	switch {
	case horizontal && vertical:
		return gripBoth
	case horizontal:
		return gripEW
	case vertical:
		return gripNS
	}

	return gripNone
}

// cssIDSelector returns an attribute selector for id, with quotes and
// backslashes escaped, so any id text is safe inside the rule.
func cssIDSelector(id string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", " ")

	return `[id="` + r.Replace(id) + `"]`
}

// sizeRule is the style rule that holds one element at w by h. A negative side
// is left to the page. box-sizing makes the numbers the border box, the same
// box the drag measures; !important beats an inline style.
func sizeRule(id string, w, h float64) string {
	var b strings.Builder
	b.WriteString(cssIDSelector(id))
	b.WriteString("{box-sizing:border-box !important;")

	if w >= 0 {
		fmt.Fprintf(&b, "width:%.2fpx !important;", w)
	}

	if h >= 0 {
		fmt.Fprintf(&b, "height:%.2fpx !important;", h)
	}

	b.WriteString("}\n")

	return b.String()
}
