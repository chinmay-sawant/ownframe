package replay

import (
	"context"
	"fmt"
	"image"
	"math"
	"os"
	"strconv"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/bitmap"
	"github.com/chinmay-sawant/ownframe/internal/masking"
	"github.com/chinmay-sawant/ownframe/internal/render"
	"github.com/hajimehoshi/ebiten/v2"
)

// Gradient text under a 3D transform. The engine re-projects a run drawn
// through rotateX, rotateY, translateZ or perspective(): it moves the run's
// baseline origin to the projected point and leaves the linear part of the
// projection on the op (Op.Transform with XformSet false, read by
// masking.TextMatrix). Both painters draw the glyphs and the gradient through
// that matrix about the projected origin, so the gradient runs along the
// foreshortened glyph axis. The window painter always did; the software
// painter drew projected text upright at the projected origin until
// paintTextOp took the same matrix.
//
// The page paints each cell with both painters and the test reads the pictures
// back: the gradient must show, run most of its range along the projected
// axis, the ink must be as long along that axis as the matrix says (a
// foreshortened run is short, a translateZ run is long), and the two painters
// must agree block by block.

const (
	persp3DPageW = 560
	persp3DPageH = 440
	persp3DGrad  = "linear-gradient(90deg,#ef4444,#2563eb)"
)

type persp3DCell struct {
	name   string
	parent string // style of the container that may carry perspective
	style  string // style of the run's element
	stroke bool   // the run also has a stroke-image
}

var persp3DCells = []persp3DCell{
	{name: "rotateY(50deg)", parent: "perspective:300px", style: "transform:rotateY(50deg)"},
	{name: "rotateY(-50deg)", parent: "perspective:300px", style: "transform:rotateY(-50deg)"},
	{name: "rotateX(55deg)", parent: "perspective:300px", style: "transform:rotateX(55deg)"},
	{name: "rotateY(35deg) rotateX(25deg)", parent: "perspective:300px", style: "transform:rotateY(35deg) rotateX(25deg)"},
	{name: "translateZ(60px)", parent: "perspective:300px", style: "transform:translateZ(60px)"},
	{name: "perspective(250px) rotateY(45deg)", parent: "", style: "transform:perspective(250px) rotateY(45deg)"},
	{name: "rotateZ(-15deg) rotateY(40deg)", parent: "perspective:300px", style: "transform:rotateZ(-15deg) rotateY(40deg)"},
	{
		name: "rotateY(50deg) stroke-image", parent: "perspective:300px", stroke: true,
		style: "transform:rotateY(50deg);-webkit-text-stroke:2px #111;stroke-image:linear-gradient(90deg,#10b981,#f59e0b)",
	},
}

// persp3DBox is the CSS-pixel rectangle cell i may paint inside: a 280 by 110
// slot of the 2 by 4 grid.
func persp3DBox(i int) image.Rectangle {
	col, row := i%2, i/2

	return image.Rect(col*280, row*110, col*280+280, row*110+110)
}

func persp3DPage() string {
	page := `<body style="margin:0;background:#fff">`

	for i, c := range persp3DCells {
		box := persp3DBox(i)
		page += fmt.Sprintf(`<div style="position:absolute;left:%dpx;top:%dpx;width:230px;height:90px;%s">`+
			`<div style="white-space:nowrap;font-size:34px;font-weight:700;fill-image:%s;%s">Gradient</div></div>`,
			box.Min.X+35, box.Min.Y+10, c.parent, persp3DGrad, c.style)
	}

	return page + `</body>`
}

// persp3DRuns returns the display list's runs of "Gradient", one per cell in
// page order, with the matrix each paints through.
func persp3DRuns(t *testing.T, d *layout.Display) []layout.Matrix2D {
	t.Helper()

	var maps []layout.Matrix2D

	for i := range d.Ops {
		op := &d.Ops[i]
		if op.Kind != layout.DisplayOpText || op.Text != "Gradient" {
			continue
		}

		if _, ok := op.TextFillImage(); !ok {
			t.Fatalf("run %d lost its fill-image gradient on the display list", len(maps))
		}

		m, ok := masking.TextMatrix(op)
		if !ok {
			m = layout.IdentityMatrix()
		}

		maps = append(maps, m)
	}

	if len(maps) != len(persp3DCells) {
		t.Fatalf("display list has %d gradient runs, want %d", len(maps), len(persp3DCells))
	}

	return maps
}

// persp3DRunWidth is the unprojected run width in CSS pixels, from the first
// run's own advance.
func persp3DRunWidth(d *layout.Display) float64 {
	for i := range d.Ops {
		if d.Ops[i].Kind == layout.DisplayOpText && d.Ops[i].Text == "Gradient" {
			return d.Ops[i].W * basePxPerPt
		}
	}

	return 0
}

// TestGPUTextFillPerspective is added to scripts/check-graphics.sh.
func TestGPUTextFillPerspective(t *testing.T) {
	if os.Getenv("OWNFRAME_REPLAY_GPU_TEST") != "1" {
		t.Skip("requires an isolated graphics session")
	}

	check := func() {
		d, err := render.DisplayList(context.Background(), persp3DPage(), persp3DPageW, persp3DPageH)
		if err != nil {
			t.Fatal(err)
		}

		maps := persp3DRuns(t, d)
		runW := persp3DRunWidth(d)

		cpu, err := bitmap.Paint(d)
		if err != nil {
			t.Fatal(err)
		}

		persp3DCheck(t, "software", cpu, 1, maps, runW)

		if dir := os.Getenv("OWNFRAME_TEXTFILL_DUMP"); dir != "" {
			xformFillDump(dir, cpu, "cpu-text-fill-persp-1x.png")
		}

		for _, zoom := range []float64{1, 2} {
			w, h := int(persp3DPageW*zoom), int(persp3DPageH*zoom)
			img := newParityImage(w, h)
			img.Fill(image.White)
			DrawZoomed(img, d, zoom, 0, 0, 0, 0, 0)

			pixels := make([]byte, w*h*4)
			img.ReadPixels(pixels)
			img.Deallocate()

			gpu := &image.RGBA{Pix: pixels, Stride: w * 4, Rect: image.Rect(0, 0, w, h)}

			if dir := os.Getenv("OWNFRAME_TEXTFILL_DUMP"); dir != "" {
				xformFillDump(dir, gpu, "gpu-text-fill-persp-"+strconv.FormatFloat(zoom, 'f', -1, 64)+"x.png")
			}

			persp3DCheck(t, "window", gpu, zoom, maps, runW)

			if zoom == 1 {
				xformFillCompare(t, gpu, cpu, w, h)
			}
		}
	}

	if err := ebiten.RunGame(&zoomGame{check: check}); err != nil {
		t.Fatal(err)
	}
}

// persp3DCheck reads every cell of one picture.
func persp3DCheck(t *testing.T, painter string, img image.Image, zoom float64, maps []layout.Matrix2D, runW float64) {
	t.Helper()

	rgba := textFillRGBA(img)

	for i, cell := range persp3DCells {
		m := maps[i]
		box := persp3DBox(i)
		box = image.Rect(
			int(float64(box.Min.X)*zoom), int(float64(box.Min.Y)*zoom),
			int(float64(box.Max.X)*zoom), int(float64(box.Max.Y)*zoom),
		)

		scale := math.Hypot(m.A, m.B)
		axis := [2]float64{m.A / scale, m.B / scale}
		label := fmt.Sprintf("%s zoom %v %s", painter, zoom, cell.name)

		if cell.stroke {
			if xformFillCount(rgba, box, xformFillGreenish) < 20 {
				t.Errorf("%s: no stroke-image pixels", label)
			}
		}

		if xformFillCount(rgba, box, func(r, g, b byte) bool { _, ok := textFillGradPos(r, g, b); return ok }) < 100 {
			t.Errorf("%s: fewer than 100 gradient pixels (run painted flat?)", label)

			continue
		}

		if got := xformFillCorrelation(rgba, box, axis); got < 0.8 {
			t.Errorf("%s: gradient position correlates %.2f with the projected text axis, want > 0.8", label, got)
		}

		lo, hi := textFillSpread(rgba, box)
		if lo > 0.3 || hi < 0.7 {
			t.Errorf("%s: gradient spans only %.2f to %.2f of its range", label, lo, hi)
		}

		// The ink is as long along the axis as the projection says. A run
		// drawn upright at the projected origin keeps its full length.
		extent := textFillExtent(rgba, box, axis)
		want := runW * zoom * scale

		if extent < want*0.85 || extent > want*1.12 {
			t.Errorf("%s: ink is %.0f px long along the text axis, want about %.0f (matrix scale %.2f)", label, extent, want, scale)
		}
	}
}

// textFillSpread returns the 5th and 95th percentile gradient position of
// the on-gradient pixels in box.
func textFillSpread(img *image.RGBA, box image.Rectangle) (float64, float64) {
	var hist [101]int

	total := 0

	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			i := img.PixOffset(x, y)

			pos, ok := textFillGradPos(img.Pix[i], img.Pix[i+1], img.Pix[i+2])
			if !ok {
				continue
			}

			hist[int(math.Max(0, math.Min(1, pos))*100)]++
			total++
		}
	}

	lo, hi, run := -1.0, -1.0, 0

	for bin, n := range hist {
		run += n

		if lo < 0 && float64(run) >= 0.05*float64(total) {
			lo = float64(bin) / 100
		}

		if hi < 0 && float64(run) >= 0.95*float64(total) {
			hi = float64(bin) / 100
		}
	}

	return lo, hi
}

// textFillExtent is the span of the ink pixels (anything off white) measured
// along axis.
func textFillExtent(img *image.RGBA, box image.Rectangle, axis [2]float64) float64 {
	lo, hi := math.Inf(1), math.Inf(-1)

	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			i := img.PixOffset(x, y)
			if int(img.Pix[i])+int(img.Pix[i+1])+int(img.Pix[i+2]) > 600 {
				continue
			}

			along := float64(x)*axis[0] + float64(y)*axis[1]
			lo, hi = math.Min(lo, along), math.Max(hi, along)
		}
	}

	if hi < lo {
		return 0
	}

	return hi - lo
}

// textFillRGBA converts a painter's picture to RGBA so one reader serves both.
func textFillRGBA(img image.Image) *image.RGBA {
	if rgba, ok := img.(*image.RGBA); ok {
		return rgba
	}

	b := img.Bounds()
	out := image.NewRGBA(b)

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			out.Set(x, y, img.At(x, y))
		}
	}

	return out
}
