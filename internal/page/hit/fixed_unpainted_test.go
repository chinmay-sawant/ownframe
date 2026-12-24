package hit

import (
	"context"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/render"
)

// A fixed element with no paint of its own must still hit at the viewport
// point after the page scrolls.
func TestUnpaintedFixedBoxHitsAfterScroll(t *testing.T) {
	boxes := []layout.Box{
		{ID: "row", Fixed: true, ParentIndex: -1, W: 100, H: 20},
		{ID: "next", Fixed: true, ParentIndex: -1, Y: 80, W: 100, H: 20},
	}
	items := List(nil, boxes, FixedBoxes(&layout.Display{Boxes: boxes}))

	if got := ScanList(items, 10, 10+80, 0, 80).ID; got != "row" {
		t.Fatalf("hover = %q, want row", got)
	}
}

// A transparent fixed backdrop stays under the content that follows it, and a
// painted fixed box, with its transparent children, still covers that content.
func TestUnpaintedFixedBoxDoesNotCoverLaterContent(t *testing.T) {
	boxes := []layout.Box{
		{ID: "backdrop", Fixed: true, ParentIndex: -1, W: 100, H: 100},
		{ID: "input", ParentIndex: -1, W: 50, H: 20},
		{ID: "bar", Fixed: true, ParentIndex: -1, Y: 40, W: 100, H: 20, OperationIDs: []uint64{1}},
		{ID: "button", Fixed: true, ParentIndex: 2, Y: 40, W: 20, H: 20},
		{ID: "row", ParentIndex: -1, Y: 40, W: 100, H: 20},
	}
	items := List(nil, boxes, FixedBoxes(&layout.Display{Boxes: boxes}))

	for _, tc := range []struct {
		x, y float64
		want string
	}{{10, 10, "input"}, {80, 80, "backdrop"}, {10, 50, "button"}, {80, 50, "bar"}} {
		if got := ScanList(items, tc.x, tc.y, 0, 0).ID; got != tc.want {
			t.Errorf("at %v,%v hit %q, want %q", tc.x, tc.y, got, tc.want)
		}
	}
}

// The ranking relies on the engine giving painted boxes operation IDs.
func TestEngineFixedBoxesOwnOperationsOnlyWhenPainted(t *testing.T) {
	const source = `<style>div{position:fixed;left:0;width:100px;height:20px}
#bar{top:0;background:#000}#clear{top:40px}</style><div id="bar"></div><div id="clear"></div>`
	d, err := render.DisplayListState(context.Background(), source, 200, 200, render.State{})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, b := range FixedBoxes(d) {
		got[b.ID] = len(b.OperationIDs) > 0
	}
	if len(got) != 2 || !got["bar"] || got["clear"] {
		t.Fatalf("fixed boxes with operations = %v, want bar painted and clear not", got)
	}
}
