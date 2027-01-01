package window

import (
	"image"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe/internal/host"
	"github.com/chinmay-sawant/ownframe/internal/window/pacing"
	"github.com/hajimehoshi/ebiten/v2"
)

// scrolledHoverShell has pushed one hover at 50,50 and then scrolled by 40.
func scrolledHoverShell(t *testing.T) (*shell, *hoverScreen) {
	t.Helper()
	s, app := newHoverShell(1)
	s.frameCommit()
	if err := s.hoverCursor(50, 50, 50, 50); err != nil {
		t.Fatal(err)
	}
	s.scrollY = 40
	s.scrollHover.scrolled(image.Pt(0, 40), time.Now())
	if app.hovers != 1 || s.scrollHover.wake.IsZero() {
		t.Fatalf("hovers = %d, wake = %v, want one hover and a pending update", app.hovers, s.scrollHover.wake)
	}

	return s, app
}

func TestScrollHoverWaitsThenDelivers(t *testing.T) {
	s, app := scrolledHoverShell(t)
	s.scrollHover.wake = time.Now().Add(time.Hour)
	if err := s.hoverCursor(50, 50, 50, 90); err != nil {
		t.Fatal(err)
	}
	if app.hovers != 1 {
		t.Fatalf("hover ran %d times while the page scrolled, want 1", app.hovers)
	}

	s.scrollHover.wake = time.Now().Add(-time.Millisecond)
	if err := s.hoverCursor(50, 50, 50, 90); err != nil {
		t.Fatal(err)
	}
	if app.hovers != 2 || s.hover.y != 90 {
		t.Fatalf("hovers = %d at y %v, want the final one at 90", app.hovers, s.hover.y)
	}
	if s.scrollHover.scrolled(image.Pt(0, 40), time.Now()); !s.scrollHover.wake.IsZero() {
		t.Fatal("a delivered update stayed pending")
	}
}

func TestScrollHoverYieldsToMoveAndPress(t *testing.T) {
	for name, tc := range map[string]struct {
		x      int
		urgent bool
	}{"move": {51, false}, "press": {50, true}} {
		t.Run(name, func(t *testing.T) {
			s, app := scrolledHoverShell(t)
			s.scrollHover.wake = time.Now().Add(time.Hour)
			s.scrollHover.urgent = tc.urgent
			if err := s.hoverCursor(tc.x, 50, float64(tc.x), 90); err != nil {
				t.Fatal(err)
			}
			if app.hovers != 2 || !s.scrollHover.wake.IsZero() {
				t.Fatalf("hovers = %d, wake = %v, want an immediate update", app.hovers, s.scrollHover.wake)
			}
		})
	}
}

type shapedHoverScreen struct {
	*hoverScreen
	shape host.Shape
}

func (s *shapedHoverScreen) CursorShape() host.Shape { return s.shape }

// The cursor shape belongs to the element that gets the hover, so it waits
// with it and then settles.
func TestScrollHoverSettlesCursor(t *testing.T) {
	s, plain := scrolledHoverShell(t)
	s.setCursor = func(ebiten.CursorShapeType) {}
	s.app = &shapedHoverScreen{hoverScreen: plain, shape: host.ShapePointer}
	s.scrollHover.wake = time.Now().Add(time.Hour)
	if err := s.hoverCursor(50, 50, 50, 90); err != nil {
		t.Fatal(err)
	}
	if s.cursor != ebiten.CursorShapeDefault {
		t.Fatalf("cursor = %v before the page settled", s.cursor)
	}
	s.scrollHover.wake = time.Now().Add(-time.Millisecond)
	if err := s.hoverCursor(50, 50, 50, 90); err != nil {
		t.Fatal(err)
	}
	if s.cursor != ebiten.CursorShapePointer {
		t.Fatalf("settled cursor = %v, want pointer", s.cursor)
	}
}

func TestScrollHoverSchedule(t *testing.T) {
	t0 := time.Unix(1000, 0)
	var h scrollHover
	h.resolved(5, 5, image.Point{})

	// A scroll every 10 ms keeps pushing the update back, up to the limit.
	for i := range 40 {
		h.live = true
		at := t0.Add(time.Duration(i) * 10 * time.Millisecond)
		h.scrolled(image.Pt(0, i+1), at)
		if want := earliest(at.Add(scrollHoverSettle), t0.Add(scrollHoverLimit)); !h.wake.Equal(want) {
			t.Fatalf("step %d wake = %v after the start, want %v", i, h.wake.Sub(t0), want.Sub(t0))
		}
	}

	// A frame whose pointer stage cannot hover leaves nothing to wake for, or
	// the window would never park.
	if h.scrolled(image.Pt(0, 41), t0); !h.wake.IsZero() {
		t.Fatal("a captured pointer left a pending hover")
	}
	// Scrolling back to the resolved offset needs no update.
	h.live = true
	h.scrolled(image.Pt(0, 1), t0)
	h.live = true
	if h.scrolled(image.Point{}, t0); !h.wake.IsZero() {
		t.Fatal("the resolved offset left a pending hover")
	}
}

func TestScrollHoldsHoverGate(t *testing.T) {
	s, _ := newHoverShell(1)
	s.scrollHover.resolved(50, 50, image.Point{})
	if s.scrollHoldsHover(50, 50) {
		t.Fatal("a still page held hover back")
	}
	s.smoothScroll.active = true
	if !s.scrollHoldsHover(50, 50) || s.scrollHoldsHover(51, 50) {
		t.Fatal("smooth scrolling must hold a resting pointer and release a moved one")
	}
	s.smoothScroll.active, s.scrollMotion.vy = false, 3
	if !s.scrollHoldsHover(51, 50) {
		t.Fatal("touch momentum must hold hover wherever the pointer is")
	}
}

// A parked window must wake for the pending update, even for a page that
// posts its own events and asked for no frame.
func TestScrollHoverWakesParkedWindow(t *testing.T) {
	t0 := time.Unix(1000, 0)
	g := &paceGame{shell: &shell{}, policy: pacing.New(t0)}
	g.policy.SetEventDriven(true)
	wake := t0.Add(200 * time.Millisecond)
	g.shell.scrollHover.wake = wake

	at, parked := t0, false
	for range 20 {
		at = at.Add(7 * time.Millisecond)
		if g.policy.Step(at, false, false, g.frameDeadline()) == pacing.ToIdle {
			parked = true
			break
		}
	}
	if !parked {
		t.Fatal("a pending hover kept the window from parking")
	}
	if g.policy.Due(wake.Add(-time.Millisecond)) || !g.policy.Due(wake) {
		t.Fatal("the parked window did not wake exactly when the hover was due")
	}
}
