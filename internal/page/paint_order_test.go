package page

import (
	"bytes"
	"image/color"
	"image/png"
	"testing"
)

// An absolute box that comes first paints under a later relative sibling when
// neither sets z-index, and the pointer hits the box that is drawn on top.
func TestLaterRelativeBoxPaintsOverAbsolute(t *testing.T) {
	t.Parallel()

	p, err := New(Config{Width: 400, Height: 300, HTML: `<style>body{margin:0}</style>` +
		`<div id="back" style="position:absolute;left:0;top:0;width:400px;height:300px;background:#d76d77"></div>` +
		`<div style="position:relative;padding:40px"><div id="front" style="width:100px;height:100px;background:#0f0"></div></div>`})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(t.Context()); err != nil {
		t.Fatal(err)
	}

	img, err := png.Decode(bytes.NewReader(p.PNG()))
	if err != nil {
		t.Fatal(err)
	}
	for _, at := range []struct {
		x, y int
		id   string
		want color.RGBA
	}{
		{90, 90, "front", color.RGBA{G: 255, A: 255}},
		{300, 250, "back", color.RGBA{R: 0xd7, G: 0x6d, B: 0x77, A: 255}},
	} {
		if got := color.RGBAModel.Convert(img.At(at.x, at.y)); got != at.want {
			t.Errorf("pixel %d,%d = %v, want %v", at.x, at.y, got, at.want)
		}
		if box, _ := p.BoxAt(float64(at.x), float64(at.y)); box.ID != at.id {
			t.Errorf("the pointer at %d,%d hits %q, want %q", at.x, at.y, box.ID, at.id)
		}
		if err := p.Hover(t.Context(), float64(at.x), float64(at.y)); err != nil || p.HoverID() != at.id {
			t.Errorf("hovering %d,%d reaches %q, want %q (%v)", at.x, at.y, p.HoverID(), at.id, err)
		}
	}
}
