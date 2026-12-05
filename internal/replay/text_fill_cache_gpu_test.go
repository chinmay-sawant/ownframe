package replay

import (
	"context"
	"image"
	"os"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/render"
	"github.com/hajimehoshi/ebiten/v2"
)

// Gradient text keeps the composed result of each run and lends its two
// temporary images from a pool. The test checks that a repaint of an unchanged
// page allocates no image and draws the same pixels as the uncached path, and
// that a change of gradient, text, size, zoom or transform bakes a new image
// instead of reusing a stale one.

func cacheTestDisplay(t *testing.T, grad, word, extra string) *layout.Display {
	t.Helper()

	page := `<body style="margin:0;background:#fff"><div style="position:absolute;left:12px;top:10px;white-space:nowrap;` +
		`font-size:34px;font-weight:700;fill-image:` + grad + `;` + extra + `">` + word + `</div></body>`

	d, err := render.DisplayList(context.Background(), page, 300, 120)
	if err != nil {
		t.Fatal(err)
	}

	return d
}

func cachePaint(r *Renderer, d *layout.Display, zoom, dy float64) []byte {
	w, h := int(300*zoom), int(120*zoom)
	img := newParityImage(w, h)
	img.Fill(image.White)
	r.DrawZoomed(img, d, zoom, 0, dy, 0, 0, 0)

	pixels := make([]byte, w*h*4)
	img.ReadPixels(pixels)
	img.Deallocate()

	return pixels
}

// cacheTol and cacheStray: the composed run is the direct paint baked at the
// run's sub-pixel phase, so the pictures agree except where float rounding in
// the glyph sampling flips an edge pixel of a rotated run. A handful of
// channel values off by more than cacheTol is that; a stale run is hundreds.
const (
	cacheTol   = 2
	cacheStray = 8
)

func cacheSame(a, b []byte) bool {
	return len(a) == len(b) && cacheCount(a, b, cacheTol) <= cacheStray
}

// TestGPUTextFillCache is added to scripts/check-graphics.sh.
func TestGPUTextFillCache(t *testing.T) {
	if os.Getenv("OWNFRAME_REPLAY_GPU_TEST") != "1" {
		t.Skip("requires an isolated graphics session")
	}

	check := func() {
		redBlue := "linear-gradient(90deg,#ef4444,#2563eb)"
		greenAmber := "linear-gradient(90deg,#10b981,#f59e0b)"

		for _, extra := range []string{"", "transform:rotate(-15deg)"} {
			cacheCase(t, extra, redBlue, greenAmber)
		}
	}

	if err := ebiten.RunGame(&zoomGame{check: check}); err != nil {
		t.Fatal(err)
	}
}

func cacheCase(t *testing.T, extra, redBlue, greenAmber string) {
	t.Helper()

	name := "plain"
	if extra != "" {
		name = extra
	}

	d := cacheTestDisplay(t, redBlue, "Gradient", extra)
	cached, direct := &Renderer{}, &Renderer{}
	direct.SetGradientTextCache(false)

	defer cached.Close()
	defer direct.Close()

	want := cachePaint(direct, d, 1, 0)
	first := cachePaint(cached, d, 1, 0)

	if !cacheSame(first, want) {
		t.Errorf("%s: first cached paint differs from the direct paint", name)
	}

	hits, bakes, _, images := cached.GradientTextStats()
	if bakes == 0 || hits != 0 {
		t.Fatalf("%s: first paint hits=%d bakes=%d, want a bake and no hit", name, hits, bakes)
	}

	// Same page again, and scrolled by whole pixels: all hits, no new image.
	for _, dy := range []float64{0, 0, 7, -13} {
		got := cachePaint(cached, d, 1, dy)
		if dy == 0 {
			if !cacheSame(got, want) {
				t.Errorf("%s: repaint differs from the direct paint", name)
			}
		}
	}

	hits2, bakes2, _, images2 := cached.GradientTextStats()
	if bakes2 != bakes || images2 != images || hits2 < 4*bakes {
		t.Errorf("%s: repaints hits=%d bakes=%d->%d images=%d->%d, want only hits", name, hits2, bakes, bakes2, images, images2)
	}

	// Each change below must bake again and still match the direct paint.
	changes := []struct {
		label string
		d     *layout.Display
		zoom  float64
	}{
		{"zoom", d, 2},
		{"gradient", cacheTestDisplay(t, greenAmber, "Gradient", extra), 1},
		{"text", cacheTestDisplay(t, redBlue, "Gradients", extra), 1},
		{"size", cacheTestDisplay(t, redBlue, "Gradient", extra+";font-size:26px"), 1},
	}

	for _, c := range changes {
		_, before, _, _ := cached.GradientTextStats()
		got := cachePaint(cached, c.d, c.zoom, 0)
		_, after, _, _ := cached.GradientTextStats()

		if after == before {
			t.Errorf("%s: a %s change reused a cached run", name, c.label)
		}

		ref := cachePaint(direct, c.d, c.zoom, 0)
		if dir := os.Getenv("OWNFRAME_TEXTFILL_DUMP"); dir != "" {
			w := int(300 * c.zoom)
			xformFillDump(dir, &image.RGBA{Pix: got, Stride: w * 4, Rect: image.Rect(0, 0, w, int(120*c.zoom))}, "cache-"+c.label+"-cached.png")
			xformFillDump(dir, &image.RGBA{Pix: ref, Stride: w * 4, Rect: image.Rect(0, 0, w, int(120*c.zoom))}, "cache-"+c.label+"-direct.png")
		}

		if !cacheSame(got, ref) {
			t.Errorf("%s: %s change differs from the direct paint (%d channel values off by more than %d)",
				name, c.label, cacheCount(got, ref, cacheTol), cacheTol)
		}
	}

	// A steady repaint allocates no image and fewer Go objects than the
	// uncached path, which makes two scratch images per run.
	_, bakesBefore, _, imagesBefore := cached.GradientTextStats()
	cachedAllocs := testing.AllocsPerRun(5, func() { cachePaintNoRead(cached, d) })
	directAllocs := testing.AllocsPerRun(5, func() { cachePaintNoRead(direct, d) })
	_, bakesAfter, _, imagesAfter := cached.GradientTextStats()

	t.Logf("%s: steady repaint allocs/run cached=%.0f uncached=%.0f", name, cachedAllocs, directAllocs)

	if bakesAfter != bakesBefore || imagesAfter != imagesBefore {
		t.Errorf("%s: steady repaint baked %d runs and made %d images", name, bakesAfter-bakesBefore, imagesAfter-imagesBefore)
	}

	if cachedAllocs >= directAllocs {
		t.Errorf("%s: cached repaint allocs %.0f, uncached %.0f; want fewer", name, cachedAllocs, directAllocs)
	}

	cached.Close()

	if hits, bakes, _, _ := cached.GradientTextStats(); hits == 0 || bakes == 0 {
		t.Errorf("%s: counters reset by Close", name)
	}

	if len(cached.gradText.entries) != 0 || len(cached.gradText.scratch.free) != 0 {
		t.Errorf("%s: Close left %d runs and %d scratch images", name, len(cached.gradText.entries), len(cached.gradText.scratch.free))
	}
}

// cachePaintNoRead paints into one shared target without a read-back, so the
// allocation count is the painter's.
func cachePaintNoRead(r *Renderer, d *layout.Display) {
	if cacheTarget == nil {
		cacheTarget = newParityImage(300, 120)
	}

	r.DrawZoomed(cacheTarget, d, 1, 0, 0, 0, 0, 0)
}

var cacheTarget *ebiten.Image

func cacheCount(a, b []byte, over int) (n int) {
	for i := range a {
		d := int(a[i]) - int(b[i])
		if d > over || -d > over {
			n++
		}
	}

	return n
}
