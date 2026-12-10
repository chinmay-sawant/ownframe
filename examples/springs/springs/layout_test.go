package springs

import "testing"

// Every lane must end above the hidden bottom sheet and inside the window, so
// the page height, the sheet's place and the row count stay in step.
func TestEveryLaneEndsAboveTheSheetAndInsideTheWindow(t *testing.T) {
	a := newApp(t)
	sheet, ok := a.Page().BoxByID("sheet")
	if !ok {
		t.Fatal("no sheet")
	}
	for _, id := range controlIDs {
		b, ok := a.Page().BoxByID(id)
		if !ok {
			t.Fatalf("no box %q", id)
		}
		if b.Y+b.H > DefaultHeight || b.X+b.W > DefaultWidth {
			t.Errorf("%s (%v,%v %vx%v) leaves the %dx%d window", id, b.X, b.Y, b.W, b.H, DefaultWidth, DefaultHeight)
		}
		if b.Y < sheet.Y && b.Y+b.H > sheet.Y {
			t.Errorf("%s ends at %v and crosses the top of the hidden sheet at %v", id, b.Y+b.H, sheet.Y)
		}
	}
}
