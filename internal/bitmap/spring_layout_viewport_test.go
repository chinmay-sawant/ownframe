package bitmap_test

import (
	"context"
	"image"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe/internal/bitmap"
)

const springViewportHTML = `<html><body style="margin:0"><div style="display:flex;flex-direction:column;width:200px;height:300px">
<div id="panel" style="width:100px;height:60px;background:#2563eb"></div>
<div style="width:100px;height:30px;background:#dc2626"></div></div></body></html>`

// The debug frame endpoint paints the display list with bitmap.Viewport on
// another thread. It must show the same picture while a layout spring runs, so
// no tick leaves it blank. The root package cannot hold this test: its tests may
// not import internal packages.
func TestViewportIsNeverBlankWhileALayoutSpringRuns(t *testing.T) {
	ctx := context.Background()
	p, err := ownframe.New(ownframe.Config{HTML: springViewportHTML, Width: 700, Height: 700})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	s := ownframe.NewSprings(p, ownframe.SpringFromDuration(120*time.Millisecond, 0))
	s.HeightTo("panel", 70)
	for i := 0; s.Active() || i < 4; i++ {
		if i > 600 {
			t.Fatal("springs never settled")
		}
		time.Sleep(5 * time.Millisecond)
		if err := p.Testing().Tick(ctx); err != nil {
			t.Fatal(err)
		}
		d := p.Probe().Display()
		img, err := bitmap.Viewport(d, image.Rect(0, 0, 700, 700), 1)
		if err != nil {
			t.Fatal(err)
		}
		if !hasInk(img) {
			t.Fatalf("tick %d: bitmap.Viewport is blank (relayouts so far %d, ops %d, order %d)", i, s.Stats().Relayouts, len(d.Ops), len(d.Order))
		}
	}
}

// hasInk reports whether any sampled pixel is not white.
func hasInk(img image.Image) bool {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y += 2 {
		for x := b.Min.X; x < b.Max.X; x += 2 {
			r, g, bl, _ := img.At(x, y).RGBA()
			if r>>8 < 250 || g>>8 < 250 || bl>>8 < 250 {
				return true
			}
		}
	}

	return false
}
