package hit

import (
	"slices"

	"github.com/chinmay-sawant/blinkless/layout"
)

// PaintList builds a hit list in paint order and keeps its buffers, so a page
// that rebuilds the list on every patch allocates nothing once it is warm.
type PaintList struct {
	// Order is the box index behind each item of the last list.
	Order []int
	items []Item
	ranks []int
	slots []int
}

// List writes the hit list of d in paint order into out's storage. A box ranks
// with the last operation it owns, or with its parent when that one paints
// later: an ancestor never takes a click from the element inside it. Boxes of
// one rank keep document order.
func (l *PaintList) List(out []Item, d *layout.Display, fixed []layout.Box) []Item {
	count := len(d.Boxes)
	l.items = List(l.items, d.Boxes, fixed)
	l.ranks = zeroed(l.ranks, count)
	for rank, operation := range d.Order {
		if operation < 0 || operation >= len(d.OpOwners) || d.Ops[operation].Outline() {
			continue
		}
		if owner := d.OpOwners[operation]; owner >= 0 && owner < count {
			l.ranks[owner] = rank + 1
		}
	}

	// Ranks run from zero to the operation count, so counting them sorts the
	// boxes in one pass. slots[r] is the next free position of rank r.
	l.slots = zeroed(l.slots, len(d.Order)+1)
	for i := range d.Boxes {
		if parent := d.Boxes[i].ParentIndex; parent >= 0 && parent < i {
			l.ranks[i] = max(l.ranks[i], l.ranks[parent])
		}
		l.slots[l.ranks[i]]++
	}
	next := 0
	for rank, size := range l.slots {
		l.slots[rank] = next
		next += size
	}

	l.Order = slices.Grow(l.Order[:0], count)[:count]
	if len(out) > count {
		clear(out[count:])
	}
	out = slices.Grow(out[:0], count)[:count]
	for i, rank := range l.ranks {
		at := l.slots[rank]
		l.slots[rank]++
		l.Order[at], out[at] = i, l.items[i]
	}
	clear(l.items) // the boxes belong to the display

	return out
}

// zeroed returns buf with size zero entries, in its own storage when it fits.
func zeroed(buf []int, size int) []int {
	buf = slices.Grow(buf[:0], size)[:size]
	clear(buf)

	return buf
}

// Reordered reports whether a positioned box paints below one that comes
// earlier in the box list. The engine lists an absolute or fixed box after its
// in-flow siblings, but paints positioned boxes in tree order, so the last box
// under a point is then not the one on top.
func (l *PaintList) Reordered(d *layout.Display) bool {
	positioned := false
	for i := range d.Ops {
		owner := opOwner(d, i)
		if !d.Ops[i].Positioned || owner < 0 || owner >= len(d.Boxes) {
			continue
		}
		if !positioned {
			positioned = true
			l.ranks = zeroed(l.ranks, len(d.Boxes))
		}
		l.ranks[owner] = max(l.ranks[owner], int(d.Ops[i].PositionedSeq))
	}
	if !positioned {
		return false
	}

	// A box without a number of its own carries the one of the positioned box
	// around it. The own numbers rise along the list unless a box moved.
	highest := 0
	for i := range d.Boxes {
		around := 0
		if parent := d.Boxes[i].ParentIndex; parent >= 0 && parent < i {
			around = l.ranks[parent]
		}
		if l.ranks[i] <= around {
			l.ranks[i] = around
			continue
		}
		if l.ranks[i] < highest {
			return true
		}
		highest = l.ranks[i]
	}

	return false
}
