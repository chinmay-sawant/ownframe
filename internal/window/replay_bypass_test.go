package window

import (
	"image"
	"testing"
)

// motionScreen is a dirtyScreen that also reports CSS motion.
type motionScreen struct {
	*dirtyScreen
	motion bool
}

func (m *motionScreen) MotionActive() bool { return m.motion }

func bypassShell(ticking, motion bool) (*shell, *motionScreen) {
	screen := &motionScreen{dirtyScreen: &dirtyScreen{fakeScreen: &fakeScreen{width: 1000, height: 800}}, motion: motion}
	screen.display = partialDisplay(1000, 1600)
	screen.gen = 1
	screen.ticking = ticking
	screen.frame = ticking
	s := newDirtyShell(screen.dirtyScreen)
	s.app = screen
	s.frameOptIn = ticking

	return s, screen
}

func TestDirtyAreaCapsAtTheView(t *testing.T) {
	view := image.Rect(0, 0, 100, 100)
	got := dirtyArea([]image.Rectangle{image.Rect(0, 0, 100, 100), image.Rect(0, 0, 100, 100)}, view)
	if got != 100*100 {
		t.Fatalf("overlapping damage = %d, want the view area", got)
	}
	if got := dirtyArea([]image.Rectangle{image.Rect(200, 200, 300, 300)}, view); got != 0 {
		t.Fatalf("offscreen damage = %d", got)
	}
}

func TestPreferDirectViewportNeedsAnimation(t *testing.T) {
	full := []image.Rectangle{image.Rect(0, 0, 1000, 800)}
	view := image.Rect(0, 0, 1000, 800)

	idle, _ := bypassShell(false, false)
	if idle.preferDirectViewport(full, view, 1000, 800) {
		t.Fatal("a static page must keep the tile grid")
	}

	ticking, _ := bypassShell(true, false)
	if !ticking.preferDirectViewport(full, view, 1000, 800) {
		t.Fatal("a ticking page that damages the viewport must bypass the grid")
	}

	quiet, _ := bypassShell(true, false)
	quiet.frameOptIn = false
	if quiet.preferDirectViewport(full, view, 1000, 800) {
		t.Fatal("a ticking page whose tick changed nothing must keep the tile grid")
	}

	css, _ := bypassShell(false, true)
	if !css.preferDirectViewport(full, view, 1000, 800) {
		t.Fatal("CSS motion that damages the viewport must bypass the grid")
	}
}

func TestPreferDirectViewportRatio(t *testing.T) {
	s, _ := bypassShell(true, false)
	view := image.Rect(0, 0, 1000, 800)

	below := []image.Rectangle{image.Rect(0, 0, 1000, 399)}
	if s.preferDirectViewport(below, view, 1000, 800) {
		t.Fatal("under half the viewport must keep the tile grid")
	}
	half := []image.Rectangle{image.Rect(0, 0, 1000, 400)}
	if !s.preferDirectViewport(half, view, 1000, 800) {
		t.Fatal("half the viewport must bypass the grid")
	}
	if s.preferDirectViewport(nil, view, 1000, 800) || s.preferDirectViewport(half, view, 0, 0) {
		t.Fatal("no damage or no viewport must keep the tile grid")
	}
}

// TestBypassReturnsToTilesWhenIdle walks the lifecycle: tiles, bypass while
// the animation covers the viewport, and tiles again when it stops or shrinks.
func TestBypassReturnsToTilesWhenIdle(t *testing.T) {
	s, screen := bypassShell(true, false)
	s.screenW, s.screenH = 1000, 800

	if got := s.replaySurface(); got.mode != surfaceTiles || got.bypass {
		t.Fatalf("no damage yet: mode %d bypass %v", got.mode, got.bypass)
	}

	// One dense tile frame is not enough: the first build of the grid is dense.
	s.observeTileFrame([]repaintPlan{{mode: repaintBuffer, rect: image.Rect(0, 0, 1000, 800)}})
	if got := s.replaySurface(); got.mode != surfaceTiles || got.bypass {
		t.Fatalf("one dense frame: mode %d bypass %v", got.mode, got.bypass)
	}
	// A blit changes no pixels and does not extend the streak.
	s.observeTileFrame([]repaintPlan{{mode: repaintBlit, rect: image.Rect(0, 0, 1000, 800)}})
	if s.bypass.streak != 0 {
		t.Fatalf("a blit left streak %d", s.bypass.streak)
	}

	// Two dense frames in a row while animating.
	for range denseFramesToBypass {
		s.observeTileFrame([]repaintPlan{{mode: repaintRect, rect: image.Rect(0, 0, 1000, 800)}})
	}
	if got := s.replaySurface(); got.mode != surfaceDirect || !got.bypass {
		t.Fatalf("dense animation: mode %d bypass %v", got.mode, got.bypass)
	}
	if !s.bypass.active {
		t.Fatal("bypass state not recorded")
	}

	// A bypassed frame records the damage it took, and a small one ends it.
	screen.rects, screen.ok = []image.Rectangle{image.Rect(0, 0, 50, 50)}, true
	s.bypass.take(screen, s.visibleRect())
	if got := s.replaySurface(); got.mode != surfaceTiles || got.bypass || s.bypass.active {
		t.Fatalf("small damage must return to tiles: mode %d bypass %v active %v", got.mode, got.bypass, s.bypass.active)
	}

	// Dense damage again, then the animation stops.
	s.bypass.streak = denseFramesToBypass
	if got := s.replaySurface(); got.mode != surfaceDirect {
		t.Fatalf("dense animation again: mode %d", got.mode)
	}
	s.frameOptIn = false
	if got := s.replaySurface(); got.mode != surfaceTiles || s.bypass.active {
		t.Fatalf("a stopped animation must return to tiles: mode %d", got.mode)
	}
}

func TestBypassTakeWithoutDamageList(t *testing.T) {
	var b directBypass
	view := image.Rect(0, 0, 10, 10)

	b.take(nil, view)
	if len(b.rects) != 1 || b.rects[0] != view {
		t.Fatalf("no damage taker = %v, want the view", b.rects)
	}

	screen := &dirtyScreen{fakeScreen: &fakeScreen{}}
	b.take(screen, view)
	if len(b.rects) != 1 || b.rects[0] != view {
		t.Fatalf("unknown damage = %v, want the view", b.rects)
	}
	if screen.takes != 1 {
		t.Fatalf("takes = %d, want the frame's damage consumed once", screen.takes)
	}
}
