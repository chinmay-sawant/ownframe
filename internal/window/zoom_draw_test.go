package window

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/chinmay-sawant/ownframe/internal/page"
	"github.com/hajimehoshi/ebiten/v2"
)

const zoomPixelW, zoomPixelH = 400, 300

// zoomPixelGame draws a zoomed page through the shell and checks its pixels.
type zoomPixelGame struct {
	shell *shell
	done  bool
	err   error
}

func (g *zoomPixelGame) Layout(int, int) (int, int) { return zoomPixelW, zoomPixelH }

func (g *zoomPixelGame) Update() error {
	if g.done || g.err != nil {
		return ebiten.Termination
	}

	return nil
}

func (g *zoomPixelGame) Draw(dst *ebiten.Image) {
	if g.done || g.err != nil {
		return
	}
	defer func() { g.done = true }()

	g.shell.Layout(zoomPixelW, zoomPixelH)
	if err := g.shell.syncImage(); err != nil {
		g.err = err

		return
	}

	g.shell.Draw(dst)

	pixels := make([]byte, zoomPixelW*zoomPixelH*4)
	dst.ReadPixels(pixels)
	at := func(x, y int) [3]byte {
		i := (y*zoomPixelW + x) * 4

		return [3]byte{pixels[i], pixels[i+1], pixels[i+2]}
	}

	red, white := [3]byte{255, 0, 0}, [3]byte{255, 255, 255}
	// The red box is at (20,30) 50x40 in layout pixels: (40,60) 100x80 at 200%.
	checks := []struct {
		name string
		x, y int
		want [3]byte
	}{
		{"inside", 90, 100, red},
		{"left edge is sharp", 40, 100, red},
		{"outside the left edge is sharp", 39, 100, white},
		{"right edge is sharp", 139, 100, red},
		{"outside the right edge is sharp", 140, 100, white},
		{"top edge is sharp", 90, 60, red},
		{"outside the top edge is sharp", 90, 59, white},
		{"bottom edge is sharp", 90, 139, red},
		{"outside the bottom edge is sharp", 90, 140, white},
		{"the page fills the window", 399, 299, white},
	}
	for _, c := range checks {
		if got := at(c.x, c.y); got != c.want {
			g.err = fmt.Errorf("%s: pixel (%d,%d) = %v, want %v", c.name, c.x, c.y, got, c.want)

			return
		}
	}
}

// TestWindowZoomedFramePixels draws a page at 200% through the shell and
// checks the content paints at the zoomed size with hard edges: a stretched
// 1x raster would blend the box edge across two pixels.
func TestWindowZoomedFramePixels(t *testing.T) {
	if os.Getenv("OWNFRAME_FRAME_GPU_TEST") != "1" {
		t.Skip("run make graphics-check for an isolated graphics session")
	}

	ctx := context.Background()
	p, err := page.New(page.Config{
		Width: zoomPixelW / 2, Height: zoomPixelH / 2,
		HTML: `<body style="margin:0;background:white"><div style="position:absolute;left:20px;top:30px;width:50px;height:40px;background:#f00"></div></body>`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}

	s := newShell(ctx, p)
	s.pageZoom = 2
	defer s.cancel()

	g := &zoomPixelGame{shell: s}
	ebiten.SetWindowSize(zoomPixelW, zoomPixelH)
	ebiten.SetScreenClearedEveryFrame(false)
	if err = ebiten.RunGame(g); err != nil {
		t.Fatal(err)
	}
	if g.err != nil {
		t.Fatal(g.err)
	}
	if !g.done {
		t.Fatal("the frame never drew")
	}
}

func TestZoomLayerDeallocatedOnResetAndDispose(t *testing.T) {
	s := &shell{}
	dst := ebiten.NewImage(100, 100)
	defer dst.Deallocate()

	s.pageZoom = 2
	end := s.beginZoomedFrame(&dst)
	end()
	if s.zoomLayer == nil {
		t.Fatal("zoomLayer not allocated at 200%")
	}

	s.pageZoom = 1
	end = s.beginZoomedFrame(&dst)
	end()
	if s.zoomLayer != nil || s.zoomDst != nil {
		t.Fatalf("zoomLayer=%v zoomDst=%v after returning to 100%%, want both nil", s.zoomLayer, s.zoomDst)
	}

	s.pageZoom = 2
	end = s.beginZoomedFrame(&dst)
	end()
	if s.zoomLayer == nil {
		t.Fatal("zoomLayer not re-allocated at 200%")
	}

	s.disposeSurfaces()
	if s.zoomLayer != nil || s.zoomDst != nil {
		t.Fatalf("zoomLayer=%v zoomDst=%v after disposeSurfaces, want both nil", s.zoomLayer, s.zoomDst)
	}
}
