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
	"github.com/chinmay-sawant/ownframe/internal/render"
	"github.com/hajimehoshi/ebiten/v2"
)

// Gradient text in vertical writing. blinkless lays a vertical-rl or
// vertical-lr block out as horizontal lines and turns each run a quarter
// about its baseline origin (Op.RotateDeg -90, glyphs reading down the page),
// so a run's gradient rectangle lives in the run's own unrotated text space
// and both painters turn it with the glyphs: a linear-gradient(90deg) runs
// along the text, down the column. text-orientation: upright draws one
// upright glyph per op with no rotation, so its gradient stays in page space.
//
// The engine does not wrap vertical text or stack columns: a run stays one
// line (noSplit) and a second line starts below the first, not in the next
// column, so fill-break differences between columns cannot be drawn. The
// break modes are checked on the one line a column has, where they must agree.
//
// The test also holds the glyph direction: the run must read down from the top
// of its box, inside it.

const (
	vertPageW = 800
	vertPageH = 270
	vertBoxW  = 60
	vertBoxH  = 230
	vertGrad  = "linear-gradient(90deg,#ef4444,#2563eb)"
)

type vertCell struct {
	name     string
	style    string
	text     string
	stroke   bool
	upright  bool // page-space gradient, glyph stack: skip the run length check
	sameAs   int  // index of a cell this one must draw identically, or -1
	wantRuns int  // text ops the cell draws
}

var vertCells = []vertCell{
	{name: "vertical-rl fill-image", style: "writing-mode:vertical-rl", text: "Gradient", sameAs: -1, wantRuns: 1},
	{name: "vertical-lr fill-image", style: "writing-mode:vertical-lr", text: "Gradient", sameAs: -1, wantRuns: 1},
	{
		name: "vertical-rl stroke-image", text: "Gradient", sameAs: -1, wantRuns: 1, stroke: true,
		style: "writing-mode:vertical-rl;-webkit-text-stroke:2px #111;stroke-image:linear-gradient(90deg,#10b981,#f59e0b)",
	},
	{
		name: "text-orientation:upright fill-image", text: "Grad", sameAs: -1, upright: true, wantRuns: 4,
		style: "writing-mode:vertical-rl;text-orientation:upright;fill-image:linear-gradient(180deg,#ef4444,#2563eb)",
	},
	{name: "vertical-rl fill-break:slice", style: "writing-mode:vertical-rl;fill-break:slice", text: "Gradient", sameAs: 0, wantRuns: 1},
	{name: "vertical-rl fill-break:clone", style: "writing-mode:vertical-rl;fill-break:clone", text: "Gradient", sameAs: 0, wantRuns: 1},
}

// vertBox is the CSS-pixel box of cell i.
func vertBox(i int) image.Rectangle {
	return image.Rect(20+130*i, 20, 20+130*i+vertBoxW, 20+vertBoxH)
}

func vertPage() string {
	page := `<body style="margin:0;background:#fff">`

	for i, c := range vertCells {
		box := vertBox(i)
		page += fmt.Sprintf(`<div style="position:absolute;left:%dpx;top:%dpx;width:%dpx;height:%dpx;`+
			`font-size:34px;font-weight:700;fill-image:%s;%s">%s</div>`,
			box.Min.X, box.Min.Y, vertBoxW, vertBoxH, vertGrad, c.style, c.text)
	}

	return page + `</body>`
}

// vertRuns checks the display list: every cell draws its runs with a fill
// gradient, and a rotated one carries the quarter turn.
func vertRuns(t *testing.T, d *layout.Display) float64 {
	t.Helper()

	got := 0
	runW := 0.0

	for i := range d.Ops {
		op := &d.Ops[i]
		if op.Kind != layout.DisplayOpText {
			continue
		}

		got++

		if _, ok := op.TextFillImage(); !ok {
			t.Fatalf("text op %d %q lost its fill-image gradient on the display list", i, op.Text)
		}

		if op.Text == "Gradient" && runW == 0 {
			runW = op.W * basePxPerPt

			if op.RotateDeg != -90 {
				t.Fatalf("vertical run RotateDeg = %v, want -90", op.RotateDeg)
			}
		}
	}

	want := 0
	for _, c := range vertCells {
		want += c.wantRuns
	}

	if got != want {
		t.Fatalf("display list has %d text ops, want %d", got, want)
	}

	return runW
}

// TestGPUTextFillVertical is added to scripts/check-graphics.sh.
func TestGPUTextFillVertical(t *testing.T) {
	if os.Getenv("OWNFRAME_REPLAY_GPU_TEST") != "1" {
		t.Skip("requires an isolated graphics session")
	}

	check := func() {
		d, err := render.DisplayList(context.Background(), vertPage(), vertPageW, vertPageH)
		if err != nil {
			t.Fatal(err)
		}

		runW := vertRuns(t, d)

		cpu, err := bitmap.Paint(d)
		if err != nil {
			t.Fatal(err)
		}

		vertCheck(t, "software", cpu, 1, runW)

		if dir := os.Getenv("OWNFRAME_TEXTFILL_DUMP"); dir != "" {
			xformFillDump(dir, cpu, "cpu-text-fill-vertical-1x.png")
		}

		for _, zoom := range []float64{1, 2} {
			w, h := int(vertPageW*zoom), int(vertPageH*zoom)
			img := newParityImage(w, h)
			img.Fill(image.White)
			DrawZoomed(img, d, zoom, 0, 0, 0, 0, 0)

			pixels := make([]byte, w*h*4)
			img.ReadPixels(pixels)
			img.Deallocate()

			gpu := &image.RGBA{Pix: pixels, Stride: w * 4, Rect: image.Rect(0, 0, w, h)}

			if dir := os.Getenv("OWNFRAME_TEXTFILL_DUMP"); dir != "" {
				xformFillDump(dir, gpu, "gpu-text-fill-vertical-"+strconv.FormatFloat(zoom, 'f', -1, 64)+"x.png")
			}

			vertCheck(t, "window", gpu, zoom, runW)

			if zoom == 1 {
				xformFillCompare(t, gpu, cpu, w, h)
			}
		}
	}

	if err := ebiten.RunGame(&zoomGame{check: check}); err != nil {
		t.Fatal(err)
	}
}

// vertCheck reads every cell of one picture.
func vertCheck(t *testing.T, painter string, img image.Image, zoom float64, runW float64) {
	t.Helper()

	rgba := textFillRGBA(img)
	scaled := func(r image.Rectangle) image.Rectangle {
		return image.Rect(
			int(float64(r.Min.X)*zoom), int(float64(r.Min.Y)*zoom),
			int(float64(r.Max.X)*zoom), int(float64(r.Max.Y)*zoom),
		)
	}

	for i, cell := range vertCells {
		label := fmt.Sprintf("%s zoom %v %s", painter, zoom, cell.name)
		box := vertBox(i)
		// The slot is the cell plus the gap to its neighbours, so ink that
		// strays out of the box is still seen.
		slot := scaled(image.Rect(box.Min.X-15, 0, box.Max.X+15, vertPageH))
		axis := [2]float64{0, 1}

		ink := textFillInk(rgba, slot)
		if ink.Empty() {
			t.Errorf("%s: no ink", label)

			continue
		}

		// The run reads down from the top of its box and stays inside it,
		// give or take the descender and a pixel of antialiasing.
		allowed := scaled(box.Inset(-8))
		if !ink.In(allowed) {
			t.Errorf("%s: ink %v leaves the box %v (reading direction or origin wrong)", label, ink, scaled(box))
		}

		if cell.stroke && xformFillCount(rgba, slot, xformFillGreenish) < 20 {
			t.Errorf("%s: no stroke-image pixels", label)
		}

		if xformFillCount(rgba, slot, func(r, g, b byte) bool { _, ok := textFillGradPos(r, g, b); return ok }) < 100 {
			t.Errorf("%s: fewer than 100 gradient pixels (run painted flat?)", label)

			continue
		}

		if got := xformFillCorrelation(rgba, slot, axis); got < 0.8 {
			t.Errorf("%s: gradient position correlates %.2f with the down-the-page axis, want > 0.8", label, got)
		}

		if lo, hi := textFillSpread(rgba, slot); lo > 0.3 || hi < 0.7 {
			t.Errorf("%s: gradient spans only %.2f to %.2f of its range", label, lo, hi)
		}

		extent := textFillExtent(rgba, slot, axis)
		if cell.upright {
			if extent < 40*zoom {
				t.Errorf("%s: glyph stack is only %.0f px tall", label, extent)
			}
		} else if want := runW * zoom; extent < want*0.88 || extent > want*1.12 {
			t.Errorf("%s: ink is %.0f px tall, want about %.0f (the run's advance)", label, extent, want)
		}

		if cell.sameAs >= 0 {
			refBox := vertBox(cell.sameAs)
			ref := scaled(image.Rect(refBox.Min.X-15, 0, refBox.Max.X+15, vertPageH))

			if diff := textFillCropDiff(rgba, ref, slot); diff > 0.5 {
				t.Errorf("%s: differs from %s by %.2f per pixel, a single line has one fragment so every break mode must match",
					label, vertCells[cell.sameAs].name, diff)
			}
		}
	}
}

// textFillInk is the bounding box of the pixels in slot that are not white.
func textFillInk(img *image.RGBA, slot image.Rectangle) image.Rectangle {
	var ink image.Rectangle

	for y := slot.Min.Y; y < slot.Max.Y; y++ {
		for x := slot.Min.X; x < slot.Max.X; x++ {
			i := img.PixOffset(x, y)
			if int(img.Pix[i])+int(img.Pix[i+1])+int(img.Pix[i+2]) < 700 {
				ink = ink.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}

	return ink
}

// textFillCropDiff is the mean absolute channel difference between two
// equal-size slots of one picture.
func textFillCropDiff(img *image.RGBA, a, b image.Rectangle) float64 {
	var sum float64

	n := 0

	for y := 0; y < a.Dy(); y++ {
		for x := 0; x < a.Dx() && x < b.Dx(); x++ {
			pa, pb := img.PixOffset(a.Min.X+x, a.Min.Y+y), img.PixOffset(b.Min.X+x, b.Min.Y+y)
			for k := range 3 {
				sum += math.Abs(float64(img.Pix[pa+k]) - float64(img.Pix[pb+k]))
			}

			n += 3
		}
	}

	return sum / float64(n)
}
