// Package hit tests a point against layout boxes and builds the id index.
// It does not import package page.
package hit

import "github.com/chinmay-sawant/blinkless/layout"

// Spot is one point query: the innermost box under the point and the
// innermost id-bearing box under it. Hover is the id the pointer hovers there.
type Spot struct {
	Box   layout.Box
	OK    bool
	ID    string
	Hover string
}

// HoverID returns the id a pointer over the box hovers, which is the id of the
// table row for a cell without one. The row has no box that could be hit.
func HoverID(b *layout.Box) string {
	if b.ID != "" {
		return b.ID
	}

	return b.RowID
}

// contains reports whether the point lies in the box, far edges included.
// The reject form is the rule: a NaN comparison is false, so NaN is not
// thrown out. Do not rewrite this as >=.
func contains(b layout.Box, x, y float64) bool {
	// pointer-events: none (inherited, so a descendant carries it unless it
	// declared auto) makes the box invisible to the pointer.
	if b.Declared != nil && b.Declared["pointer-events"] == "none" {
		return false
	}

	if x < b.X || y < b.Y || x > b.X+b.W || y > b.Y+b.H {
		return false
	}

	// A box scrolled out of an overflow ancestor is clipped from view, so it
	// must not take the pointer either: a transcript scrolled to its end has
	// boxes above its top edge that would otherwise cover the header buttons.
	if b.HasOverflowClip {
		c := b.OverflowClip
		if x < c[0] || y < c[1] || x > c[0]+c[2] || y > c[1]+c[3] {
			return false
		}
	}

	return true
}

// Scan walks document-order boxes once and settles both winners, so
// Click, Press, and Hover cannot disagree on overlapping boxes.
func Scan(boxes []layout.Box, x, y float64) Spot {
	var spot Spot
	for _, b := range boxes {
		if !contains(b, x, y) {
			continue
		}

		spot.Box, spot.OK = b, true
		if b.ID != "" {
			spot.ID = b.ID
		}
		if id := HoverID(&b); id != "" {
			spot.Hover = id
		}
	}

	return spot
}

// Hit returns the last box that contains x, y.
// Boxes are in document order, so that box is the inner element.
func Hit(boxes []layout.Box, x, y float64) (layout.Box, bool) {
	spot := Scan(boxes, x, y)

	return spot.Box, spot.OK
}

// ScanList returns the box under a point. scrollX and scrollY are the
// window offset in CSS pixels. The window paints a fixed box in viewport
// coordinates, so that box is tested at the point minus the offset and
// wins over the content it covers. A fixed box that paints nothing covers
// nothing, so it ranks with the content in document order: a transparent
// backdrop must not take the pointer from a control drawn above it. Inside
// one layer the innermost box in document order wins.
func ScanList(items []Item, x, y float64, scrollX, scrollY int) Spot {
	vx := x - float64(scrollX)
	vy := y - float64(scrollY)
	content := Spot{}
	pinned := Spot{}

	for _, item := range items {
		px, py := x, y
		spot := &content
		if item.Fixed {
			px, py = vx, vy
			if !item.Bare {
				spot = &pinned
			}
		}
		if !contains(*item.Box, px, py) {
			continue
		}

		spot.Box = *item.Box
		spot.OK = true
		if item.Box.ID != "" {
			spot.ID = item.Box.ID
		}
		if id := HoverID(item.Box); id != "" {
			spot.Hover = id
		}
	}
	if pinned.OK {
		return pinned
	}

	return content
}

// unpainted reports whether neither the fixed box at index nor any fixed
// ancestor of it paints anything.
func unpainted(boxes []layout.Box, index int) bool {
	if !boxes[index].Fixed {
		return false
	}

	for i := index; boxes[i].Fixed; {
		if len(boxes[i].OperationIDs) > 0 {
			return false
		}
		next := boxes[i].ParentIndex
		if next < 0 || next >= i {
			break
		}
		i = next
	}

	return true
}

// IsFixed reports whether the window pins the box to the viewport.
// An anonymous box is never treated as fixed.
func IsFixed(items []Item, box layout.Box) bool {
	if box.ID == "" {
		return false
	}

	for _, item := range items {
		if item.Fixed && item.Box.ID == box.ID {
			return true
		}
	}

	return false
}
