package page

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func cursorPNG(t *testing.T, side int) []byte {
	t.Helper()

	img := image.NewNRGBA(image.Rect(0, 0, side, side))
	img.Set(0, 0, color.NRGBA{R: 255, A: 255})

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}

	return buf.Bytes()
}

func TestCursorPictureLoadedMissingAndOversize(t *testing.T) {
	t.Parallel()

	p := &Page{}
	p.SetImage("dot.png", cursorPNG(t, 24))
	p.SetImage("huge.png", cursorPNG(t, maxCursorSide+1))
	p.SetImage("bad.png", []byte("not an image"))

	first := p.cursorPicture("dot.png")
	if first == nil {
		t.Fatal("loaded src must decode")
	}
	if p.cursorPicture("dot.png") != first {
		t.Fatal("decoded picture must be cached under one revision")
	}

	for _, src := range []string{"nothere.png", "huge.png", "bad.png"} {
		if p.cursorPicture(src) != nil {
			t.Fatalf("%s must not resolve", src)
		}
	}

	// A later SetImage for the same name invalidates the cache.
	p.SetImage("nothere.png", cursorPNG(t, 8))
	if p.cursorPicture("nothere.png") == nil {
		t.Fatal("a registered src must resolve after SetImage")
	}
}

func TestCursorImageNoHover(t *testing.T) {
	t.Parallel()

	if _, ok := (&Page{}).CursorImage(); ok {
		t.Fatal("no hovered box means no cursor image")
	}
	if _, ok := (*Page)(nil).CursorImage(); ok {
		t.Fatal("nil page means no cursor image")
	}
}
