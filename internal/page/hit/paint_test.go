package hit

import (
	"fmt"
	"slices"
	"sort"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
)

// paintedDisplay is a display of nested boxes whose operations paint in an
// order that differs from document order.
func paintedDisplay(count int) *layout.Display {
	d := &layout.Display{Boxes: make([]layout.Box, count)}
	for i := range d.Boxes {
		parent := i - 1 - i%3
		if i%7 == 0 {
			parent = -1
		}
		d.Boxes[i] = layout.Box{
			ID: fmt.Sprint("b", i), ParentIndex: max(parent, -1), X: float64(i % 5), Y: float64(i), W: 20, H: 20,
			Fixed: i%11 == 4,
		}
		if i%4 != 0 {
			d.Ops = append(d.Ops, layout.DisplayOp{})
			d.OpOwners = append(d.OpOwners, i)
		}
	}
	d.OpOwners[0] = -1
	for i := range d.Ops {
		d.Order = append(d.Order, (i*5+3)%len(d.Ops))
	}

	return d
}

// sortedList is the definition PaintList has to match: a stable sort of the
// document-order list by the last operation each box or an ancestor paints.
func sortedList(d *layout.Display, fixed []layout.Box) ([]int, []Item) {
	ranks := make([]int, len(d.Boxes))
	for rank, op := range d.Order {
		if owner := d.OpOwners[op]; owner >= 0 {
			ranks[owner] = rank + 1
		}
	}
	order := make([]int, len(d.Boxes))
	for i := range order {
		order[i] = i
		if parent := d.Boxes[i].ParentIndex; parent >= 0 {
			ranks[i] = max(ranks[i], ranks[parent])
		}
	}
	sort.SliceStable(order, func(a, b int) bool { return ranks[order[a]] < ranks[order[b]] })

	items := make([]Item, 0, len(order))
	plain := List(nil, d.Boxes, fixed)
	for _, i := range order {
		items = append(items, plain[i])
	}

	return order, items
}

func TestPaintListMatchesStableSort(t *testing.T) {
	t.Parallel()

	var list PaintList
	var items []Item
	// Growing and shrinking reuses the buffers across sizes.
	for _, count := range []int{40, 7, 300, 300, 41} {
		d := paintedDisplay(count)
		fixed := FixedBoxes(d)
		items = list.List(items, d, fixed)
		order, want := sortedList(d, fixed)
		if !slices.Equal(list.Order, order) || !slices.Equal(items, want) {
			t.Fatalf("%d boxes: order %v, want %v", count, list.Order, order)
		}
	}

	if items = list.List(items, &layout.Display{}, nil); len(items) != 0 || len(list.Order) != 0 {
		t.Fatalf("an empty display left %d items", len(items))
	}
}

func TestPaintListReusesItsBuffers(t *testing.T) {
	d := paintedDisplay(400)
	var list PaintList
	items := list.List(nil, d, nil)
	if got := testing.AllocsPerRun(10, func() { items = list.List(items, d, nil) }); got != 0 {
		t.Fatalf("a warm rebuild allocated %g times", got)
	}
}

// A fixed box that paints nothing still belongs to the painted bar around it,
// also in paint order, where an item's place is not its box index.
func TestPaintListFixedBoxInsideBar(t *testing.T) {
	t.Parallel()

	d := &layout.Display{
		Boxes: []layout.Box{
			{ID: "page", ParentIndex: -1, W: 100, H: 100},
			{ID: "bar", ParentIndex: 0, W: 100, H: 100, Fixed: true, OperationIDs: []uint64{1}},
			{ID: "button", ParentIndex: 1, W: 100, H: 100, Fixed: true},
			{ID: "content", ParentIndex: 0, W: 100, H: 100, OperationIDs: []uint64{2}},
		},
		Ops: make([]layout.DisplayOp, 2), OpOwners: []int{1, 3}, Order: []int{1, 0},
	}

	var list PaintList
	if got := ScanList(list.List(nil, d, FixedBoxes(d)), 10, 10, 0, 0).ID; got != "button" {
		t.Fatalf("the pointer hits %q, want the button inside the bar", got)
	}
}
