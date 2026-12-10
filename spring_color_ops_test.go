package ownframe_test

import "testing"

// The color springs recolor ops by family, so the chip fixture must paint what
// the color tests assume: one fill, four border lines and one text run.
func TestSpringColorFixturePaintsFillBorderAndText(t *testing.T) {
	p := newColorPage(t)
	var fills, edges, inks int
	for _, op := range elementOps(t, p, "chip") {
		switch {
		case isFill(op):
			fills++
		case isEdge(op):
			edges++
		case isInk(op):
			inks++
		}
	}
	if fills != 1 || edges != 4 || inks != 1 {
		t.Fatalf("chip paints %d fills, %d border ops and %d text runs, want 1, 4 and 1", fills, edges, inks)
	}
}
