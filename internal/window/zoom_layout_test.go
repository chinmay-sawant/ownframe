package window

import (
	"context"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// TestLayoutDividesWindowByZoom checks the canvas stays the real window while
// the page viewport shrinks: the page lays out at window size / zoom and the
// window paints it back up at full resolution.
func TestLayoutDividesWindowByZoom(t *testing.T) {
	cases := []struct {
		zoom         float64
		wantW, wantH int
	}{
		{1, 800, 600},
		{2, 400, 300},
		{0.5, 1600, 1200},
		{1.1, 728, 546}, // rounds up so the canvas covers the window
	}

	for _, c := range cases {
		s := &shell{app: &fakeScreen{width: 800, height: 600}, pageZoom: c.zoom}

		w, h := s.Layout(800, 600)
		if w != 800 || h != 600 {
			t.Errorf("zoom %v: canvas = %dx%d, want the real window 800x600", c.zoom, w, h)
		}
		if s.pendingW != c.wantW || s.screenW != c.wantW || s.pendingH != c.wantH || s.screenH != c.wantH {
			t.Errorf("zoom %v: page viewport = %dx%d, want %dx%d", c.zoom, s.screenW, s.screenH, c.wantW, c.wantH)
		}
		if s.outerW != 800 || s.outerH != 600 {
			t.Errorf("zoom %v: real window = %dx%d, want 800x600", c.zoom, s.outerW, s.outerH)
		}
	}
}

// TestLayoutZoomSwitchCommitsAtOnce checks a zoom change is flagged, so the
// relayout skips the drag throttle, and that the first Layout is not a switch.
func TestLayoutZoomSwitchCommitsAtOnce(t *testing.T) {
	s := &shell{app: &fakeScreen{width: 800, height: 600}, pageZoom: 1}

	s.Layout(800, 600)
	if s.zoomSwitched {
		t.Fatal("first Layout flagged a zoom switch")
	}

	s.Layout(800, 600)
	if s.zoomSwitched {
		t.Fatal("unchanged zoom flagged a switch")
	}

	s.zoomBy(zoomStep)
	s.Layout(800, 600)
	if !s.zoomSwitched {
		t.Fatal("zoom change not flagged")
	}
}

// TestLayoutTitlebarKeepsRealHeight checks the titlebar stays at its own size:
// it comes off the real window height before the page area divides by the zoom.
func TestLayoutTitlebarKeepsRealHeight(t *testing.T) {
	s := &shell{
		app:      &fakeScreen{width: 800, height: 600},
		pageZoom: 2,
		titlebar: titlebarState{enabled: true, style: headerStyle{height: 40}},
	}

	s.Layout(800, 600)

	if s.pendingH != (600-40)/2 {
		t.Errorf("page height = %d, want %d", s.pendingH, (600-40)/2)
	}
	if s.outerH != 600-40 {
		t.Errorf("real page height = %d, want %d", s.outerH, 600-40)
	}
}

// TestZoomRelayoutsPageAtZoomedSize checks the end to end path: a zoom step
// changes the logical canvas, resize relayouts the page at that size at once
// (inside the drag throttle window), and Ctrl+0 returns to the window size.
func TestZoomRelayoutsPageAtZoomedSize(t *testing.T) {
	app := &fakeScreen{width: 800, height: 600, minW: 100, minH: 100}
	s := newShell(context.Background(), app)

	s.Layout(800, 600)
	if err := s.resize(); err != nil {
		t.Fatal(err)
	}
	if app.width != 800 || app.height != 600 {
		t.Fatalf("size at 100%% = %dx%d, want 800x600", app.width, app.height)
	}
	redraws := app.redraws

	s.pageZoom = 2
	s.Layout(800, 600)
	if err := s.resize(); err != nil {
		t.Fatal(err)
	}
	if app.width != 400 || app.height != 300 {
		t.Fatalf("size at 200%% = %dx%d, want 400x300", app.width, app.height)
	}
	if app.redraws != redraws+1 {
		t.Fatalf("redraws = %d, want %d: the zoom must relayout once", app.redraws, redraws+1)
	}

	if !s.zoomKey(ebiten.Key0, true, modifiers{Control: true}) {
		t.Fatal("Ctrl+0 not consumed")
	}
	s.Layout(800, 600)
	if err := s.resize(); err != nil {
		t.Fatal(err)
	}
	if app.width != 800 || app.height != 600 {
		t.Fatalf("size after reset = %dx%d, want 800x600", app.width, app.height)
	}
}

// TestPagePointDividesZoomBelowTheTitlebar checks real window points convert to
// layout pixels, and a point on the titlebar keeps its real pixels.
func TestPagePointDividesZoomBelowTheTitlebar(t *testing.T) {
	s := &shell{app: &fakeScreen{}, pageZoom: 2}

	if x, y := s.pagePoint(101, 51); x != 50 || y != 25 {
		t.Errorf("page point = (%d,%d), want (50,25)", x, y)
	}
	if x, y := s.pagePoint(101, -3); x != 101 || y != -3 {
		t.Errorf("titlebar point = (%d,%d), want it unchanged", x, y)
	}

	one := &shell{app: &fakeScreen{}, pageZoom: 1}
	if x, y := one.pagePoint(101, 51); x != 101 || y != 51 {
		t.Errorf("point at 100%% = (%d,%d), want it unchanged", x, y)
	}
}
