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

// textFillTintImage paints the paragraph of text_fill_test.go with mix of
// green on every gradient text run.
func textFillTintImage(t *testing.T, mix float64) image.Image {
	t.Helper()

	d, err := render.DisplayList(context.Background(), fmt.Sprintf(textFillHTML, "bounding-box"), 240, 140)
	if err != nil {
		t.Fatal(err)
	}

	runs := 0

	for i := range d.Ops {
		if _, ok := d.Ops[i].TextFillImage(); ok {
			d.Ops[i].SetTextFillTint(0, 1, 0, mix)

			runs++
		}
	}

	if runs == 0 {
		t.Fatal("no gradient text run in the display")
	}

	img, err := bitmap.Paint(d)
	if err != nil || img == nil {
		t.Fatalf("software painter: %v", err)
	}

	return img
}

// TestSoftwarePainterGradientTextTint: a host tint toward green leaves the
// glyph shapes alone and moves each gradient pixel the mix of the way to
// green. No mix paints the gradient as laid out, a full mix paints green only.
func TestSoftwarePainterGradientTextTint(t *testing.T) {
	t.Parallel()

	none, half, full := textFillTintImage(t, 0), textFillTintImage(t, 0.5), textFillTintImage(t, 1)
	plain := textFillLayout(t, "bounding-box")

	b := none.Bounds()
	core := 0

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			g := nrgbaAt(none, x, y)
			if g != nrgbaAt(plain, x, y) {
				t.Fatalf("mix 0 changed the pixel at %d,%d", x, y)
			}

			// A gradient pixel is at least 371 bright over three channels, so
			// a sum up to 420 keeps the pixels the glyph covers almost fully.
			if int(g.R)+int(g.G)+int(g.B) > 420 {
				continue
			}

			core++

			f, h := nrgbaAt(full, x, y), nrgbaAt(half, x, y)
			if f.G < 250 || f.R > 45 || f.B > 45 {
				t.Fatalf("mix 1 at %d,%d is %v, want green", x, y, f)
			}

			// Linear in coverage: half is the mean of none and full.
			want := [3]float64{(float64(g.R) + float64(f.R)) / 2, (float64(g.G) + float64(f.G)) / 2, (float64(g.B) + float64(f.B)) / 2}
			got := [3]float64{float64(h.R), float64(h.G), float64(h.B)}

			for i := range want {
				if math.Abs(want[i]-got[i]) > 6 {
					t.Fatalf("mix 0.5 at %d,%d is %v, want about %v", x, y, h, want)
				}
			}
		}
	}

	if core < 200 {
		t.Fatalf("only %d gradient ink pixels, the paragraph did not paint", core)
	}
}
