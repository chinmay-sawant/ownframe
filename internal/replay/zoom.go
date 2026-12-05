package replay

import (
	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/hajimehoshi/ebiten/v2"
	"math"
)

// zoomView is the display DrawZoomed hands the painters: the same ops under a
// points-per-pixel and canvas size that match the zoomed device pixels, so the
// bounds, culling, chunk, and layer code all work in one pixel space. It keeps
// a stable address while the source display and the zoom do, so the plan and
// layer caches keyed on the display keep hitting.
type zoomView struct {
	src  *layout.Display
	zoom float64
	view layout.Display
}

// zoomed returns display seen at zoom, refreshed from the source each call so
// ops patched in place and moved fields stay current.
func (renderer *Renderer) zoomed(display *layout.Display, zoom float64) *layout.Display {
	v := renderer.zoom
	if v == nil || v.src != display || v.zoom != zoom {
		// A new zoom is a new pixel space: its chunk plan, bake boxes, and
		// layers must not be reused from the old one, so it gets a new
		// address and the old view's cached plans are dropped.
		if v != nil {
			renderer.EvictDisplay(&v.view)
		}
		v = &zoomView{src: display, zoom: zoom}
		renderer.zoom = v
	}

	v.view = *display
	if display.PointsPerPixel > 0 {
		v.view.PointsPerPixel = display.PointsPerPixel / zoom
	}
	v.view.Width = int(math.Ceil(float64(display.Width) * zoom))
	v.view.Height = int(math.Ceil(float64(display.Height) * zoom))

	return &v.view
}

// DrawZoomed is DrawVisiblePinned with the page drawn at zoom times its layout
// size: the geometry, glyph sizes, borders, radii, and blurs all scale, and
// every shape and glyph is rasterized at the final size instead of scaled
// after the fact. dx, dy, pinDx, and pinDy are device pixels, so the window
// passes its scroll offset times the zoom.
func (renderer *Renderer) DrawZoomed(dst *ebiten.Image, display *layout.Display, zoom, dx, dy float64, pinZ int, pinDx, pinDy float64) {
	if zoom <= 0 || zoom == 1 {
		renderer.DrawVisiblePinned(dst, display, dx, dy, pinZ, pinDx, pinDy)

		return
	}

	if dst == nil || display == nil {
		return
	}

	pxPerPt = basePxPerPt * zoom
	defer func() { pxPerPt = basePxPerPt }()

	renderer.DrawVisiblePinned(dst, renderer.zoomed(display, zoom), dx, dy, pinZ, pinDx, pinDy)
}

// DrawZoomed draws display at zoom with the default renderer.
func DrawZoomed(dst *ebiten.Image, display *layout.Display, zoom, dx, dy float64, pinZ int, pinDx, pinDy float64) {
	defaultRenderer.DrawZoomed(dst, display, zoom, dx, dy, pinZ, pinDx, pinDy)
}
