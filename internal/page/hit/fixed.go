package hit

import "github.com/chinmay-sawant/blinkless/layout"

// FixedBoxes returns the boxes the window pins to the viewport, such as a
// fixed header. The engine marks the whole operation range of a fixed box,
// so that range can hold an operation an ancestor owns, such as the canvas
// fill. The first operation of the range belongs to the fixed box itself,
// and an operation an ancestor owns belongs to no fixed box at all.
func FixedBoxes(d *layout.Display) []layout.Box {
	if d == nil {
		return nil
	}

	seen := map[int]bool{}
	var out []layout.Box
	// A position: fixed element that paints nothing itself, such as a
	// transparent row button, owns no operation, so take it from the box.
	for i := range d.Boxes {
		if d.Boxes[i].Fixed {
			seen[i] = true
			out = append(out, d.Boxes[i])
		}
	}
	owner := -1
	for i := range d.Ops {
		if !d.Ops[i].Fixed {
			owner = -1
			continue
		}

		next := opOwner(d, i)
		if next < 0 || next >= len(d.Boxes) {
			continue
		}
		if owner < 0 {
			owner = next
		} else if !inside(d.Boxes, next, owner) && !above(d.Boxes, next, owner) {
			owner = next
		}
		if seen[owner] {
			continue
		}
		seen[owner] = true
		out = append(out, d.Boxes[owner])
	}

	return out
}

// opOwner returns the box that owns an operation, or -1.
func opOwner(d *layout.Display, index int) int {
	if index < 0 || index >= len(d.OpOwners) {
		return -1
	}

	return d.OpOwners[index]
}
