package replay

import (
	"context"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/chinmay-sawant/ownframe/internal/render"
	"github.com/hajimehoshi/ebiten/v2"
)

// A wrapped paragraph painted with fill-image: the replay draws the glyphs as
// a mask over the gradient the engine laid out for the op (Op.TextFillImage).
// The test draws four stacked paragraphs through the replay painter, a control
// and the three fill-break modes, reads the pixels back, and checks where each
// line sits on the red to blue gradient. It runs at zoom 1 and at zoom 2: the
// gradient rectangle and the glyph mask are both scaled, so the positions do
// not change.

const (
	textFillPageW  = 240
	textFillRowH   = 130
	textFillRows   = 4
	textFillLines  = 4
	textFillTol    = 0.15
	textFillGrad   = "linear-gradient(90deg,#ef4444,#2563eb)"
	textFillSample = "Gradients paint wrapped words, and so on to the end"
)

// textFillPage stacks one paragraph per row on a white page.
func textFillPage() string {
	row := func(i int, style string) string {
		return `<p style="position:absolute;left:8px;top:` + strconv.Itoa(i*textFillRowH+8) +
			`px;margin:0;width:214px;font-size:22px;font-weight:700;line-height:30px;` + style + `">` + textFillSample + `</p>`
	}

	g := "fill-image:" + textFillGrad + ";"

	return `<body style="margin:0;background:#fff">` +
		row(0, "color:#334155") +
		row(1, g+"fill-break:bounding-box") +
		row(2, g+"fill-break:slice") +
		row(3, g+"fill-break:clone") + `</body>`
}

type textFillLine struct {
	left, right int
	atLeft      float64
	atRight     float64
}

// textFillGradPos reads a pixel as a position on the red to blue gradient, or
// reports false when it is not on it.
func textFillGradPos(r, g, b byte) (float64, bool) {
	red, blue := [3]float64{0xef, 0x44, 0x44}, [3]float64{0x25, 0x63, 0xeb}
	px := [3]float64{float64(r), float64(g), float64(b)}

	var dot, span, dist float64

	for i := range px {
		d := blue[i] - red[i]
		dot += (px[i] - red[i]) * d
		span += d * d
	}

	pos := dot / span

	for i := range px {
		want := red[i] + pos*(blue[i]-red[i])
		dist += (px[i] - want) * (px[i] - want)
	}

	return pos, math.Sqrt(dist) < 30
}

// textFillRead splits one row of the picture into lines of ink and reads the
// gradient position at the two ends of each.
func textFillRead(pixels []byte, width int, rows image.Rectangle) []textFillLine {
	at := func(x, y int) (byte, byte, byte) {
		i := (y*width + x) * 4

		return pixels[i], pixels[i+1], pixels[i+2]
	}

	ink := func(x, y int) bool {
		r, g, b := at(x, y)

		return int(r)+int(g)+int(b) < 600
	}

	rowInk := func(y int) bool {
		for x := rows.Min.X; x < rows.Max.X; x++ {
			if ink(x, y) {
				return true
			}
		}

		return false
	}

	var (
		lines []textFillLine
		from  = -1
	)

	for y := rows.Min.Y; y <= rows.Max.Y; y++ {
		on := y < rows.Max.Y && rowInk(y)

		switch {
		case on && from < 0:
			from = y
		case !on && from >= 0:
			lines = append(lines, textFillBand(pixels, width, rows, from, y, ink, at))
			from = -1
		}
	}

	return lines
}

func textFillBand(
	_ []byte, _ int, rows image.Rectangle, y0, y1 int,
	ink func(x, y int) bool, at func(x, y int) (byte, byte, byte),
) textFillLine {
	line := textFillLine{left: -1}

	for x := rows.Min.X; x < rows.Max.X; x++ {
		for y := y0; y < y1; y++ {
			if ink(x, y) {
				if line.left < 0 {
					line.left = x
				}

				line.right = x

				break
			}
		}
	}

	mean := func(x0, x1 int) float64 {
		sum, n := 0.0, 0

		for x := x0; x <= x1; x++ {
			for y := y0; y < y1; y++ {
				r, g, b := at(x, y)
				if pos, ok := textFillGradPos(r, g, b); ok {
					sum += pos
					n++
				}
			}
		}

		if n == 0 {
			return math.NaN()
		}

		return sum / float64(n)
	}

	line.atLeft, line.atRight = mean(line.left, line.left+3), mean(line.right-3, line.right)

	return line
}

// TestGPUTextFillBreakModes is added to scripts/check-graphics.sh.
func TestGPUTextFillBreakModes(t *testing.T) {
	if os.Getenv("OWNFRAME_REPLAY_GPU_TEST") != "1" {
		t.Skip("requires an isolated graphics session")
	}

	check := func() {
		d, err := render.DisplayList(context.Background(), textFillPage(), textFillPageW, textFillRowH*textFillRows)
		if err != nil {
			t.Fatal(err)
		}

		for _, zoom := range []float64{1, 2} {
			w, h := int(textFillPageW*zoom), int(textFillRowH*textFillRows*zoom)
			img := newParityImage(w, h)
			img.Fill(image.White)
			DrawZoomed(img, d, zoom, 0, 0, 0, 0, 0)

			pixels := make([]byte, w*h*4)
			img.ReadPixels(pixels)
			img.Deallocate()

			if dir := os.Getenv("OWNFRAME_TEXTFILL_DUMP"); dir != "" {
				textFillDump(dir, pixels, w, h, zoom)
			}

			textFillCheck(t, pixels, w, zoom)
		}
	}

	if err := ebiten.RunGame(&zoomGame{check: check}); err != nil {
		t.Fatal(err)
	}
}

func textFillCheck(t *testing.T, pixels []byte, width int, zoom float64) {
	t.Helper()

	rowRect := func(i int) image.Rectangle {
		return image.Rect(0, int(float64(i*textFillRowH)*zoom), width, int(float64((i+1)*textFillRowH)*zoom))
	}

	control := textFillRead(pixels, width, rowRect(0))
	if len(control) != textFillLines {
		t.Fatalf("zoom %v: control wrapped into %d lines, want %d", zoom, len(control), textFillLines)
	}

	for i, l := range control {
		if !math.IsNaN(l.atLeft) || !math.IsNaN(l.atRight) {
			t.Errorf("zoom %v: control line %d has gradient pixels", zoom, i+1)
		}
	}

	for idx, mode := range []string{"bounding-box", "slice", "clone"} {
		lines := textFillRead(pixels, width, rowRect(idx+1))
		if len(lines) != textFillLines {
			t.Fatalf("zoom %v %s: wrapped into %d lines, want %d", zoom, mode, len(lines), textFillLines)
		}

		widest, total := 0.0, 0.0
		for _, l := range lines {
			w := float64(l.right - l.left)
			widest = math.Max(widest, w)
			total += w
		}

		done := 0.0

		for i, l := range lines {
			w := float64(l.right - l.left)

			var start, end float64

			switch mode {
			case "bounding-box":
				start, end = 0, w/widest
			case "slice":
				start, end = done/total, (done+w)/total
			default:
				start, end = 0, 1
			}

			done += w

			for _, got := range []struct {
				name       string
				have, want float64
			}{{"start", l.atLeft, start}, {"end", l.atRight, end}} {
				if math.IsNaN(got.have) || math.Abs(got.have-got.want) > textFillTol {
					t.Errorf("zoom %v %s line %d %s: gradient position %.2f, want %.2f", zoom, mode, i+1, got.name, got.have, got.want)
				}
			}
		}
	}
}

// textFillDump writes the read-back picture for a developer to look at.
func textFillDump(dir string, pixels []byte, w, h int, zoom float64) {
	img := &image.RGBA{Pix: pixels, Stride: w * 4, Rect: image.Rect(0, 0, w, h)}

	f, err := os.Create(filepath.Join(dir, "gpu-text-fill-"+strconv.FormatFloat(zoom, 'f', -1, 64)+"x.png")) //nolint:gosec // dev-only dump into a directory the developer names
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()

	_ = png.Encode(f, img)
}
