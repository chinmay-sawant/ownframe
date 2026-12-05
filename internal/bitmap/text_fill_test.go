package bitmap_test

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/chinmay-sawant/ownframe/internal/bitmap"
	"github.com/chinmay-sawant/ownframe/internal/render"
)

// The software painter draws a text run with fill-image (and a stroke-image
// outline) as a gradient seen through the glyphs. The same page painted whole,
// scrolled through Viewport, and zoomed through Viewport keeps the gradient on
// the glyphs.

// nrgbaAt reads one pixel as non-premultiplied RGBA.
func nrgbaAt(img image.Image, x, y int) color.NRGBA {
	c, _ := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)

	return c
}

const textFillHTML = `<body style="margin:0;background:#fff"><p style="margin:0;position:absolute;left:8px;top:8px;` +
	`width:214px;font-size:22px;font-weight:700;line-height:30px;fill-image:linear-gradient(90deg,#ef4444,#2563eb);` +
	`fill-break:%s">Gradients paint wrapped words, and so on to the end</p></body>`

// textFillGrad reads a pixel as a position on the red to blue gradient.
func textFillGrad(c color.NRGBA) (float64, bool) {
	red, blue := [3]float64{0xef, 0x44, 0x44}, [3]float64{0x25, 0x63, 0xeb}
	px := [3]float64{float64(c.R), float64(c.G), float64(c.B)}

	var dot, span, dist float64

	for i := range px {
		d := blue[i] - red[i]
		dot += (px[i] - red[i]) * d
		span += d * d
	}

	pos := dot / span

	for i := range px {
		want := red[i] + pos*(blue[i]-red[i])
		dist += (px[i] - want) * (px[i] - want)
	}

	return pos, c.A > 200 && math.Sqrt(dist) < 30
}

// textFillEnds returns the gradient position at the left and right end of the
// ink in rows y0 to y1 of img.
func textFillEnds(img image.Image, y0, y1 int) (float64, float64) {
	b := img.Bounds()
	left, right := -1, -1

	for x := b.Min.X; x < b.Max.X; x++ {
		for y := y0; y < y1; y++ {
			c := nrgbaAt(img, x, y)
			if int(c.R)+int(c.G)+int(c.B) < 600 {
				if left < 0 {
					left = x
				}

				right = x

				break
			}
		}
	}

	mean := func(x0, x1 int) float64 {
		sum, n := 0.0, 0

		for x := x0; x <= x1; x++ {
			for y := y0; y < y1; y++ {
				if pos, ok := textFillGrad(nrgbaAt(img, x, y)); ok {
					sum += pos
					n++
				}
			}
		}

		if n == 0 {
			return math.NaN()
		}

		return sum / float64(n)
	}

	return mean(left, left+3), mean(right-3, right)
}

func textFillLayout(t *testing.T, brk string) image.Image {
	t.Helper()

	d, err := render.DisplayList(context.Background(), fmt.Sprintf(textFillHTML, brk), 240, 140)
	if err != nil {
		t.Fatal(err)
	}

	img, err := bitmap.Paint(d)
	if err != nil || img == nil {
		t.Fatalf("software painter: %v", err)
	}

	return img
}

// TestSoftwarePainterGradientText: slice lays the four lines end to end, so
// the first line starts red and the last ends blue, while clone gives the last
// short line a whole red to blue run.
func TestSoftwarePainterGradientText(t *testing.T) {
	t.Parallel()

	slice, clone := textFillLayout(t, "slice"), textFillLayout(t, "clone")

	// The paragraph has four 30px lines from y=8.
	line := func(i int) (int, int) { return 8 + i*30, 8 + (i+1)*30 }

	y0, y1 := line(0)
	start, _ := textFillEnds(slice, y0, y1)

	y0, y1 = line(3)
	lastStart, lastEnd := textFillEnds(slice, y0, y1)
	cloneStart, cloneEnd := textFillEnds(clone, y0, y1)

	if math.IsNaN(start) || start > 0.12 {
		t.Errorf("slice first line starts at gradient position %.2f, want red (0)", start)
	}

	if math.IsNaN(lastEnd) || lastEnd < 0.88 || lastStart < 0.7 {
		t.Errorf("slice last line runs %.2f to %.2f, want the blue tail", lastStart, lastEnd)
	}

	if math.IsNaN(cloneStart) || cloneStart > 0.2 || math.IsNaN(cloneEnd) || cloneEnd < 0.8 {
		t.Errorf("clone last line runs %.2f to %.2f, want the whole gradient", cloneStart, cloneEnd)
	}
}
