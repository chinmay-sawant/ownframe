package ownframe_test

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe"
)

// The headline is painted with a gradient (fill-image), so the engine hands
// its text run an already rendered image. TextColorTo mixes that image toward
// the tint through the op's fill tint.
const springGradientHTML = `<html><body style="margin:0;background:#fff">
<h1 id="title" style="position:absolute;left:10px;top:10px;margin:0;font-size:34px;font-weight:700;color:#102030;fill-image:linear-gradient(90deg,#ef4444,#2563eb)">Gradient headline</h1>
<p id="flat" style="position:absolute;left:10px;top:80px;margin:0;font-size:20px;color:#336699">Flat line</p>
</body></html>`

func newGradientPage(t *testing.T) *ownframe.Page {
	t.Helper()

	p, err := ownframe.New(ownframe.Config{HTML: springGradientHTML, Width: 360, Height: 130})
	if err != nil {
		t.Fatal(err)
	}

	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}

	return p
}

// gradientRuns are the text ops of id that carry a gradient image.
func gradientRuns(t *testing.T, p *ownframe.Page, id string) []*ownframe.DisplayOp {
	t.Helper()

	var out []*ownframe.DisplayOp

	for _, op := range elementOps(t, p, id) {
		if _, ok := op.TextFillImage(); ok && op.Kind == layout.DisplayOpText {
			out = append(out, op)
		}
	}

	if len(out) == 0 {
		t.Fatalf("element %q paints no gradient text run", id)
	}

	return out
}

func tintOf(op *ownframe.DisplayOp) [4]float64 {
	r, g, b, mix := op.TextFillTint()

	return [4]float64{r, g, b, mix}
}

func decodePNG(t *testing.T, data []byte) image.Image {
	t.Helper()

	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}

	return img
}

// greenInk counts the pixels that read green and the ones that still read as
// the gradient's red or blue.
func inkCounts(img image.Image) (green, gradient int) {
	b := img.Bounds()

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c, _ := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)

			switch {
			case c.G > 240 && c.R < 40 && c.B < 40:
				green++
			case c.R > 200 && c.G < 110 && c.B < 110, c.B > 200 && c.R < 70 && c.G < 130:
				gradient++
			}
		}
	}

	return green, gradient
}

func TestSpringsTextColorMixesGradientText(t *testing.T) {
	p := newGradientPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	runs := gradientRuns(t, p, "title")
	gen := p.Probe().Generation()
	before := p.Probe().PNG()

	if g, _ := inkCounts(decodePNG(t, before)); g != 0 {
		t.Fatalf("the headline starts with %d green pixels", g)
	}

	if !s.TextColorTo("title", color.RGBA{G: 255, A: 255}) {
		t.Fatal("TextColorTo refused gradient text")
	}

	now := runSprings(t, s, time.Unix(100, 0))

	for _, op := range runs {
		if got := tintOf(op); got != [4]float64{0, 1, 0, 1} {
			t.Fatalf("settled tint = %v, want full green", got)
		}
	}

	green, gradient := inkCounts(decodePNG(t, p.Probe().PNG()))
	if green < 200 || gradient != 0 {
		t.Fatalf("mixed headline has %d green and %d gradient pixels, want green only", green, gradient)
	}

	if p.Probe().Generation() != gen || s.Stats().Relayouts != 0 {
		t.Fatal("a gradient text mix caused a redraw or relayout")
	}

	s.RestoreColors("title")
	runSprings(t, s, now)

	for _, op := range runs {
		if got := tintOf(op); got[3] != 0 {
			t.Fatalf("restored tint = %v, want the declared gradient", got)
		}
	}

	if !bytes.Equal(p.Probe().PNG(), before) {
		t.Fatal("restoring the text color did not restore the gradient picture")
	}

	if s.Tracked() != 0 {
		t.Fatalf("restored colors still hold %d elements", s.Tracked())
	}
}

func TestSpringsTextColorGradientSurvivesRedraw(t *testing.T) {
	p := newGradientPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	before := p.Probe().PNG()
	s.TextColorTo("title", color.RGBA{G: 255, A: 255})
	now := runSprings(t, s, time.Unix(100, 0))

	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}

	now = now.Add(springFrame)
	s.Step(now)

	for _, op := range gradientRuns(t, p, "title") {
		if got := tintOf(op); got != [4]float64{0, 1, 0, 1} {
			t.Fatalf("tint after a redraw = %v, want the mix back", got)
		}
	}

	s.RestoreColors("title")
	runSprings(t, s, now)

	if !bytes.Equal(p.Probe().PNG(), before) {
		t.Fatal("going home after a redraw did not restore the gradient picture")
	}
}

func TestSpringsTextColorGradientMidMixIsBetween(t *testing.T) {
	p := newGradientPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	s.TextColorTo("title", color.RGBA{G: 255, A: 255})

	now := time.Unix(100, 0)
	for range 6 {
		now = now.Add(springFrame)
		s.Step(now)
	}

	mix := tintOf(gradientRuns(t, p, "title")[0])[3]
	if mix <= 0 || mix >= 1 {
		t.Fatalf("mix after a few frames = %v, want strictly between 0 and 1", mix)
	}
}

func TestSpringsTextColorFlatTextStillMixes(t *testing.T) {
	p := newGradientPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	s.TextColorTo("flat", color.RGBA{G: 255, A: 255})
	runSprings(t, s, time.Unix(100, 0))

	if got := rgbOf(opOfKind(t, p, "flat", isInk)); !near3(got, [3]float64{0, 1, 0}) {
		t.Fatalf("flat text settled at %v, want the tint", got)
	}

	for _, op := range elementOps(t, p, "flat") {
		if got := tintOf(op); got[3] != 0 {
			t.Fatalf("a flat run got a fill tint %v", got)
		}
	}
}
