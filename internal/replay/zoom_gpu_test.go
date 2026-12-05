package replay

import (
	"context"
	"image"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/render"
	"github.com/hajimehoshi/ebiten/v2"
)

// zoomGame runs check once inside the Ebiten loop, which pixel reads need.
type zoomGame struct {
	check func()
	ran   bool
}

func (g *zoomGame) Layout(int, int) (int, int) { return 640, 480 }

func (g *zoomGame) Update() error {
	if !g.ran {
		g.ran = true
		g.check()
	}

	return ebiten.Termination
}

func (g *zoomGame) Draw(*ebiten.Image) {}

// zoomInk draws source at zoom and returns the box of non-white pixels.
func zoomInk(t *testing.T, source string, width, height int, zoom float64) image.Rectangle {
	t.Helper()

	d, err := render.DisplayList(context.Background(), source, width, height)
	if err != nil {
		t.Fatal(err)
	}

	return zoomInkOf(t, d, width, height, zoom)
}

// zoomInkOf draws an already parsed display at zoom. Reusing one display keeps
// its font objects, as a window does across a zoom change, so a cache keyed on
// them can serve a bake from another zoom.
func zoomInkOf(t *testing.T, d *layout.Display, width, height int, zoom float64) image.Rectangle {
	t.Helper()

	w, h := int(float64(width)*zoom), int(float64(height)*zoom)
	img := newParityImage(w, h)
	defer img.Deallocate()
	img.Fill(image.White)
	DrawZoomed(img, d, zoom, 0, 0, 0, 0, 0)

	pixels := make([]byte, w*h*4)
	img.ReadPixels(pixels)

	var ink image.Rectangle
	for y := range h {
		for x := range w {
			at := (y*w + x) * 4
			if pixels[at] < 200 || pixels[at+1] < 200 || pixels[at+2] < 200 {
				ink = ink.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}

	return ink
}

// TestGPUZoomedDrawMatchesLargerLayout checks DrawZoomed paints a page at
// zoom times its size, with glyph sizes, borders, and radii scaled, and not
// the 1x raster stretched: its ink box matches the same page laid out at
// twice the CSS size and drawn at 1x.
func TestGPUZoomedDrawMatchesLargerLayout(t *testing.T) {
	if os.Getenv("OWNFRAME_REPLAY_GPU_TEST") != "1" {
		t.Skip("requires an isolated graphics session")
	}

	page := func(k float64) string {
		px := func(v int) string { return strconv.FormatFloat(float64(v)*k, 'f', -1, 64) + "px" }

		return `<body style="margin:0;background:#fff">` +
			`<div style="position:absolute;left:` + px(10) + `;top:` + px(10) + `;color:#000;font-size:` + px(18) + `">Zoomed text</div>` +
			`<div style="position:absolute;left:` + px(150) + `;top:` + px(10) + `;width:` + px(100) + `;height:` + px(30) +
			`;border:` + px(2) + ` solid #000;border-radius:` + px(8) + `"></div></body>`
	}

	// Text alone, as hundreds of identical labels the way a long page repeats
	// "Description:" on every row. A text raster baked at another zoom is only
	// reused when the sub-pixel phase of the run matches, about one run in
	// sixteen, so a single run can dodge a stale cache that a page of labels
	// cannot.
	textPage := func(k float64) string {
		var b strings.Builder
		b.WriteString(`<body style="margin:0;background:#fff">`)
		for i := range 240 {
			top := strconv.FormatFloat(float64(i)*0.2*k, 'f', -1, 64)
			b.WriteString(`<div style="position:absolute;left:0;top:` + top + `px;color:#000;font-size:` +
				strconv.FormatFloat(12*k, 'f', -1, 64) + `px">Zoomed text</div>`)
		}
		b.WriteString(`</body>`)

		return b.String()
	}

	check := func() {
		checkZoomedInk(t, page)
		checkZoomedInk(t, textPage)
	}
	if err := ebiten.RunGame(&zoomGame{check: check}); err != nil {
		t.Fatal(err)
	}
}

func checkZoomedInk(t *testing.T, page func(float64) string) {
	t.Helper()

	// Draw at 100% first so every cache holds the unzoomed bake: a cache that
	// keys on the layout size and not the pixel size would serve it again.
	d, err := render.DisplayList(context.Background(), page(1), 300, 60)
	if err != nil {
		t.Fatal(err)
	}

	zoomInkOf(t, d, 300, 60, 1)

	for _, zoom := range []float64{2, 1.5, 1, 2} {
		got := zoomInkOf(t, d, 300, 60, zoom)
		// The reference is laid out natively at the zoomed size.
		want := zoomInk(t, page(zoom), int(300*zoom), int(60*zoom), 1)
		if got.Empty() || want.Empty() {
			t.Fatalf("zoom %v: empty ink got %v want %v", zoom, got, want)
		}

		for _, e := range [4][2]int{
			{got.Min.X, want.Min.X}, {got.Min.Y, want.Min.Y},
			{got.Max.X, want.Max.X}, {got.Max.Y, want.Max.Y},
		} {
			if d := e[0] - e[1]; d < -4 || d > 4 {
				t.Errorf("zoom %v: zoomed ink %v, native %v", zoom, got, want)

				break
			}
		}
	}
}
