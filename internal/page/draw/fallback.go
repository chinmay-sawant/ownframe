package draw

import (
	"image"
	"strings"
	"time"

	"github.com/chinmay-sawant/blinkless/layout"
)

const (
	// maxBitmapPixels matches skialess/bitmap's 64 MP single-canvas limit.
	maxBitmapPixels = 64 * 1024 * 1024
	// defaultFallbackViewportW and defaultFallbackViewportH bound the painted
	// region when a caller passes an empty viewport for an oversized display.
	defaultFallbackViewportW = 1280
	defaultFallbackViewportH = 800
)

// Bitmap is the picture and the patch counts a bitmap frame records.
// Changed and Added are the operation count. Regions is 1. Full is true.
type Bitmap struct {
	Image   image.Image
	Changed int
	Added   int
	Regions int
	Full    bool
}

// ExceedsBitmapCap reports whether d's full-page canvas would exceed the
// software rasterizer's pixel budget.
func ExceedsBitmapCap(d *layout.Display) bool {
	if d == nil || d.Width <= 0 || d.Height <= 0 {
		return false
	}

	return d.Width > maxBitmapPixels/d.Height
}

func isPixelCapError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()

	return strings.Contains(msg, "canvas exceeds") ||
		strings.Contains(msg, "canvas and blend buffers exceed")
}

// clampFallbackViewport returns a non-empty viewport rectangle inside display
// that stays within maxBitmapPixels.
func clampFallbackViewport(display *layout.Display, view image.Rectangle) image.Rectangle {
	bounds := image.Rect(0, 0, display.Width, display.Height)
	rect := view.Intersect(bounds)
	if rect.Empty() {
		w := min(display.Width, defaultFallbackViewportW)
		h := min(display.Height, defaultFallbackViewportH)
		rect = image.Rect(0, 0, w, h)
	}
	if rect.Dx() > 0 && rect.Dy() > maxBitmapPixels/rect.Dx() {
		rect.Max.Y = rect.Min.Y + max(1, maxBitmapPixels/rect.Dx())
	}

	return rect
}

// PaintBitmap paints display, and when track is true stores the paint duration in paintTime.
// A nil display or a Picture error returns the error. A nil paintTime skips the store.
// Displays exceeding the software rasterizer's pixel cap are painted as a
// clamped viewport region rather than failing.
func PaintBitmap(track bool, paintTime *time.Duration, display *layout.Display) (Bitmap, error) {
	return PaintBitmapViewport(track, paintTime, display, image.Rectangle{})
}

// PaintBitmapViewport paints display, falling back to a viewport-clipped
// region paint via bitmap.Viewport when the full-page canvas would exceed the
// pixel cap (e.g. tall documents on PathBitmap).
func PaintBitmapViewport(
	track bool, paintTime *time.Duration, display *layout.Display, view image.Rectangle,
) (Bitmap, error) {
	if display == nil {
		return Bitmap{}, nil
	}
	start := Clock(track)

	var (
		img image.Image
		err error
	)
	if ExceedsBitmapCap(display) {
		img, err = PictureViewport(display, clampFallbackViewport(display, view))
	} else {
		img, err = Picture(display)
		if isPixelCapError(err) {
			img, err = PictureViewport(display, clampFallbackViewport(display, view))
		}
	}
	if err != nil {
		return Bitmap{}, err
	}
	if paintTime != nil {
		Note(track, paintTime, start)
	}

	ops := len(display.Ops)

	return Bitmap{
		Image:   img,
		Changed: ops,
		Added:   ops,
		Regions: 1,
		Full:    true,
	}, nil
}
