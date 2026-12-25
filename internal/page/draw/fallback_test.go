package draw

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/chinmay-sawant/blinkless/layout"
)

func TestPaintBitmap(t *testing.T) {
	t.Parallel()

	var paintTime time.Duration
	got, err := PaintBitmap(false, &paintTime, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Image != nil || got.Changed != 0 || got.Added != 0 || got.Regions != 0 || got.Full {
		t.Fatalf("nil display %#v", got)
	}
	if paintTime != 0 {
		t.Fatalf("paintTime %v", paintTime)
	}

	if _, err = PaintBitmap(true, nil, nil); err != nil {
		t.Fatal(err)
	}

	display := &layout.Display{
		Width:  2,
		Height: 2,
		Ops: []layout.DisplayOp{
			{Kind: layout.DisplayOpNoop},
			{Kind: layout.DisplayOpNoop},
		},
	}
	got, err = PaintBitmap(false, &paintTime, display)
	if err != nil {
		t.Fatal(err)
	}
	if got.Image == nil || got.Changed != 2 || got.Added != 2 || got.Regions != 1 || !got.Full {
		t.Fatalf("counts %#v", got)
	}
	if paintTime != 0 {
		t.Fatalf("paintTime %v", paintTime)
	}

	bad := &layout.Display{
		Width:  10,
		Height: 10,
		Ops:    []layout.DisplayOp{{Kind: layout.DisplayKind(100)}},
		Order:  []int{0},
	}
	got, err = PaintBitmap(true, &paintTime, bad)
	if err == nil {
		t.Fatal("picture error")
	}
	if got.Image != nil || got.Changed != 0 || got.Added != 0 || got.Regions != 0 || got.Full {
		t.Fatalf("error bitmap %#v", got)
	}
	if paintTime != 0 {
		t.Fatalf("paintTime %v", paintTime)
	}
}

func TestPaintBitmapOversizedUsesViewport(t *testing.T) {
	t.Parallel()

	const (
		pxPerPt = 96.0 / 72.0
		docW    = 1280
		docH    = 180000 // 230.4 MP > 64 MP cap
		scrollY = 100000
		viewH   = 800
	)
	display := &layout.Display{
		Width:          docW,
		Height:         docH,
		PointsPerPixel: 1 / pxPerPt,
		PixelPerPoint:  pxPerPt,
		Ops: []layout.DisplayOp{{
			Kind:  layout.DisplayOpFillRect,
			X:     40 / pxPerPt,
			Y:     float64(scrollY+40) / pxPerPt,
			W:     100 / pxPerPt,
			H:     100 / pxPerPt,
			R:     1,
			Alpha: 1,
		}},
		Order: []int{0},
	}

	if !ExceedsBitmapCap(display) {
		t.Fatal("1280x180000 display must report ExceedsBitmapCap")
	}

	var paintTime time.Duration
	view := image.Rect(0, scrollY, docW, scrollY+viewH)
	got, err := PaintBitmapViewport(false, &paintTime, display, view)
	if err != nil {
		t.Fatalf("PaintBitmapViewport failed on tall display: %v", err)
	}
	if got.Image == nil {
		t.Fatal("expected non-nil viewport image")
	}
	if b := got.Image.Bounds(); b != image.Rect(0, 0, docW, viewH) {
		t.Fatalf("viewport bounds = %v, want %v", b, image.Rect(0, 0, docW, viewH))
	}
	px, _ := color.NRGBAModel.Convert(got.Image.At(80, 80)).(color.NRGBA)
	if px != (color.NRGBA{R: 255, A: 255}) {
		t.Fatalf("scrolled pixel = %+v, want red", px)
	}

	// PaintBitmap with no explicit viewport must also succeed with a clamped tile.
	fallback, err := PaintBitmap(false, nil, display)
	if err != nil {
		t.Fatalf("PaintBitmap failed on tall display: %v", err)
	}
	if fallback.Image == nil || fallback.Image.Bounds().Empty() {
		t.Fatalf("expected non-empty fallback image, got %v", fallback.Image)
	}
}
