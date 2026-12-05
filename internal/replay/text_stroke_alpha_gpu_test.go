package replay

import (
	"context"
	"image"
	"os"
	"testing"

	"github.com/chinmay-sawant/ownframe/internal/render"
	"github.com/hajimehoshi/ebiten/v2"
)

// strokeReddest paints white text with a red outline of the given alpha on a
// white page and returns how far the reddest pixel gets from white in green.
func strokeReddest(t *testing.T, alpha string) int {
	t.Helper()

	page := `<body style="margin:8px;background:#fff"><p style="margin:0;font-size:40px;color:#fff;` +
		`-webkit-text-stroke-width:3px;stroke-color:rgb(220 38 38 / ` + alpha + `)">outline</p></body>`

	d, err := render.DisplayList(context.Background(), page, 300, 100)
	if err != nil {
		t.Fatal(err)
	}

	r := &Renderer{}
	defer r.Close()

	img := newParityImage(300, 100)
	img.Fill(image.White)
	r.DrawZoomed(img, d, 1, 0, 0, 0, 0, 0)

	pixels := make([]byte, 300*100*4)
	img.ReadPixels(pixels)
	img.Deallocate()

	best := 0

	for i := 0; i+3 < len(pixels); i += 4 {
		if pixels[i] > 200 && 255-int(pixels[i+1]) > best {
			best = 255 - int(pixels[i+1])
		}
	}

	return best
}

// TestGPUTextStrokeAlpha: a translucent stroke-color draws the outline once at
// its alpha. The outline is many shifted copies of the run, so without a layer
// a 25% outline would stack to nearly opaque.
func TestGPUTextStrokeAlpha(t *testing.T) {
	if os.Getenv("OWNFRAME_REPLAY_GPU_TEST") != "1" {
		t.Skip("requires an isolated graphics session")
	}

	check := func() {
		strong, weak := strokeReddest(t, "100%"), strokeReddest(t, "25%")
		if strong < 150 {
			t.Fatalf("the opaque outline reaches only %d of red", strong)
		}

		if weak > strong/2 {
			t.Errorf("a 25%% outline is as red as an opaque one (%d against %d)", weak, strong)
		}

		if weak == 0 {
			t.Error("the 25% outline is missing")
		}
	}

	if err := ebiten.RunGame(&zoomGame{check: check}); err != nil {
		t.Fatal(err)
	}
}
