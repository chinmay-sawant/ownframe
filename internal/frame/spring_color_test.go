package frame

import (
	"math"
	"testing"
	"time"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/motion"
	"github.com/chinmay-sawant/ownframe/internal/page"
)

// colorDisplay is a "card" box that owns a fill, a border and a text run, and
// a "child" box inside it that owns its own fill. OpOwners says who owns each
// op, so a family only recolors the card's own ops.
func colorDisplay() *page.Display {
	return &page.Display{
		Width: 400, Height: 200,
		PointsPerPixel: 0.75, PixelPerPoint: 4.0 / 3,
		Ops: []layout.DisplayOp{
			{ID: 1, Kind: layout.DisplayOpFillRect, X: 10, Y: 10, W: 100, H: 40, R: 0.2, G: 0.4, B: 0.6, Alpha: 1},
			{ID: 2, Kind: layout.DisplayOpStrokeRect, X: 10, Y: 10, W: 100, H: 40, R: 0.5, G: 0.5, B: 0.5, Alpha: 1},
			{ID: 3, Kind: layout.DisplayOpText, X: 14, Y: 30, W: 40, H: 12, R: 1, G: 1, B: 1, Alpha: 1},
			{ID: 4, Kind: layout.DisplayOpFillRect, X: 60, Y: 14, W: 20, H: 10, R: 0.9, G: 0.1, B: 0.1, Alpha: 1},
			{ID: 5, Kind: layout.DisplayOpFillRect, X: 200, Y: 10, W: 20, H: 10, R: 0, G: 0, B: 0, Alpha: 1},
		},
		Order:    []int{0, 1, 2, 3, 4},
		OpOwners: []int{0, 0, 0, 1, 2},
		Boxes: []layout.Box{
			{ID: "card", ParentIndex: -1, OperationIDs: []uint64{1, 2, 3, 4}},
			{ID: "child", ParentIndex: 0, OperationIDs: []uint64{4}},
			{ID: "bare", ParentIndex: -1, OperationIDs: []uint64{5}},
		},
	}
}

// newSpringSetBouncy is a set with a spring that overshoots its target.
func newSpringSetBouncy(h *springHost) *SpringSet {
	return NewSpringSet(h, motion.SpringFromDuration(300*time.Millisecond, 0.7))
}

func newColorHost() *springHost { return &springHost{d: colorDisplay(), gen: 1} }

func rgb(op *page.DisplayOp) [3]float64 { return [3]float64{op.R, op.G, op.B} }

func settle(t *testing.T, s *SpringSet, from time.Time) time.Time {
	t.Helper()
	for i := 0; s.Active(); i++ {
		if i > 900 {
			t.Fatal("never settled")
		}
		from = stepFrames(s, from, 1)
	}

	return from
}

func TestSpringSetBackgroundMixesToTintAndBackToDeclared(t *testing.T) {
	h := newColorHost()
	s := newTestSet(h)
	if !s.ColorTo("card", SpringBackground, 1, 0, 0) {
		t.Fatal("ColorTo did not find the card fill")
	}
	now := settle(t, s, time.Unix(100, 0))
	if got := rgb(h.op(0)); !nearColor(got, [3]float64{1, 0, 0}) {
		t.Fatalf("fill after the mix = %v, want the tint", got)
	}
	if s.Tracked() != 1 {
		t.Fatalf("a parked mix must stay tracked, got %d", s.Tracked())
	}
	if !s.Target("card", SpringBackground, 0) {
		t.Fatal("returning to the declared color failed")
	}
	settle(t, s, now)
	if got := rgb(h.op(0)); !nearColor(got, [3]float64{0.2, 0.4, 0.6}) {
		t.Fatalf("fill after returning = %v, want the declared color", got)
	}
	if s.Tracked() != 0 {
		t.Fatalf("an element back at its declared color should be released, tracked=%d", s.Tracked())
	}
}

func TestSpringSetColorFamiliesTouchOnlyTheirOwnOps(t *testing.T) {
	h := newColorHost()
	s := newTestSet(h)
	s.ColorTo("card", SpringColor, 0, 1, 0)
	settle(t, s, time.Unix(100, 0))
	if got := rgb(h.op(2)); !nearColor(got, [3]float64{0, 1, 0}) {
		t.Fatalf("text = %v, want the tint", got)
	}
	for i, want := range map[int][3]float64{
		0: {0.2, 0.4, 0.6}, // the card's own fill
		1: {0.5, 0.5, 0.5}, // the border
		3: {0.9, 0.1, 0.1}, // the child's fill
		4: {0, 0, 0},       // another element
	} {
		if got := rgb(h.op(i)); !nearColor(got, want) {
			t.Fatalf("op %d = %v, want %v untouched", i, got, want)
		}
	}
	s.ColorTo("card", SpringBorder, 0, 0, 1)
	settle(t, s, time.Unix(200, 0))
	if got := rgb(h.op(1)); !nearColor(got, [3]float64{0, 0, 1}) {
		t.Fatalf("border = %v, want the tint", got)
	}
	if got := rgb(h.op(3)); !nearColor(got, [3]float64{0.9, 0.1, 0.1}) {
		t.Fatalf("child fill = %v, want it untouched", got)
	}
}

func TestSpringSetColorOvershootStaysInRange(t *testing.T) {
	h := newColorHost()
	s := newSpringSetBouncy(h)
	s.ColorTo("card", SpringBackground, 1, 1, 1)
	now := time.Unix(100, 0)
	for i := 0; i < 120; i++ {
		now = stepFrames(s, now, 1)
		for _, v := range rgb(h.op(0)) {
			if v < 0 || v > 1 {
				t.Fatalf("frame %d: component %v left 0..1", i, v)
			}
		}
	}
}

func TestSpringSetColorRefusals(t *testing.T) {
	h := newColorHost()
	s := newTestSet(h)
	if s.ColorTo("card", SpringX, 1, 0, 0) {
		t.Fatal("ColorTo accepted a non-color channel")
	}
	if s.ColorTo("card", SpringBackground, math.NaN(), 0, 0) {
		t.Fatal("ColorTo accepted NaN")
	}
	if s.ColorTo("nope", SpringBackground, 1, 0, 0) {
		t.Fatal("ColorTo found a missing element")
	}
	// "bare" paints a fill but no text and no border.
	if s.ColorTo("bare", SpringColor, 1, 0, 0) || s.ColorTo("bare", SpringBorder, 1, 0, 0) {
		t.Fatal("ColorTo recolored an element with no ink or border")
	}
	if s.Tracked() != 0 || s.Active() {
		t.Fatalf("refused colors left state behind: tracked=%d active=%v", s.Tracked(), s.Active())
	}
}

func TestSpringSetColorSurvivesRedraw(t *testing.T) {
	h := newColorHost()
	s := newTestSet(h)
	s.ColorTo("card", SpringBackground, 1, 0, 0)
	now := settle(t, s, time.Unix(100, 0))
	h.redraw(colorDisplay())
	stepFrames(s, now, 1)
	if got := rgb(h.op(0)); !nearColor(got, [3]float64{1, 0, 0}) {
		t.Fatalf("fill after a redraw = %v, want the mixed color back", got)
	}
	// Going home still goes to the declared color, not the mixed one.
	s.Target("card", SpringBackground, 0)
	settle(t, s, now)
	if got := rgb(h.op(0)); !nearColor(got, [3]float64{0.2, 0.4, 0.6}) {
		t.Fatalf("fill after returning = %v, want the declared color", got)
	}
}

// A width relayout hands back a display whose unchanged ops still carry the
// written color. Rebinding twice before the next write must not read that mix
// back as the declared color.
func TestSpringSetColorRebindTwiceKeepsDeclaredBase(t *testing.T) {
	h := newColorHost()
	s := newTestSet(h)
	s.ColorTo("card", SpringBackground, 1, 0, 0)
	now := stepFrames(s, time.Unix(100, 0), 8)
	next := colorDisplay()
	copy(next.Ops, h.d.Ops)
	h.redraw(next)
	s.sync()
	s.rebind(true)
	s.rebind(true)
	s.Target("card", SpringBackground, 0)
	settle(t, s, now)
	if got := rgb(h.op(0)); !nearColor(got, [3]float64{0.2, 0.4, 0.6}) {
		t.Fatalf("declared color drifted to %v after two rebinds", got)
	}
}

func TestSpringSetColorReducedMotionSnaps(t *testing.T) {
	h := newColorHost()
	s := newTestSet(h)
	s.SetReducedMotion(true)
	s.ColorTo("card", SpringBackground, 0, 1, 0)
	if s.Active() {
		t.Fatal("a reduced-motion color should not request frames")
	}
	if got := rgb(h.op(0)); !nearColor(got, [3]float64{0, 1, 0}) {
		t.Fatalf("fill = %v, want it snapped to the tint", got)
	}
}

func TestSpringSetColorMarksDamageWithoutRelayout(t *testing.T) {
	h := newColorHost()
	s := newTestSet(h)
	s.ColorTo("card", SpringBackground, 1, 0, 0)
	h.resetCounters()
	stepFrames(s, time.Unix(100, 0), 1)
	if h.marks == 0 || h.last.Empty() {
		t.Fatal("a color step marked no damage")
	}
	if s.Stats().Relayouts != 0 {
		t.Fatalf("a color spring caused %d relayouts", s.Stats().Relayouts)
	}
}

func TestSpringSetSkewKeepsTheCenterFixed(t *testing.T) {
	h := newColorHost()
	s := newTestSet(h)
	s.Jump("card", SpringSkewX, 30)
	m := poseOf(h.op(0))
	if !within(m[2], math.Tan(30*math.Pi/180), 1e-9) || m[0] != 1 || m[1] != 0 {
		t.Fatalf("skewX 30 wrote %v, want a pure x shear", m)
	}
	cx, cy := s.elems["card"].cx, s.elems["card"].cy
	x := m[0]*cx + m[2]*cy + m[4]
	if !within(x, cx, 1e-9) {
		t.Fatalf("the painted center moved: x %v -> %v", cx, x)
	}
	s.Jump("card", SpringSkewY, -20)
	m = poseOf(h.op(0))
	if !within(m[1], math.Tan(-20*math.Pi/180), 1e-9) {
		t.Fatalf("skewY -20 wrote %v, want a y shear", m)
	}
}

func TestSpringSetSkewClampsNearNinety(t *testing.T) {
	h := newColorHost()
	s := newTestSet(h)
	s.Jump("card", SpringSkewX, 90)
	if m := poseOf(h.op(0)); math.IsInf(m[2], 0) || math.IsNaN(m[2]) || m[2] > 60 {
		t.Fatalf("skew 90 wrote an unbounded shear %v", m[2])
	}
}

func TestSpringSetSkewSettlesAndReleases(t *testing.T) {
	h := newColorHost()
	s := newTestSet(h)
	s.Target("card", SpringSkewX, 25)
	now := settle(t, s, time.Unix(100, 0))
	if !within(s.Value("card", SpringSkewX), 25, 0.1) {
		t.Fatalf("skew settled at %v, want 25", s.Value("card", SpringSkewX))
	}
	s.Target("card", SpringSkewX, 0)
	settle(t, s, now)
	if s.Tracked() != 0 {
		t.Fatalf("skew back at rest should be released, tracked=%d", s.Tracked())
	}
}

func TestSpringSetColorStepAllocatesNothing(t *testing.T) {
	h := newColorHost()
	s := newTestSet(h)
	s.ColorTo("card", SpringBackground, 1, 0, 0)
	s.Target("card", SpringSkewX, 20)
	now := stepFrames(s, time.Unix(100, 0), 2)
	allocs := testing.AllocsPerRun(20, func() {
		now = now.Add(testFrame)
		s.Step(now)
	})
	if allocs != 0 {
		t.Fatalf("a color and skew step allocated %v times, want 0", allocs)
	}
}
