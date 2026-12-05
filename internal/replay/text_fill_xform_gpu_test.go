package replay

import (
	"context"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/chinmay-sawant/ownframe/internal/bitmap"
	"github.com/chinmay-sawant/ownframe/internal/render"
	"github.com/hajimehoshi/ebiten/v2"
)

// Gradient text under a CSS transform. The window painter used to paint a
// transformed run in its flat color; it now draws the glyphs and the gradient
// through the same matrix, so the gradient turns, scales and skews with the
// text. The software painter (internal/bitmap) already did that, so the test
// paints one page with both and compares them block by block, then reads each
// cell back to confirm the gradient runs along the rotated axis.

const (
	xformFillPageW = 420
	xformFillPageH = 330
	xformFillGrad  = "linear-gradient(90deg,#ef4444,#2563eb)"
	xformFillBlock = 8
)

type xformFillCell struct {
	name      string
	style     string
	box       image.Rectangle // CSS pixels the painted run stays inside
	axis      [2]float64      // direction the gradient runs, in device space
	strokeAlt bool
}

var xformFillCells = []xformFillCell{
	{name: "rotate(-20deg)", style: "left:20px;top:30px;transform:rotate(-20deg)", box: image.Rect(0, 0, 210, 100), axis: [2]float64{math.Cos(-20 * math.Pi / 180), math.Sin(-20 * math.Pi / 180)}},
	{name: "rotate(90deg)", style: "left:330px;top:80px;transform:rotate(90deg)", box: image.Rect(340, 20, 420, 190), axis: [2]float64{0, 1}},
	{name: "scale(1.6)", style: "left:40px;top:120px;transform:scale(1.6);transform-origin:0 0", box: image.Rect(20, 100, 280, 190), axis: [2]float64{1, 0}},
	{name: "skewX(-25deg)", style: "left:40px;top:215px;transform:skewX(-25deg)", box: image.Rect(0, 190, 190, 260), axis: [2]float64{1, 0}},
	{name: "rotate(25deg) stroke-image", style: "left:200px;top:260px;transform:rotate(25deg);-webkit-text-stroke:2px #111;stroke-image:linear-gradient(90deg,#10b981,#f59e0b)", box: image.Rect(150, 200, 420, 330), axis: [2]float64{math.Cos(25 * math.Pi / 180), math.Sin(25 * math.Pi / 180)}, strokeAlt: true},
}

func xformFillPage() string {
	page := `<body style="margin:0;background:#fff">`

	for _, c := range xformFillCells {
		page += `<div style="position:absolute;white-space:nowrap;font-size:30px;font-weight:700;fill-image:` + xformFillGrad +
			";" + c.style + `">Gradient</div>`
	}

	return page + `</body>`
}

// blockMeans averages img over blocks of xformFillBlock device pixels.
func blockMeans(img image.Image, w, h int) [][3]float64 {
	bw, bh := (w+xformFillBlock-1)/xformFillBlock, (h+xformFillBlock-1)/xformFillBlock
	sums := make([][3]float64, bw*bh)

	for y := range h {
		for x := range w {
			c, _ := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			// Composite over white so a translucent edge compares like the page.
			a := float64(c.A) / 255
			i := (y/xformFillBlock)*bw + x/xformFillBlock
			sums[i][0] += float64(c.R)*a + 255*(1-a)
			sums[i][1] += float64(c.G)*a + 255*(1-a)
			sums[i][2] += float64(c.B)*a + 255*(1-a)
		}
	}

	n := float64(xformFillBlock * xformFillBlock)
	for i := range sums {
		for k := range sums[i] {
			sums[i][k] /= n
		}
	}

	return sums
}

// TestGPUTextFillTransformed is added to scripts/check-graphics.sh.
func TestGPUTextFillTransformed(t *testing.T) {
	if os.Getenv("OWNFRAME_REPLAY_GPU_TEST") != "1" {
		t.Skip("requires an isolated graphics session")
	}

	check := func() {
		d, err := render.DisplayList(context.Background(), xformFillPage(), xformFillPageW, xformFillPageH)
		if err != nil {
			t.Fatal(err)
		}

		cpu, err := bitmap.Paint(d)
		if err != nil {
			t.Fatal(err)
		}

		for _, zoom := range []float64{1, 2} {
			w, h := int(xformFillPageW*zoom), int(xformFillPageH*zoom)
			img := newParityImage(w, h)
			img.Fill(image.White)
			DrawZoomed(img, d, zoom, 0, 0, 0, 0, 0)

			pixels := make([]byte, w*h*4)
			img.ReadPixels(pixels)
			img.Deallocate()

			gpu := &image.RGBA{Pix: pixels, Stride: w * 4, Rect: image.Rect(0, 0, w, h)}

			if dir := os.Getenv("OWNFRAME_TEXTFILL_DUMP"); dir != "" {
				xformFillDump(dir, gpu, "gpu-text-fill-xform-"+strconv.FormatFloat(zoom, 'f', -1, 64)+"x.png")

				if zoom == 1 {
					xformFillDump(dir, cpu, "cpu-text-fill-xform-1x.png")
				}
			}

			xformFillCheck(t, gpu, w, h, zoom)

			if zoom == 1 {
				xformFillCompare(t, gpu, cpu, w, h)
			}
		}
	}

	if err := ebiten.RunGame(&zoomGame{check: func() { check(); xformFillClip(t) }}); err != nil {
		t.Fatal(err)
	}
}

// xformFillClip paints a rotated gradient run inside an overflow:hidden box
// that cuts it, and requires ink inside the box and none outside.
func xformFillClip(t *testing.T) {
	t.Helper()

	const page = `<body style="margin:0;background:#fff"><div style="position:absolute;left:40px;top:40px;width:110px;height:44px;` +
		`overflow:hidden"><div style="position:absolute;left:-10px;top:0;white-space:nowrap;font-size:44px;font-weight:700;` +
		`fill-image:` + xformFillGrad + `;transform:rotate(-12deg)">Gradient</div></div></body>`

	d, err := render.DisplayList(context.Background(), page, 220, 140)
	if err != nil {
		t.Fatal(err)
	}

	for _, zoom := range []float64{1, 2} {
		w, h := int(220*zoom), int(140*zoom)
		img := newParityImage(w, h)
		img.Fill(image.White)
		DrawZoomed(img, d, zoom, 0, 0, 0, 0, 0)

		pixels := make([]byte, w*h*4)
		img.ReadPixels(pixels)
		img.Deallocate()

		box := image.Rect(int(40*zoom), int(40*zoom), int(150*zoom), int(84*zoom))
		inside, outside := 0, 0

		for y := range h {
			for x := range w {
				i := (y*w + x) * 4
				if int(pixels[i])+int(pixels[i+1])+int(pixels[i+2]) > 740 {
					continue
				}

				if image.Pt(x, y).In(box) {
					inside++
				} else {
					outside++
				}
			}
		}

		if dir := os.Getenv("OWNFRAME_TEXTFILL_DUMP"); dir != "" {
			xformFillDump(dir, &image.RGBA{Pix: pixels, Stride: w * 4, Rect: image.Rect(0, 0, w, h)}, "gpu-text-fill-xform-clip-"+strconv.FormatFloat(zoom, 'f', -1, 64)+"x.png")
		}

		if inside < 200 || outside != 0 {
			t.Errorf("zoom %v clipped rotated gradient run: %d ink pixels inside the box, %d outside; want some inside and none outside", zoom, inside, outside)
		}
	}
}

// xformFillCheck reads each cell: the gradient must show on the glyphs and
// span most of its range along the rotated axis, which a flat run cannot.
func xformFillCheck(t *testing.T, img *image.RGBA, w, h int, zoom float64) {
	t.Helper()

	for _, cell := range xformFillCells {
		box := image.Rect(
			int(float64(cell.box.Min.X)*zoom), int(float64(cell.box.Min.Y)*zoom),
			min(w, int(float64(cell.box.Max.X)*zoom)), min(h, int(float64(cell.box.Max.Y)*zoom)),
		)

		onGradient := 0

		for y := box.Min.Y; y < box.Max.Y; y++ {
			for x := box.Min.X; x < box.Max.X; x++ {
				i := img.PixOffset(x, y)

				if _, ok := textFillGradPos(img.Pix[i], img.Pix[i+1], img.Pix[i+2]); ok && !cell.strokeAlt {
					onGradient++
				}
			}
		}

		if cell.strokeAlt {
			// The outline gradient is green to amber and the fill is the
			// red to blue one: both must show.
			if xformFillCount(img, box, xformFillGreenish) < 20 {
				t.Errorf("zoom %v %s: no stroke-image pixels", zoom, cell.name)
			}

			if xformFillCount(img, box, func(r, g, b byte) bool { _, ok := textFillGradPos(r, g, b); return ok }) < 20 {
				t.Errorf("zoom %v %s: no fill-image pixels", zoom, cell.name)
			}

			continue
		}

		if onGradient < 100 {
			t.Errorf("zoom %v %s: only %d gradient pixels (run painted flat?)", zoom, cell.name, onGradient)

			continue
		}

		// Gradient position must grow along the axis: correlate the two.
		if got := xformFillCorrelation(img, box, cell.axis); got < 0.8 {
			t.Errorf("zoom %v %s: gradient position correlates %.2f with the text axis, want > 0.8", zoom, cell.name, got)
		}
	}
}

func xformFillGreenish(r, g, b byte) bool {
	return int(g) > int(r)+30 && int(g) > int(b)+30
}

func xformFillCount(img *image.RGBA, box image.Rectangle, ok func(r, g, b byte) bool) int {
	n := 0

	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			i := img.PixOffset(x, y)
			if ok(img.Pix[i], img.Pix[i+1], img.Pix[i+2]) {
				n++
			}
		}
	}

	return n
}

// xformFillCorrelation is the Pearson correlation between the gradient
// position of every on-gradient pixel and its distance along axis.
func xformFillCorrelation(img *image.RGBA, box image.Rectangle, axis [2]float64) float64 {
	var n, sp, sa, spp, saa, spa float64

	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			i := img.PixOffset(x, y)

			pos, ok := textFillGradPos(img.Pix[i], img.Pix[i+1], img.Pix[i+2])
			if !ok {
				continue
			}

			along := float64(x)*axis[0] + float64(y)*axis[1]
			n++
			sp += pos
			sa += along
			spp += pos * pos
			saa += along * along
			spa += pos * along
		}
	}

	if n < 2 {
		return 0
	}

	num := n*spa - sp*sa
	den := math.Sqrt((n*spp - sp*sp) * (n*saa - sa*sa))

	if den == 0 {
		return 0
	}

	return num / den
}

// xformFillCompare compares the window painter with the software painter on
// block averages, so the different glyph rasterizers do not matter.
func xformFillCompare(t *testing.T, gpu, cpu image.Image, w, h int) {
	t.Helper()

	a, b := blockMeans(gpu, w, h), blockMeans(cpu, w, h)

	var total, worst float64

	for i := range a {
		var d float64

		for k := range a[i] {
			d += math.Abs(a[i][k] - b[i][k])
		}

		d /= 3
		total += d
		worst = math.Max(worst, d)
	}

	mean := total / float64(len(a))
	t.Logf("window vs software block means: mean diff %.2f, worst block %.1f (of 255)", mean, worst)

	if mean > 2 {
		t.Errorf("window and software painters differ: mean block diff %.2f, want <= 2", mean)
	}
}

func xformFillDump(dir string, img image.Image, name string) {
	f, err := os.Create(filepath.Join(dir, name)) //nolint:gosec // dev-only dump into a directory the developer names
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()

	_ = png.Encode(f, img)
}
