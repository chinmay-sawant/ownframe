package bitmap_test

import (
	"context"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/bitmap"
	"github.com/chinmay-sawant/ownframe/internal/render"
)

func TestBitmapScrollKeepsFixedLayerAndPaintOrder(t *testing.T) {
	source := `<body style="margin:0"><div style="height:300px;background:red;border-radius:8px / 4px"></div>` +
		`<div style="position:fixed;top:0;left:0;width:20px;height:20px;background:blue"></div></body>`
	d, err := render.DisplayList(context.Background(), source, 100, 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, scroll := range []int{0, 100, 200} {
		img, err := bitmap.Viewport(d, image.Rect(0, scroll, 100, scroll+100), 1)
		if err != nil {
			t.Fatal(err)
		}
		got, ok := color.NRGBAModel.Convert(img.At(10, 10)).(color.NRGBA)
		if !ok {
			t.Fatal("pixel model changed")
		}
		if got.B != 255 || got.R != 0 {
			t.Fatalf("scroll %d fixed pixel %+v", scroll, got)
		}
	}
	if d.Width != 100 || d.Ops[0].XformSet {
		t.Fatal("viewport changed retained display")
	}
}

func TestViewportGuardsNilAndBadZoom(t *testing.T) {
	t.Parallel()
	if img, err := bitmap.Viewport(nil, image.Rect(0, 0, 10, 10), 1); img != nil || err != nil {
		t.Fatalf("Viewport(nil) = (%v, %v), want (nil, nil)", img, err)
	}
	d := &layout.Display{Width: 10, Height: 10}
	for _, bad := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if img, err := bitmap.Viewport(d, image.Rect(0, 0, 10, 10), bad); img != nil || err != nil {
			t.Fatalf("Viewport(zoom=%v) = (%v, %v), want (nil, nil)", bad, img, err)
		}
	}
}

func TestViewportZoomedScrolledOverflowClip(t *testing.T) {
	t.Parallel()
	// At 96 DPI, 1px = 0.75pt (pxPerPt = 96/72).
	// Place a red box from y=50..90px (37.5..67.5pt) with overflow clip y=60..80px (45..60pt).
	// At zoom=2.0 and rect.Min.Y=100 (scroll down 100 zoomed px):
	// Box paints at y = 50*2 - 100 .. 90*2 - 100 = 0..80 px.
	// Clip must be at y = 60*2 - 100 .. 80*2 - 100 = 20..60 px.
	const pxPerPt = 96.0 / 72.0
	op := layout.DisplayOp{
		Kind:  layout.DisplayOpFillRect,
		X:     0,
		Y:     50 / pxPerPt,
		W:     50 / pxPerPt,
		H:     40 / pxPerPt,
		R:     1,
		Alpha: 1,
	}
	op.SetOverflowClip(0, 60/pxPerPt, 50/pxPerPt, 20/pxPerPt)
	d := &layout.Display{
		Width:          50,
		Height:         100,
		PointsPerPixel: 1 / pxPerPt,
		PixelPerPoint:  pxPerPt,
		Ops:            []layout.DisplayOp{op},
		Order:          []int{0},
	}
	img, err := bitmap.Viewport(d, image.Rect(0, 100, 100, 200), 2.0)
	if err != nil {
		t.Fatal(err)
	}
	above, _ := color.NRGBAModel.Convert(img.At(10, 10)).(color.NRGBA)
	inside, _ := color.NRGBAModel.Convert(img.At(10, 40)).(color.NRGBA)
	below, _ := color.NRGBAModel.Convert(img.At(10, 70)).(color.NRGBA)
	if above.R != 255 || above.G != 255 || above.B != 255 {
		t.Fatalf("above clip (y=10) = %+v, want white", above)
	}
	if inside.R != 255 || inside.G != 0 || inside.B != 0 {
		t.Fatalf("inside clip (y=40) = %+v, want red", inside)
	}
	if below.R != 255 || below.G != 255 || below.B != 255 {
		t.Fatalf("below clip (y=70) = %+v, want white", below)
	}
}
