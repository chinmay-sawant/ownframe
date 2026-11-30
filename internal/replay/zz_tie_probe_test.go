package replay

import (
	"image/color"
	"os"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// tieGame draws one sharp quad whose edges sit exactly on pixel centres and
// reads back which pixels it covers.
type tieGame struct {
	done bool
	row  string
}

func (g *tieGame) Layout(int, int) (int, int) { return 64, 8 }

func (g *tieGame) Update() error {
	if g.done {
		return ebiten.Termination
	}

	return nil
}

func (g *tieGame) Draw(*ebiten.Image) {
	if g.done {
		return
	}
	g.done = true

	img := newParityImage(64, 4)
	defer img.Deallocate()

	var b rectBatch
	b.pushQuad(img, 18.5, 0.5, 3, 3, 0, 0, color.RGBA{R: 255, A: 255})
	b.flush()

	px := make([]byte, 64*4*4)
	img.ReadPixels(px)
	for x := 16; x < 24; x++ {
		if px[(1*64+x)*4+3] > 0 {
			g.row += "#"
		} else {
			g.row += "."
		}
	}
}

// TestGPUTieEdgesMatchLegacyFill pins the pixel a sharp edge on a pixel
// centre covers. The legacy non-anti-aliased fill excludes the pixel centred
// on the low edge and includes the one centred on the high edge; rasterizers
// do the opposite, and WebGL snaps vertices to a coarser grid than desktop
// OpenGL, so the batcher moves such edges by tieBias. Run it on desktop and
// in a WebGL build to cover both grids.
func TestGPUTieEdgesMatchLegacyFill(t *testing.T) {
	if os.Getenv("OWNFRAME_REPLAY_GPU_TEST") != "1" {
		t.Skip("requires an isolated graphics session")
	}

	g := &tieGame{}
	if err := ebiten.RunGame(g); err != nil {
		t.Fatal(err)
	}

	// Columns 16 to 23: the quad spans x 18.5 to 21.5, so pixels 19, 20 and
	// 21 are covered and pixel 18 (low edge) is not.
	if want := "...###.."; g.row != want {
		t.Fatalf("covered columns 16..23 = %s, want %s", g.row, want)
	}
}
