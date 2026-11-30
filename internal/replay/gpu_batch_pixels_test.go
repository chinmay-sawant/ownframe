package replay

import (
	"errors"
	"fmt"
	"image"
	"os"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/hajimehoshi/ebiten/v2"
)

// batchParityCase is one box painted by the legacy painters and the batch.
type batchParityCase struct {
	name   string
	op     layout.DisplayOp
	stroke bool
}

const (
	batchParitySize = 96
	// batchParitySlack is the per-channel difference allowed between the
	// analytic SDF edge and the legacy corner masks.
	batchParitySlack = 40
	// batchParityEdgePixels is how many edge pixels may reach the slack.
	batchParityEdgePixels = 400
)

func batchParityCases() []batchParityCase {
	box := func(kind layout.DisplayOp, w, h, radius, width, alpha float64) layout.DisplayOp {
		return layout.DisplayOp{
			Kind: kind.Kind, X: 12 / pxPerPt, Y: 10 / pxPerPt, W: w / pxPerPt, H: h / pxPerPt,
			Radius: radius / pxPerPt, Width: width / pxPerPt,
			R: 0.2, G: 0.5, B: 0.9, Alpha: alpha,
		}
	}
	fill := layout.DisplayOp{Kind: layout.DisplayOpFillRect}
	strokeKind := layout.DisplayOp{Kind: layout.DisplayOpStrokeRect}

	return []batchParityCase{
		{name: "opaque rect", op: box(fill, 60, 40, 0, 0, 1)},
		{name: "translucent rect", op: box(fill, 60, 40, 0, 0, 0.4)},
		{name: "rounded rect", op: box(fill, 64, 44, 10, 0, 1)},
		{name: "pill", op: box(fill, 64, 24, 12, 0, 1)},
		{name: "circle", op: box(fill, 40, 40, 20, 0, 1)},
		{name: "translucent rounded", op: box(fill, 64, 44, 8, 0, 0.5)},
		{name: "border 1px", op: box(strokeKind, 60, 40, 8, 1, 1), stroke: true},
		{name: "border 2px", op: box(strokeKind, 60, 40, 8, 2, 1), stroke: true},
		{name: "border 4px", op: box(strokeKind, 60, 40, 12, 4, 1), stroke: true},
		{name: "sharp border 2px", op: box(strokeKind, 60, 40, 0, 2, 1), stroke: true},
	}
}

// checkRectBatchParity draws every case both ways and compares the pixels.
func checkRectBatchParity() error {
	var renderer Renderer
	defer renderer.Close()

	for _, tc := range batchParityCases() {
		legacy := newParityImage(batchParitySize, batchParitySize)
		batched := newParityImage(batchParitySize, batchParitySize)

		op := tc.op
		if tc.stroke {
			renderer.strokeDirect(legacy, &op, 0, 0)
		} else {
			renderer.fillRect(legacy, &op, 0, 0)
		}

		x := float32(op.X * pxPerPt)
		y := float32(op.Y * pxPerPt)
		w := float32(op.W * pxPerPt)
		h := float32(op.H * pxPerPt)
		radius := float32(op.Radius * pxPerPt)
		width := float32(0)
		if tc.stroke {
			width = float32(op.Width * pxPerPt)
		}
		if !renderer.batch.pushQuad(batched, x, y, w, h, radius, width, rgba(&op)) {
			return fmt.Errorf("%s: shader unavailable", tc.name)
		}
		renderer.batch.flush()

		err := compareBatchPixels(tc.name, legacy, batched)
		legacy.Deallocate()
		batched.Deallocate()
		if err != nil {
			return err
		}
	}

	return nil
}

// compareBatchPixels allows small edge differences but no wrong interiors.
func compareBatchPixels(name string, legacy, batched *ebiten.Image) error {
	return compareImages(name, legacy, batched, batchParitySlack, batchParityEdgePixels)
}

// compareImages compares two same-size images. A pixel may differ by up to
// 2*slack in one channel, and up to maxEdge pixels may differ at all.
func compareImages(name string, legacy, batched *ebiten.Image, slack, maxEdge int) error {
	width := legacy.Bounds().Dx()
	a := make([]byte, width*legacy.Bounds().Dy()*pathChannels)
	b := make([]byte, len(a))
	legacy.ReadPixels(a)
	batched.ReadPixels(b)

	edge := 0
	for i := 0; i < len(a); i += pathChannels {
		worst := 0
		for c := range pathChannels {
			if d := absInt(int(a[i+c]) - int(b[i+c])); d > worst {
				worst = d
			}
		}
		switch {
		case worst > 2*slack:
			pix := image.Pt(i/pathChannels%width, i/pathChannels/width)
			return fmt.Errorf("%s: pixel %v differs by %d (legacy %v, batch %v)", name, pix, worst, a[i:i+4], b[i:i+4])
		case worst > 2:
			edge++
		}
	}
	if edge > maxEdge {
		return fmt.Errorf("%s: %d edge pixels differ", name, edge)
	}

	return nil
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}

	return v
}

// batchGame checks parity on the first drawn frame, then ends the loop.
type batchGame struct {
	err  error
	done bool
}

func (g *batchGame) Layout(int, int) (int, int) { return batchParitySize, batchParitySize }

func (g *batchGame) Update() error {
	if g.done {
		return ebiten.Termination
	}

	return nil
}

func (g *batchGame) Draw(*ebiten.Image) {
	if !g.done {
		g.err = errors.Join(checkRectBatchParity(), checkBatchedDisplays())
		g.done = true
	}
}

func TestGPURectBatchParity(t *testing.T) {
	if os.Getenv("OWNFRAME_REPLAY_GPU_TEST") != "1" {
		t.Skip("requires an isolated graphics session")
	}
	g := &batchGame{}
	ebiten.SetWindowSize(batchParitySize, batchParitySize)
	if err := ebiten.RunGame(g); err != nil {
		t.Fatal(err)
	}
	if g.err != nil {
		t.Fatal(g.err)
	}
}
