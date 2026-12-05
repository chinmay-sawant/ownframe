package bitmap_test

import (
	"context"
	"fmt"
	"image"
	"math"
	"testing"

	"github.com/chinmay-sawant/ownframe/internal/bitmap"
	"github.com/chinmay-sawant/ownframe/internal/render"
)

// TestSoftwarePainterGradientTextViewport: Viewport moves the page by a
// matrix, so a scrolled view and a 2x view must keep the gradient on the
// glyphs; compare the slice picture with the whole paint.
func TestSoftwarePainterGradientTextViewport(t *testing.T) {
	t.Parallel()

	d, err := render.DisplayList(context.Background(), fmt.Sprintf(textFillHTML, "slice"), 240, 140)
	if err != nil {
		t.Fatal(err)
	}

	for _, zoom := range []float64{1, 2} {
		view, viewErr := bitmap.Viewport(d, image.Rect(0, int(4*zoom), int(240*zoom), int(140*zoom)), zoom)
		if viewErr != nil || view == nil {
			t.Fatalf("zoom %v: viewport: %v", zoom, viewErr)
		}

		// The last line sits at y=98..128 on the page; the view starts 4px down.
		y0, y1 := int(float64(98-4)*zoom), int(float64(128-4)*zoom)
		_, end := textFillEnds(view, y0, y1)

		if math.IsNaN(end) || end < 0.85 {
			t.Errorf("zoom %v: the last slice ends at gradient position %.2f, want blue", zoom, end)
		}
	}
}
