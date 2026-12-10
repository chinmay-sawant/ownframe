package toggle

import (
	"bytes"
	"context"
	"image/color"
	"image/png"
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

// trackColor reads the picture at the left edge of the track, away from the knob.
func trackColor(t *testing.T, a *App, id string) color.RGBA {
	t.Helper()
	b, ok := a.Page().BoxByID(id)
	if !ok {
		t.Fatalf("no box %q", id)
	}
	img, err := png.Decode(bytes.NewReader(a.Page().Probe().PNG()))
	if err != nil {
		t.Fatal(err)
	}
	k := float64(img.Bounds().Dx()) / float64(DefaultWidth)
	c, _ := color.RGBAModel.Convert(img.At(int((b.X+b.W-4)*k), int((b.Y+b.H-3)*k))).(color.RGBA)

	return c
}

func near(a, b color.RGBA, tol int) bool {
	d := func(x, y uint8) int { return int(math.Abs(float64(x) - float64(y))) }

	return d(a.R, b.R) <= tol && d(a.G, b.G) <= tol && d(a.B, b.B) <= tol
}

func TestSwitchesStartOffAndAtRest(t *testing.T) {
	a := newApp(t)
	if a.Springs().Active() {
		t.Fatal("a new page must not animate")
	}
	for _, s := range a.sw {
		if a.On(s.track) {
			t.Fatalf("%s starts on", s.track)
		}
		if got := a.Springs().Value(s.knob, ownframe.SpringX); got != 0 {
			t.Fatalf("%s knob offset = %v, want 0", s.knob, got)
		}
	}
}

func TestClickMovesTheKnobAndMixesTheTrackColor(t *testing.T) {
	for _, s := range newApp(t).sw {
		t.Run(s.track, func(t *testing.T) {
			a := newApp(t)
			off := trackColor(t, a, s.track)
			now := time.Unix(0, 0)
			a.Springs().Step(now)

			click(t, a, s.track)
			if !a.On(s.track) || !a.Springs().Active() {
				t.Fatalf("a click must turn %s on and start the springs", s.track)
			}
			now = settle(t, a, now)
			if got := a.Springs().Value(s.knob, ownframe.SpringX); math.Abs(got-knobTravel) > 1e-6 {
				t.Fatalf("knob offset = %v after settling on, want %v", got, float64(knobTravel))
			}
			if on := trackColor(t, a, s.track); !near(on, onColor(), 4) || near(on, off, 20) {
				t.Fatalf("track color = %v on, off was %v, want %v", on, off, onColor())
			}

			click(t, a, s.knob)
			settle(t, a, now)
			if a.On(s.track) {
				t.Fatalf("a second click, on the knob, must turn %s off", s.track)
			}
			if got := a.Springs().Value(s.knob, ownframe.SpringX); math.Abs(got) > 1e-6 {
				t.Fatalf("knob offset = %v after settling off, want 0", got)
			}
			if got := trackColor(t, a, s.track); !near(got, off, 4) {
				t.Fatalf("track color = %v after turning off, want the declared %v", got, off)
			}
		})
	}
}

// A click while the knob is moving bends the motion: the offset does not jump.
func TestClickMidFlightKeepsTheKnobContinuous(t *testing.T) {
	a := newApp(t)
	now := time.Unix(0, 0)
	a.Springs().Step(now)
	click(t, a, "track-dark")
	for range 6 {
		now = now.Add(frame)
		a.Springs().Step(now)
	}
	before := a.Springs().Value("knob-dark", ownframe.SpringX)
	if before <= 0 || before >= knobTravel {
		t.Fatalf("knob at %v after six frames, want it in flight", before)
	}
	click(t, a, "track-dark")
	if after := a.Springs().Value("knob-dark", ownframe.SpringX); math.Abs(after-before) > 1e-9 {
		t.Fatalf("knob jumped from %v to %v on a click mid-flight", before, after)
	}
	if v := a.Springs().Velocity("knob-dark", ownframe.SpringX); v <= 0 {
		t.Fatalf("velocity = %v after the retarget, want it kept (still moving right)", v)
	}
}
