package springs

import (
	"math"
	"testing"

	"github.com/chinmay-sawant/ownframe"
)

func laneBox(t *testing.T, a *App, id string) ownframe.Box {
	t.Helper()
	b, ok := a.Page().BoxByID(id)
	if !ok {
		t.Fatalf("no box %q", id)
	}

	return b
}

func within(got, want float64) bool { return math.Abs(got-want) <= 0.1 }

func TestMarginLaneMovesTheBarAndPushesTheMarker(t *testing.T) {
	a := newApp(t)
	bar, tag := laneBox(t, a, "shift"), laneBox(t, a, "shift-tag")
	click(t, a, "lane-margin")
	tickIdle(t, a)
	if err := a.Springs().Err(); err != nil {
		t.Fatalf("the engine refused the margin: %v", err)
	}
	if got := laneBox(t, a, "shift"); !within(got.X, bar.X+marginDelta) || !within(got.W, bar.W) {
		t.Fatalf("bar at x=%v w=%v, want x=%v w=%v", got.X, got.W, bar.X+marginDelta, bar.W)
	}
	if got := laneBox(t, a, "shift-tag"); !within(got.X, tag.X+marginDelta) {
		t.Fatalf("marker at x=%v, want %v: it did not reflow", got.X, tag.X+marginDelta)
	}
	click(t, a, "shift")
	tickIdle(t, a)
	if got := laneBox(t, a, "shift-tag"); !within(got.X, tag.X) {
		t.Fatalf("marker at x=%v after the second click, want %v", got.X, tag.X)
	}
}

func TestPaddingLaneGrowsTheBoxAndPushesTheMarker(t *testing.T) {
	a := newApp(t)
	box, tag := laneBox(t, a, "pad"), laneBox(t, a, "pad-tag")
	click(t, a, "lane-padding")
	tickIdle(t, a)
	if err := a.Springs().Err(); err != nil {
		t.Fatalf("the engine refused the padding: %v", err)
	}
	grown := box.W + 2*paddingDelta
	if got := laneBox(t, a, "pad"); !within(got.W, grown) || !within(got.H, box.H) {
		t.Fatalf("box is %v x %v, want %v x %v", got.W, got.H, grown, box.H)
	}
	if got := laneBox(t, a, "pad-tag"); !within(got.X, tag.X+2*paddingDelta) {
		t.Fatalf("marker at x=%v, want %v: it did not reflow", got.X, tag.X+2*paddingDelta)
	}
	click(t, a, "pad")
	tickIdle(t, a)
	if got := laneBox(t, a, "pad"); !within(got.W, box.W) {
		t.Fatalf("box is %v wide after the second click, want %v", got.W, box.W)
	}
}

// Both bars sit in one container. The page relays them out in one pass, so
// neither is put back when the other moves.
func TestSiblingsLaneHoldsBothBars(t *testing.T) {
	a := newApp(t)
	first, second := laneBox(t, a, "sib-a"), laneBox(t, a, "sib-b")
	click(t, a, "lane-siblings")
	tickIdle(t, a)
	if err := a.Springs().Err(); err != nil {
		t.Fatalf("the two siblings were refused: %v", err)
	}
	if got := laneBox(t, a, "sib-a"); !within(got.W, first.W+sibADelta) {
		t.Fatalf("first bar is %v wide, want %v", got.W, first.W+sibADelta)
	}
	got := laneBox(t, a, "sib-b")
	if !within(got.W, second.W+sibBDelta) {
		t.Fatalf("second bar is %v wide, want %v", got.W, second.W+sibBDelta)
	}
	if !within(got.X, second.X+sibADelta) {
		t.Fatalf("second bar at x=%v, want %v: it did not reflow behind the first", got.X, second.X+sibADelta)
	}
	click(t, a, "sib-b")
	tickIdle(t, a)
	if got := laneBox(t, a, "sib-a"); !within(got.W, first.W) {
		t.Fatalf("first bar is %v wide after the second click, want %v", got.W, first.W)
	}
}

// hasBlue reports whether any pixel of the box is the blue end of the gradient.
func hasBlue(t *testing.T, a *App, id string) bool {
	t.Helper()
	b := laneBox(t, a, id)
	img := shot(t, a)
	for y := b.Y; y < b.Y+b.H; y++ {
		for x := b.X; x < b.X+b.W; x++ {
			if c := at(img, x, y); c.B > 180 && c.R < 100 {
				return true
			}
		}
	}

	return false
}

func TestGradientLaneCrossFadesTheTextToThePinkAndBack(t *testing.T) {
	a := newApp(t)
	if !hasBlue(t, a, "gradient") {
		t.Fatal("the gradient text shows no blue at rest")
	}
	click(t, a, "lane-gradient")
	tickIdle(t, a)
	if got := a.Springs().Value("gradient", ownframe.SpringColor); math.Abs(got-1) > 1e-6 {
		t.Fatalf("color mix = %v after the click, want 1", got)
	}
	if hasBlue(t, a, "gradient") {
		t.Fatal("the gradient text still shows blue at mix 1")
	}
	click(t, a, "gradient")
	tickIdle(t, a)
	if !hasBlue(t, a, "gradient") {
		t.Fatal("the gradient text did not return to its gradient")
	}
}
