package hit

import (
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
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
