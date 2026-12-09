package springs

import (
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
