package window

import (
	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/hajimehoshi/ebiten/v2"
	"image"
)

// A page zoomed past or below 100% lays out at the window size divided by the
// zoom and paints at the window's own resolution:
//
//   - the page content replays through Renderer.DrawZoomed straight onto the
//     window, so every glyph and shape is rasterized at its final size;
//   - the chrome (scrollbars, text selection, devtools, menus) keeps drawing in
//     layout pixels on a layer the size of the layout viewport, and the layer
//     is scaled up over the page when the frame ends.
//
// A page without a display list (the bitmap fallback) has no vector content to
// redraw, so its picture goes onto the layer and is scaled with it.

// zoomPaintKey identifies the inputs of a zoomed page paint. Two paints with
// the same key draw the same pixels, so the second may be skipped.
type zoomPaintKey struct {
	display          *layout.Display
	gen              uint64
	zoom             float64
	scrollX, scrollY int
	redrawX, redrawY int
	size             image.Point
	sticky           bool
}

// beginZoomedFrame points screen at the chrome layer when the page is zoomed
// and returns the function that scales the layer onto the window. At 100%
// zoom it does nothing.
func (s *shell) beginZoomedFrame(screen **ebiten.Image) func() {
	zoom := s.zoom()
	dst := *screen
	if zoom == 1 || dst == nil {
		s.zoomDst = nil
		if zoom == 1 && s.zoomLayer != nil {
			s.zoomLayer.Deallocate()
			s.zoomLayer = nil
		}

		return func() {}
	}

	bounds := dst.Bounds()
	w, h := zoomedSize(bounds.Dx(), zoom), zoomedSize(bounds.Dy(), zoom)
	if s.zoomLayer == nil || s.zoomLayer.Bounds().Dx() != w || s.zoomLayer.Bounds().Dy() != h {
		if s.zoomLayer != nil {
			s.zoomLayer.Deallocate()
		}
		s.zoomLayer = ebiten.NewImage(w, h)
	}

	s.zoomLayer.Clear()
	s.zoomDst = dst
	*screen = s.zoomLayer

	return func() {
		var op ebiten.DrawImageOptions
		op.Filter = ebiten.FilterLinear
		op.GeoM.Scale(zoom, zoom)
		dst.DrawImage(s.zoomLayer, &op)
		s.zoomDst = nil
	}
}

// drawZoomedPage replays display onto the window at the zoom.
func (s *shell) drawZoomedPage(display *layout.Display) {
	dst := s.zoomDst
	if dst == nil || display == nil {
		return
	}

	if s.viewportSticky {
		if sticky := s.stickyDisplay(); sticky != display {
			defer s.renderer.EvictDisplay(sticky)
			display = sticky
		}
	}

	zoom := s.zoom()
	key := zoomPaintKey{
		display: s.display, gen: s.app.Generation(), zoom: zoom,
		scrollX: s.scrollX, scrollY: s.scrollY, redrawX: s.redrawX, redrawY: s.redrawY,
		size: dst.Bounds().Size(), sticky: s.viewportSticky,
	}
	s.zoomClean = key == s.zoomPaint && !s.isTicking() && !s.renderer.LayersActive(s.display) && !s.viewportSticky
	s.zoomPaint = key
	fillBackground(dst, s.displayBackground(display))
	s.renderer.DrawZoomed(dst, display, zoom,
		-float64(s.scrollX)*zoom, -float64(s.scrollY)*zoom,
		s.viewportPinZ(), -float64(s.redrawX)*zoom, -float64(s.redrawY)*zoom)
}
