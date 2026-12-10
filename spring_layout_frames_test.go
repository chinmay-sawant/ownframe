package ownframe_test

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe/internal/bitmap"
)

// inkCount counts the pixels of the page's current picture that are not white.
func inkCount(t *testing.T, png_ []byte) int {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(png_))
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y += 2 {
		for x := b.Min.X; x < b.Max.X; x += 2 {
			r, g, bl, _ := img.At(x, y).RGBA()
			if r>>8 < 250 || g>>8 < 250 || bl>>8 < 250 {
				n++
			}
		}
	}

	return n
}

func TestSpringLayoutPictureIsNeverBlankMidFlight(t *testing.T) {
	p := newHeightPage(t)
	s := fastSprings(p)
	s.HeightTo("panel", 70)
	for i := 0; s.Active() || i < 4; i++ {
		if i > 600 {
			t.Fatal("springs never settled")
		}
		time.Sleep(5 * time.Millisecond)
		if err := p.Testing().Tick(context.Background()); err != nil {
			t.Fatal(err)
		}
		d := p.Probe().Display()
		if n := inkCount(t, p.Probe().PNG()); n == 0 {
			t.Fatalf("tick %d: the picture is blank (relayouts so far %d, ops %d, order %d)", i, s.Stats().Relayouts, len(d.Ops), len(d.Order))
		}
	}
}

// The debug frame endpoint paints the display list with bitmap.Viewport on
// another thread. It must show the same picture while a layout spring runs.
func TestSpringLayoutViewportIsNeverBlankMidFlight(t *testing.T) {
	p := newHeightPage(t)
	s := fastSprings(p)
	s.HeightTo("panel", 70)
	for i := 0; s.Active() || i < 4; i++ {
		if i > 600 {
			t.Fatal("springs never settled")
		}
		time.Sleep(5 * time.Millisecond)
		if err := p.Testing().Tick(context.Background()); err != nil {
			t.Fatal(err)
		}
		d := p.Probe().Display()
		img, err := bitmap.Viewport(d, image.Rect(0, 0, 700, 700), 1)
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatal(err)
		}
		if n := inkCount(t, buf.Bytes()); n == 0 {
			t.Fatalf("tick %d: bitmap.Viewport is blank (relayouts so far %d, ops %d, order %d)", i, s.Stats().Relayouts, len(d.Ops), len(d.Order))
		}
	}
}
