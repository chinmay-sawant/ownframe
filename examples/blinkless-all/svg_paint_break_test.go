package main

import (
	"image"
	"image/color"
	"math"
	"testing"
)

// The fill-break and stroke-break row draws ten pictures: fill (control, then
// bounding-box, slice, clone), stroke (the same four) and a rect (control,
// then with both breaks). Each text picture has a wide first line and a short
// second line that start at the same x. The tests read where each line starts
// and ends on the red to blue gradient from the pixels, so they check the
// painted picture and not the caption.

const (
	breakFillBase   = 0 // first fill picture (control), then 1 bounding-box, 2 slice, 3 clone
	breakStrokeBase = 4 // first stroke picture (control), then 5 bounding-box, 6 slice, 7 clone
	breakRectBase   = 8 // rect control, then 9 with both breaks
	breakTol        = 0.14
)

var (
	breakRed  = [3]float64{0xef, 0x44, 0x44} // gradient stop at 0
	breakBlue = [3]float64{0x25, 0x63, 0xeb} // gradient stop at 1
)

// breakGradient reads a pixel as a position along the gradient (0 red end, 1
// blue end). ok is false for a pixel that is not on the gradient: transparent,
// or a flat color such as the pale fill or the grey control.
func breakGradient(c color.NRGBA) (float64, bool) {
	if c.A < 200 {
		return 0, false
	}

	px := [3]float64{float64(c.R), float64(c.G), float64(c.B)}

	var dot, span, dist float64

	for i := range px {
		d := breakBlue[i] - breakRed[i]
		dot += (px[i] - breakRed[i]) * d
		span += d * d
	}

	pos := dot / span

	for i := range px {
		want := breakRed[i] + pos*(breakBlue[i]-breakRed[i])
		dist += (px[i] - want) * (px[i] - want)
	}

	return pos, math.Sqrt(dist) < 30
}

// breakLineEnds is where the ink of the rows y0 to y1 starts and ends, and the
// gradient position of the gradient pixels in the three columns at each end.
func breakLineEnds(t *testing.T, img image.Image, y0, y1 int) (left, right int, tLeft, tRight float64) {
	t.Helper()

	b := img.Bounds()
	left, right = -1, -1

	for x := b.Min.X; x < b.Max.X; x++ {
		for y := y0; y < y1; y++ {
			if nrgbaPixel(img, x, y).A > 200 {
				if left < 0 {
					left = x
				}

				right = x

				break
			}
		}
	}

	if left < 0 {
		t.Fatal("a line of text left no ink")
	}

	mean := func(x0, x1 int) float64 {
		sum, n := 0.0, 0

		for x := x0; x <= x1; x++ {
			for y := y0; y < y1; y++ {
				if pos, ok := breakGradient(nrgbaPixel(img, x, y)); ok {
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

	return left, right, mean(left, left+2), mean(right-2, right)
}

// breakLines reads both lines of a text picture. The picture is 92 svg units
// tall and the lines sit on y=34 and y=72, so the rows split at the middle.
func breakLines(t *testing.T, img image.Image) (l1, r1 int, t1 [2]float64, l2, r2 int, t2 [2]float64) {
	t.Helper()

	split := img.Bounds().Min.Y + img.Bounds().Dy()*48/92

	l1, r1, t1[0], t1[1] = breakLineEnds(t, img, img.Bounds().Min.Y, split)
	l2, r2, t2[0], t2[1] = breakLineEnds(t, img, split, img.Bounds().Max.Y)

	return
}

func breakWithin(t *testing.T, what string, got, want float64) {
	t.Helper()

	if math.IsNaN(got) || math.Abs(got-want) > breakTol {
		t.Errorf("%s: gradient position %.2f, want %.2f", what, got, want)
	}
}

// breakCheckModes checks one set of four pictures (a control and the three
// modes) starting at base.
func breakCheckModes(t *testing.T, pics []image.Image, base int, label string) {
	t.Helper()

	// The control is flat: no pixel of it sits on the gradient.
	ctl := pics[base]
	for y := ctl.Bounds().Min.Y; y < ctl.Bounds().Max.Y; y++ {
		for x := ctl.Bounds().Min.X; x < ctl.Bounds().Max.X; x++ {
			if _, ok := breakGradient(nrgbaPixel(ctl, x, y)); ok {
				t.Fatalf("%s control has a gradient pixel at %d,%d", label, x, y)
			}
		}
	}

	for i, mode := range []string{"bounding-box", "slice", "clone"} {
		l1, r1, t1, l2, r2, t2 := breakLines(t, pics[base+1+i])
		w1, w2 := float64(r1-l1), float64(r2-l2)

		if math.Abs(float64(l1-l2)) > 3 {
			t.Fatalf("%s %s: the lines should start at the same x, got %d and %d", label, mode, l1, l2)
		}

		var end1, start2, end2 float64

		switch mode {
		case "bounding-box": // one gradient over the wide first line
			end1, start2, end2 = 1, 0, w2/w1
		case "slice": // the second line carries on where the first one stopped
			end1, start2, end2 = w1/(w1+w2), w1/(w1+w2), 1
		default: // clone: every line has its own whole gradient
			end1, start2, end2 = 1, 0, 1
		}

		breakWithin(t, label+" "+mode+" line 1 start", t1[0], 0)
		breakWithin(t, label+" "+mode+" line 1 end", t1[1], end1)
		breakWithin(t, label+" "+mode+" line 2 start", t2[0], start2)
		breakWithin(t, label+" "+mode+" line 2 end", t2[1], end2)
	}
}

func TestSvgPaintBreakFillRow(t *testing.T) {
	pics := svgPaintPanels(t, "fill-break")
	if len(pics) != 10 {
		t.Fatalf("break row has %d pictures, want 10", len(pics))
	}

	breakCheckModes(t, pics, breakFillBase, "fill-break")
}

func TestSvgPaintBreakStrokeRow(t *testing.T) {
	pics := svgPaintPanels(t, "fill-break")
	if len(pics) != 10 {
		t.Fatalf("break row has %d pictures, want 10", len(pics))
	}

	breakCheckModes(t, pics, breakStrokeBase, "stroke-break")
}

// TestSvgPaintBreakModesDiffer: the three modes of each property are three
// different pictures, and each differs from its flat control.
func TestSvgPaintBreakModesDiffer(t *testing.T) {
	pics := svgPaintPanels(t, "fill-break")

	for _, base := range []int{breakFillBase, breakStrokeBase} {
		for i := 0; i < 4; i++ {
			for j := i + 1; j < 4; j++ {
				if breakSame(pics[base+i], pics[base+j]) {
					t.Errorf("pictures %d and %d are identical", base+i, base+j)
				}
			}
		}
	}
}

// TestSvgPaintBreakShapeUnchanged: a rect is one fragment, so the break
// properties leave its picture as it was.
func TestSvgPaintBreakShapeUnchanged(t *testing.T) {
	pics := svgPaintPanels(t, "fill-break")

	if !breakSame(pics[breakRectBase], pics[breakRectBase+1]) {
		t.Error("fill-break and stroke-break changed a rect")
	}

	// The control rect has a real gradient, so this is not an empty comparison.
	if _, ok := breakGradient(nrgbaPixel(pics[breakRectBase],
		pics[breakRectBase].Bounds().Dx()/2, pics[breakRectBase].Bounds().Dy()/2)); !ok {
		t.Error("the rect control is not painted with the gradient")
	}
}

// TestSvgPaintBreakBadges: both properties of the row are painted now.
func TestSvgPaintBreakBadges(t *testing.T) {
	app := newTestApp(t)

	for _, name := range []string{"fill-break", "stroke-break"} {
		if got := app.rowStatus(name); got != StatusImplemented {
			t.Errorf("rowStatus(%q) = %q, want %q", name, got, StatusImplemented)
		}
	}
}

func breakSame(a, b image.Image) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}

	for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y++ {
		for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x++ {
			if a.At(x, y) != b.At(x, y) {
				return false
			}
		}
	}

	return true
}

// nrgbaPixel reads one pixel as non-premultiplied RGBA.
func nrgbaPixel(img image.Image, x, y int) color.NRGBA {
	c, _ := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)

	return c
}
