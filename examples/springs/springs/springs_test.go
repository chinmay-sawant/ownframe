package springs

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

const frame = time.Second / 60

func newApp(t *testing.T) *App {
	t.Helper()
	app, err := New()
	if err != nil {
		t.Fatal(err)
	}

	return app
}

// click hits the center of the element's laid-out box.
func click(t *testing.T, a *App, id string) {
	t.Helper()
	b, ok := a.Page().BoxByID(id)
	if !ok {
		t.Fatalf("no box %q", id)
	}
	if err := a.Page().Click(context.Background(), b.X+b.W/2, b.Y+b.H/2); err != nil {
		t.Fatal(err)
	}
}

func settle(t *testing.T, a *App, now time.Time) time.Time {
	t.Helper()
	for i := 0; a.Springs().Active(); i++ {
		if i > 1200 {
			t.Fatal("springs never settled")
		}
		now = now.Add(frame)
		a.Springs().Step(now)
	}

	return now
}

func firstOp(t *testing.T, a *App, id string) *ownframe.DisplayOp {
	t.Helper()
	d := a.Page().Probe().Display()
	for _, b := range d.Boxes {
		if b.ID != id {
			continue
		}
		for i := range d.Ops {
			if len(b.OperationIDs) > 0 && d.Ops[i].ID == b.OperationIDs[0] {
				return &d.Ops[i]
			}
		}
	}
	t.Fatalf("no ops for %q", id)

	return nil
}

func TestPanelsStartHidden(t *testing.T) {
	a := newApp(t)
	if a.Springs().Active() {
		t.Fatal("the hidden pose must be placed, not animated")
	}
	if m := firstOp(t, a, "drawer").Transform(); math.Abs(m.E-drawerOffset*0.75) > 1e-9 {
		t.Fatalf("drawer at %vpt, want %v", m.E, drawerOffset*0.75)
	}
	if got := a.Springs().Value("sheet", ownframe.SpringY); got != sheetOffset {
		t.Fatalf("sheet offset = %v, want %v", got, float64(sheetOffset))
	}
	if got := a.Springs().Value("sheet", ownframe.SpringScale); got != sheetScale {
		t.Fatalf("sheet scale = %v, want %v", got, sheetScale)
	}
	if got := firstOp(t, a, "sheet").Alpha; got <= 0 || got > 0.01 {
		t.Fatalf("hidden sheet alpha = %v, want nearly invisible", got)
	}
}

// TestHiddenPanelsDoNotCoverControls guards the layout rule in the template:
// hit boxes stay at the laid-out place, so a hidden panel must not overlap a
// button.
func TestHiddenPanelsDoNotCoverControls(t *testing.T) {
	a := newApp(t)
	for _, panel := range []string{"drawer", "sheet"} {
		p, _ := a.Page().BoxByID(panel)
		for _, id := range controlIDs {
			c, ok := a.Page().BoxByID(id)
			if !ok {
				t.Fatalf("no control %q", id)
			}
			overlap := c.X < p.X+p.W && p.X < c.X+c.W && c.Y < p.Y+p.H && p.Y < c.Y+c.H
			if overlap {
				t.Errorf("hidden %s (%v,%v %vx%v) covers %s (%v,%v %vx%v)", panel, p.X, p.Y, p.W, p.H, id, c.X, c.Y, c.W, c.H)
			}
		}
	}
}

func TestDrawerSlidesInAndOut(t *testing.T) {
	a := newApp(t)
	click(t, a, "open-drawer")
	if !a.Springs().Active() {
		t.Fatal("opening did not start a spring")
	}
	now := settle(t, a, time.Unix(1, 0))
	if m := firstOp(t, a, "drawer").Transform(); m.E != 0 {
		t.Fatalf("open drawer at %vpt, want its laid-out place", m.E)
	}
	click(t, a, "close-drawer")
	settle(t, a, now)
	if m := firstOp(t, a, "drawer").Transform(); math.Abs(m.E-drawerOffset*0.75) > 1e-9 {
		t.Fatalf("closed drawer at %vpt", m.E)
	}
}

func TestSheetScalesAndFades(t *testing.T) {
	a := newApp(t)
	click(t, a, "open-sheet")
	settle(t, a, time.Unix(1, 0))
	op := firstOp(t, a, "sheet")
	if m := op.Transform(); m.A != 1 || m.F != 0 {
		t.Fatalf("open sheet transform %+v, want identity", m)
	}
	if op.Alpha != 0 && op.Alpha != 1 {
		t.Fatalf("open sheet alpha = %v, want its own (unset)", op.Alpha)
	}
}

func TestHiddenSheetIgnoresItsCloseButton(t *testing.T) {
	a := newApp(t)
	click(t, a, "close-sheet") // the hidden sheet still has a hit box
	if a.Springs().Active() {
		t.Fatal("clicking a hidden sheet's close button animated something")
	}
}

func TestToggleRetargetsWithVelocity(t *testing.T) {
	a := newApp(t)
	click(t, a, "track")
	now := time.Unix(1, 0)
	for range 6 {
		now = now.Add(frame)
		a.Springs().Step(now)
	}
	v := a.Springs().Velocity("knob", ownframe.SpringX)
	x := a.Springs().Value("knob", ownframe.SpringX)
	if v == 0 || x <= 0 || x >= knobTravel {
		t.Fatalf("knob x=%v v=%v, want it mid-flight", x, v)
	}
	click(t, a, "knob") // toggle back while it moves
	if a.Springs().Value("knob", ownframe.SpringX) != x || a.Springs().Velocity("knob", ownframe.SpringX) != v {
		t.Fatal("clicking mid-flight reset the knob's position or velocity")
	}
	settle(t, a, now)
	// The knob came home and was released. The two hidden panels stay parked
	// away from rest, so a Redraw can restore their pose.
	if a.Springs().Tracked() != 2 {
		t.Fatalf("tracked = %d, want the two hidden panels", a.Springs().Tracked())
	}
}

func TestReducedMotionButtonSnaps(t *testing.T) {
	a := newApp(t)
	click(t, a, "reduce")
	if !a.Springs().ReducedMotion() {
		t.Fatal("button did not enable reduced motion")
	}
	click(t, a, "open-drawer")
	if a.Springs().Active() {
		t.Fatal("reduced motion left a spring running")
	}
	if m := firstOp(t, a, "drawer").Transform(); m.E != 0 {
		t.Fatalf("drawer at %vpt, want it open at once", m.E)
	}
	click(t, a, "reduce")
	if a.Springs().ReducedMotion() {
		t.Fatal("second click did not turn reduced motion off")
	}
}

// controlIDs are every clickable box a hidden panel must stay clear of.
var controlIDs = []string{
	"track", "open-drawer", "open-sheet", "reduce", "left", "right",
	"lane-soft", "lane-bouncy", "lane-slide", "lane-width", "lane-spin", "lane-pop", "lane-fade", "lane-combo",
	"lane-lean", "lane-tint", "lane-height", "lane-margin", "lane-padding", "lane-siblings", "lane-gradient",
	"css-lane-move", "css-lane-spin", "css-lane-pop", "css-lane-fade", "css-lane-combo",
	"css-lane-lean", "css-lane-bounce", "css-lane-color", "css-lane-tcolor", "css-lane-width",
}
