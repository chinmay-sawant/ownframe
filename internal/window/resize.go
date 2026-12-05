package window

import (
	"errors"
	"github.com/hajimehoshi/ebiten/v2"
	"math"
	"time"
)

// relayoutEvery caps how often a drag relayouts the page. A size change
// inside that window keeps the previous frame scaled to the window instead.
const relayoutEvery = 100 * time.Millisecond

// resize commits the page viewport to the page: the pending window size
// minus the devtools dock when it is open. While the size keeps changing it
// relayouts at most every relayoutEvery; a size that held still for one
// update commits at once, so a drag ends on its final size.
func (s *shell) resize() error {
	moving := s.moving
	s.moving = false
	s.placeTitlebarWindow()

	if !s.fullscreenNow() {
		s.monitorFit.step(s.windowDrag.active, nativeFitProbe, nativeFitApply)
	}

	completeManualMaximize(s.outerW, s.outerH)
	adoptExternalMaximize()
	retryManualRestore(s.windowDrag.active)
	retryWindowedRestore(s.windowDrag.active)
	s.traceWindowGeometry()

	takeStartMaximize := false
	chromeMu.Lock()
	if pendingStartMaximize {
		// A remembered WM maximize from placement: the pre-loop call never
		// takes effect, so maximize once the window exists.
		pendingStartMaximize = false
		takeStartMaximize = true
	}
	chromeMu.Unlock()
	if takeStartMaximize {
		ebiten.MaximizeWindow()
	}

	wantW, wantH := s.viewOf(s.pendingW, s.pendingH)
	wantW, wantH = s.layoutSize(wantW, wantH)
	haveW, haveH := s.app.Size()
	if wantW == haveW && wantH == haveH {
		s.syncPlacement()

		return nil
	}

	if s.windowDrag.active {
		// A titlebar drag moves the window; it does not resize it. A
		// size report that lands mid-drag (monitor scale seam) must not
		// trigger a full relayout storm under the hand. The commit lands
		// on release, when the drag goes inactive and the sizes still
		// differ. The in-between frames keep the previous frame scaled.
		if moving {
			windowTracef("resize deferred during ownframe drag outside=%dx%d page=%dx%d", s.pendingW, s.pendingH, haveW, haveH)
		}
		return nil
	}

	if moving && !s.zoomSwitched && time.Since(s.lastRelayout) < relayoutEvery {
		s.skipped++
		windowTracef("resize throttled outside=%dx%d page=%dx%d skipped=%d", s.pendingW, s.pendingH, haveW, haveH, s.skipped)

		return nil
	}

	windowTracef("resize commit start outside=%dx%d viewport=%dx%d page=%dx%d moving=%t", s.pendingW, s.pendingH, wantW, wantH, haveW, haveH, moving)
	s.setLayoutSize(wantW, wantH)

	if err := s.app.Redraw(s.ctx); err != nil {
		return err
	}

	s.lastRelayout = time.Now()
	s.zoomSwitched = false
	s.commits++

	if err := s.syncImage(); err != nil && !errors.Is(err, errNoImage) {
		return err
	}
	windowTracef("resize committed outside=%dx%d viewport=%dx%d commits=%d", s.pendingW, s.pendingH, wantW, wantH, s.commits)

	// maximizeNudge re-asserts the configured window size while maximized.
	// A client-set size travels the normal presentation path, so on systems
	// whose compositor mispresents a maximized undecorated window the
	// re-assert can snap it back. Where the size already matches it is a
	// no-op: same-size sets change nothing. Position is left alone; only
	// the size is ever re-asserted.
	if ebiten.IsWindowMaximized() && !isWSLg() {
		ebiten.SetWindowSize(s.outerW, s.outerH+s.titlebarInset())
	}

	s.syncPlacement()

	return s.refreshState()
}

// Layout records the outside size. The commit happens in resize on the
// next update, so a burst of events between updates costs one relayout.
//
// The canvas is always the real window, so text and shapes can paint at full
// resolution. The page zoom only changes the layout viewport: pendingW and
// screenW are the real page area divided by the zoom, the size the page lays
// out at. Scroll, hit testing, and the page's own coordinates stay in those
// layout pixels, and the window paints them scaled up by the zoom.
func (s *shell) Layout(outsideWidth, outsideHeight int) (int, int) {
	zoom := s.zoom()
	if zoom != s.laidZoom {
		s.zoomSwitched = s.laidZoom != 0
		s.laidZoom = zoom
	}

	canvasWidth, canvasHeight := outsideWidth, outsideHeight
	if s.titlebar.enabled {
		storeContentTop(s.titlebarInset())
	}
	outsideHeight -= s.titlebarInset()
	if outsideWidth < 1 {
		outsideWidth = 1
	}

	if outsideHeight < 1 {
		outsideHeight = 1
	}

	s.outerW, s.outerH = outsideWidth, outsideHeight
	outsideWidth, outsideHeight = zoomedSize(outsideWidth, zoom), zoomedSize(outsideHeight, zoom)

	if outsideWidth != s.pendingW || outsideHeight != s.pendingH {
		windowTracef("resize layout event old=%dx%d new=%dx%d", s.pendingW, s.pendingH, outsideWidth, outsideHeight)
		s.imeLayoutChanged(outsideWidth, outsideHeight)
		s.moving = true
	}

	s.pendingW = outsideWidth
	s.pendingH = outsideHeight
	s.screenW = outsideWidth
	s.screenH = outsideHeight

	return max(1, canvasWidth), max(1, canvasHeight)
}

// refreshState re-resolves hover and press against the boxes the committed
// relayout just produced. The point is the cursor from the last pointer
// pass, mapped into the new frame. Hover and Press redraw only when the id
// under it changed, so a relayout that moves no control costs no cascade.
func (s *shell) refreshState() error {
	px, py := s.contentPointAt(s.cursorX, s.cursorY)

	if err := s.ptr().Hover(s.ctx, px, py); err != nil {
		return err
	}

	if !s.mouseDown {
		return nil
	}

	return s.ptr().Press(s.ctx, px, py)
}

// zoomedSize is a window length in layout pixels at zoom. It rounds up, so
// the scaled canvas always covers the window.
func zoomedSize(length int, zoom float64) int {
	if zoom <= 0 || zoom == 1 {
		return length
	}

	return max(1, int(math.Ceil(float64(length)/zoom)))
}

// pagePoint maps a real window point onto layout pixels, the units the page,
// the scroll offsets, and the chrome layer use. The titlebar sits above the
// page (negative y) and keeps real pixels.
func (s *shell) pagePoint(x, y int) (int, int) {
	zoom := s.zoom()
	if zoom == 1 || y < 0 {
		return x, y
	}

	return int(math.Floor(float64(x) / zoom)), int(math.Floor(float64(y) / zoom))
}
