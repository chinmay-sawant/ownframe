package springs

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

func TestShowcaseLanesDriveTheirProperty(t *testing.T) {
	cases := []struct {
		lane, elem string
		prop       ownframe.SpringProperty
		on, off    float64
	}{
		{"lane-slide", "slide", ownframe.SpringX, slideTravelX, 0},
		{"lane-slide", "slide", ownframe.SpringY, slideTravelY, 0},
		{"lane-spin", "spin", ownframe.SpringRotate, spinDegrees, 0},
		{"lane-pop", "pop", ownframe.SpringScale, popScale, 1},
		{"lane-fade", "ghost", ownframe.SpringOpacity, ghostOpacity, 1},
		{"lane-lean", "lean", ownframe.SpringSkewX, leanDegrees, 0},
	}
	for _, c := range cases {
		a := newApp(t)
		click(t, a, c.lane)
		if !a.Springs().Active() {
			t.Fatalf("clicking %s started nothing", c.lane)
		}
		now := settle(t, a, time.Unix(1, 0))
		if got := a.Springs().Value(c.elem, c.prop); math.Abs(got-c.on) > 0.01*math.Max(1, math.Abs(c.on)) {
			t.Fatalf("%s rests at %v, want %v", c.lane, got, c.on)
		}
		click(t, a, c.elem) // the element itself toggles back too
		settle(t, a, now)
		if got := a.Springs().Value(c.elem, c.prop); math.Abs(got-c.off) > 0.01*math.Max(1, math.Abs(c.off)) {
			t.Fatalf("%s did not return, at %v want %v", c.lane, got, c.off)
		}
	}
}

func TestShowcaseComboMovesRotatesScalesAndFadesTogether(t *testing.T) {
	a := newApp(t)
	click(t, a, "lane-combo")
	settle(t, a, time.Unix(1, 0))
	want := map[ownframe.SpringProperty]float64{
		ownframe.SpringX:       comboTravel,
		ownframe.SpringRotate:  comboDegrees,
		ownframe.SpringScale:   comboScale,
		ownframe.SpringOpacity: comboOpacity,
	}
	for prop, v := range want {
		if got := a.Springs().Value("combo", prop); math.Abs(got-v) > 0.01*math.Max(1, math.Abs(v)) {
			t.Errorf("property %d rests at %v, want %v", prop, got, v)
		}
	}
	if st := a.Springs().Stats(); st.Relayouts != 0 {
		t.Fatalf("the combined motion caused %d relayouts", st.Relayouts)
	}
}

func TestShowcaseClickMidFlightKeepsVelocity(t *testing.T) {
	a := newApp(t)
	click(t, a, "lane-spin")
	now := time.Unix(1, 0)
	for range 12 {
		now = now.Add(frame)
		a.Springs().Step(now)
	}
	v := a.Springs().Velocity("spin", ownframe.SpringRotate)
	if v <= 0 {
		t.Fatalf("the spin has no speed after 12 frames: %v", v)
	}
	click(t, a, "lane-spin") // reverse while it is still turning forward
	if got := a.Springs().Velocity("spin", ownframe.SpringRotate); got != v {
		t.Fatalf("retargeting changed the speed from %v to %v", v, got)
	}
}

// tickIdle drives the page's own ticks, which is where a width spring lays its
// element out, until the springs have nothing left to do.
func tickIdle(t *testing.T, a *App) {
	t.Helper()
	for i := 0; a.Springs().Active(); i++ {
		if i > 800 {
			t.Fatal("springs never settled")
		}
		time.Sleep(5 * time.Millisecond)
		if err := a.Page().Testing().Tick(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWidthLaneGrowsTheBarAndPushesTheMarker(t *testing.T) {
	a := newApp(t)
	bar, _ := a.Page().BoxByID("stretch")
	tag, _ := a.Page().BoxByID("tag")
	click(t, a, "lane-width")
	tickIdle(t, a)
	if err := a.Springs().Err(); err != nil {
		t.Fatalf("the engine refused the width: %v", err)
	}
	grown, _ := a.Page().BoxByID("stretch")
	moved, _ := a.Page().BoxByID("tag")
	if math.Abs(grown.W-(bar.W+widthDelta)) > 0.1 {
		t.Fatalf("bar is %v wide, want %v", grown.W, bar.W+widthDelta)
	}
	if math.Abs(moved.X-(tag.X+widthDelta)) > 0.1 {
		t.Fatalf("marker is at %v, want %v: it did not reflow", moved.X, tag.X+widthDelta)
	}
	click(t, a, "stretch")
	tickIdle(t, a)
	back, _ := a.Page().BoxByID("stretch")
	if math.Abs(back.W-bar.W) > 0.1 {
		t.Fatalf("bar is %v wide after the second click, want %v", back.W, bar.W)
	}
}

func TestColorLaneMixesFillTextAndBorderAndRestoresThePicture(t *testing.T) {
	a := newApp(t)
	before := a.Page().Probe().PNG()
	parked := a.Springs().Tracked() // the hidden drawer and sheet
	click(t, a, "lane-tint")
	if !a.Springs().Active() {
		t.Fatal("clicking the color lane started nothing")
	}
	now := settle(t, a, time.Unix(1, 0))
	for _, prop := range []ownframe.SpringProperty{ownframe.SpringBackground, ownframe.SpringColor, ownframe.SpringBorder} {
		if got := a.Springs().Value("tint", prop); math.Abs(got-1) > 0.01 {
			t.Fatalf("color mix %d rests at %v, want 1", prop, got)
		}
	}
	if string(a.Page().Probe().PNG()) == string(before) {
		t.Fatal("the picture did not change")
	}
	if st := a.Springs().Stats(); st.Relayouts != 0 {
		t.Fatalf("the color lane caused %d relayouts", st.Relayouts)
	}
	click(t, a, "tint") // the chip itself toggles back
	settle(t, a, now)
	if string(a.Page().Probe().PNG()) != string(before) {
		t.Fatal("the picture did not return after the second click")
	}
	if got := a.Springs().Tracked(); got != parked {
		t.Fatalf("the restored chip is still held: tracked %d, was %d", got, parked)
	}
}

func TestHeightLaneGrowsTheBarAndPushesTheFloor(t *testing.T) {
	a := newApp(t)
	bar, _ := a.Page().BoxByID("grow")
	floor, _ := a.Page().BoxByID("floor")
	click(t, a, "lane-height")
	tickIdle(t, a)
	if err := a.Springs().Err(); err != nil {
		t.Fatalf("the engine refused the height: %v", err)
	}
	grown, _ := a.Page().BoxByID("grow")
	moved, _ := a.Page().BoxByID("floor")
	if math.Abs(grown.H-(bar.H+heightDelta)) > 0.1 {
		t.Fatalf("bar is %v tall, want %v", grown.H, bar.H+heightDelta)
	}
	if math.Abs(moved.Y-(floor.Y+heightDelta)) > 0.1 {
		t.Fatalf("floor is at %v, want %v: it did not reflow", moved.Y, floor.Y+heightDelta)
	}
	click(t, a, "grow")
	tickIdle(t, a)
	back, _ := a.Page().BoxByID("grow")
	if math.Abs(back.H-bar.H) > 0.1 {
		t.Fatalf("bar is %v tall after the second click, want %v", back.H, bar.H)
	}
}
