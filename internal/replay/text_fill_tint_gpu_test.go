package replay

import (
	"context"
	"image"
	"math"
	"os"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/render"
	"github.com/hajimehoshi/ebiten/v2"
)

// A host tint on a gradient text run (Op.SetTextFillTint) recolors the
// gradient where the glyphs are, without re-rendering the gradient. The test
// paints the same paragraph untinted and tinted toward green through the
// replay painter, reads the pixels back, and compares them: a full mix leaves
// only green ink, no mix repeats the untinted picture, and half a mix lands
// half way between the gradient pixel and green.

const textFillTintHTML = `<body style="margin:0;background:#fff"><p style="position:absolute;left:8px;top:8px;` +
	`margin:0;width:214px;font-size:22px;font-weight:700;line-height:30px;` +
	`fill-image:linear-gradient(90deg,#ef4444,#2563eb)">` + textFillSample + `</p></body>`

// textFillTintPixels paints the paragraph with mix of green on every gradient
// text run and returns the pixels.
func textFillTintPixels(t *testing.T, mix float64) []byte {
	t.Helper()

	d, err := render.DisplayList(context.Background(), textFillTintHTML, textFillPageW, 130)
	if err != nil {
		t.Fatal(err)
	}

	runs := 0

	for i := range d.Ops {
		op := &d.Ops[i]
		if _, ok := op.TextFillImage(); op.Kind == layout.DisplayOpText && ok {
			op.SetTextFillTint(0, 1, 0, mix)

			runs++
		}
	}

	if runs == 0 {
		t.Fatal("no gradient text run in the display")
	}

	img := newParityImage(textFillPageW, 130)
	defer img.Deallocate()

	img.Fill(image.White)
	DrawZoomed(img, d, 1, 0, 0, 0, 0, 0)

	pixels := make([]byte, textFillPageW*130*4)
	img.ReadPixels(pixels)

	return pixels
}

func TestGPUTextFillTint(t *testing.T) {
	if os.Getenv("OWNFRAME_REPLAY_GPU_TEST") != "1" {
		t.Skip("requires an isolated graphics session")
	}

	check := func() {
		none := textFillTintPixels(t, 0)
		full := textFillTintPixels(t, 1)
		half := textFillTintPixels(t, 0.5)

		textFillTintCheck(t, none, full, half)
	}

	if err := ebiten.RunGame(&zoomGame{check: check}); err != nil {
		t.Fatal(err)
	}
}

func textFillTintCheck(t *testing.T, none, full, half []byte) {
	t.Helper()

	// A pixel of the gradient is at least 371 bright over its three channels,
	// so a sum up to 420 keeps only pixels the glyph covers almost fully.
	const (
		coreSum = 420
		tol     = 22
	)

	core, wrong := 0, 0

	for i := 0; i+3 < len(none); i += 4 {
		r, g, b := float64(none[i]), float64(none[i+1]), float64(none[i+2])
		if r+g+b > coreSum {
			continue
		}

		core++

		// Full mix: the glyph is green. Green reads 255 at any coverage over
		// the white page; red and blue are equal and only what coverage leaves
		// of the white, at most 45 for a pixel past the core threshold.
		if float64(full[i+1]) < 255-tol || float64(full[i]) > 45 || float64(full[i+2]) > 45 ||
			math.Abs(float64(full[i])-float64(full[i+2])) > 6 {
			wrong++
		}

		// The mix is linear in coverage, so half is the mean of none and full.
		if math.Abs(float64(half[i])-(r+float64(full[i]))/2) > tol ||
			math.Abs(float64(half[i+1])-(g+float64(full[i+1]))/2) > tol ||
			math.Abs(float64(half[i+2])-(b+float64(full[i+2]))/2) > tol {
			wrong++
		}
	}

	if core < 200 {
		t.Fatalf("only %d gradient ink pixels, the paragraph did not paint", core)
	}

	if wrong > core/50 {
		t.Errorf("%d of %d ink pixels are off after the tint", wrong, core)
	}
}
