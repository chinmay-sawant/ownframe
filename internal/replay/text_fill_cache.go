package replay

import (
	"github.com/hajimehoshi/ebiten/v2"
	"image"
	"image/color"
	"math"
	"sync"
)

// Gradient text paints each run through two temporary images (the glyph mask
// and the gradient under it), so a repaint of static gradient text would
// allocate and fill them again for every run. Two layers avoid that:
//
//   - gradientTextCache keeps the composed result of one run, keyed by what
//     shapes its pixels: the run (the text raster key), the linear part of
//     its map, the colors, and each gradient image with its rectangle in the
//     run's own space. A repaint of an unchanged run blits one image.
//   - scratchPool lends the two temporary images to a miss, bucketed by size,
//     so a run that changes every frame (a rotation in motion, a zoom drag)
//     reuses images instead of allocating new ones.
//
// The key holds the zoom through the pixel size and the gradient rectangle,
// and the translation as the sub-pixel phase only: the integer origin is the
// blit position, so a scrolled run keeps its entry.

const (
	// gradientTextMaxSide and gradientTextMaxPixels bound one composed run.
	// A larger run paints directly through the scratch pool.
	gradientTextMaxSide   = 1024
	gradientTextMaxPixels = 1 << 21
	// gradientTextMaxEntries and gradientTextMaxTotal bound what one page
	// caches: 128 runs holding 8M pixels (32 MB of GPU bytes).
	gradientTextMaxEntries = 128
	gradientTextMaxTotal   = 8 << 20
	// scratchBucket rounds a scratch size up so near sizes share an image.
	scratchBucket = 32
	scratchMax    = 8
	scratchPixels = 8 << 20
)

// gradientLayerKey names one gradient layer of a run.
type gradientLayerKey struct {
	set        bool
	image      uint64
	x, y, w, h float64
}

// gradientTextKey names one composed gradient run.
type gradientTextKey struct {
	run          textRasterKey
	linear       [4]float64
	color        color.RGBA
	strokeWidth  float64
	strokeColor  [3]float64
	fill, stroke gradientLayerKey
}

type gradientTextEntry struct {
	img      *ebiten.Image
	min      image.Point
	tick     uint64
	pixelsAt int
}

// gradientTextStats counts the work the gradient text path did, for tests
// and benchmarks.
type gradientTextStats struct {
	Hits, Bakes, Direct uint64
	// Images is the number of images allocated: composed runs plus scratch.
	Images uint64
}

// gradientTextCache holds the composed runs and the scratch pool.
type gradientTextCache struct {
	mu      sync.Mutex
	entries map[gradientTextKey]*gradientTextEntry
	clock   uint64
	pixels  int
	off     bool
	stats   gradientTextStats
	scratch scratchPool
	// pixel is a 1 by 1 white image a tinted run scales to its size and draws
	// with a color scale; made on first use, dropped by flush.
	pixel *ebiten.Image
}

// tintPixel is the white pixel a tint draw scales up.
func (c *gradientTextCache) tintPixel() *ebiten.Image {
	if c.pixel == nil {
		c.pixel = ebiten.NewImage(1, 1)
		c.pixel.Fill(color.White)
	}

	return c.pixel
}

// scratchImage is a lent image: view is the exact size asked for, a window
// onto the bucket-sized image that backs it.
type scratchImage struct {
	full, view *ebiten.Image
}

// scratchPool keeps a few idle scratch images. It is touched only from the
// owning draw loop, so it takes no lock of its own.
type scratchPool struct {
	free   []*ebiten.Image
	pixels int
	made   *uint64
}

func bucketSize(n int) int {
	return (n + scratchBucket - 1) / scratchBucket * scratchBucket
}

// get lends a cleared image of w by h pixels.
func (p *scratchPool) get(w, h int) scratchImage {
	bw, bh := bucketSize(w), bucketSize(h)

	var full *ebiten.Image

	for i, img := range p.free {
		if b := img.Bounds(); b.Dx() == bw && b.Dy() == bh {
			full = img
			p.free = append(p.free[:i], p.free[i+1:]...)
			p.pixels -= bw * bh

			break
		}
	}

	if full == nil {
		full = ebiten.NewImage(bw, bh)
		if p.made != nil {
			*p.made++
		}
	}

	view := full
	if w != bw || h != bh {
		if sub, ok := full.SubImage(image.Rect(0, 0, w, h)).(*ebiten.Image); ok {
			view = sub
		}
	}

	view.Clear()

	return scratchImage{full: full, view: view}
}

// put takes the image back. The pool keeps scratchMax images and
// scratchPixels pixels; the oldest idle image goes first.
func (p *scratchPool) put(img scratchImage) {
	b := img.full.Bounds()
	p.free = append(p.free, img.full)
	p.pixels += b.Dx() * b.Dy()

	for len(p.free) > scratchMax || p.pixels > scratchPixels {
		old := p.free[0]
		p.free = p.free[1:]
		ob := old.Bounds()
		p.pixels -= ob.Dx() * ob.Dy()
		old.Deallocate()
	}
}

func (p *scratchPool) release() {
	for _, img := range p.free {
		img.Deallocate()
	}

	p.free = nil
	p.pixels = 0
}

func (c *gradientTextCache) lookup(key gradientTextKey) (gradientTextEntry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.entries[key]
	if !ok {
		return gradientTextEntry{}, false
	}

	c.clock++
	entry.tick = c.clock
	c.stats.Hits++

	return *entry, true
}

// store keeps a baked run and evicts the least recently used ones past the
// caps. A run baked twice keeps the first.
func (c *gradientTextCache) store(key gradientTextKey, img *ebiten.Image, min image.Point) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, dup := c.entries[key]; dup {
		img.Deallocate()

		return
	}

	if c.entries == nil {
		c.entries = make(map[gradientTextKey]*gradientTextEntry)
	}

	b := img.Bounds()
	c.clock++
	c.entries[key] = &gradientTextEntry{img: img, min: min, tick: c.clock, pixelsAt: b.Dx() * b.Dy()}
	c.pixels += b.Dx() * b.Dy()
	c.stats.Bakes++

	for len(c.entries) > gradientTextMaxEntries || c.pixels > gradientTextMaxTotal {
		var (
			victim gradientTextKey
			best   uint64
			found  bool
		)

		for k, e := range c.entries {
			if k != key && (!found || e.tick < best) {
				victim, best, found = k, e.tick, true
			}
		}

		if !found {
			break
		}

		c.pixels -= c.entries[victim].pixelsAt
		c.entries[victim].img.Deallocate()
		delete(c.entries, victim)
	}
}

// flush drops every composed run and scratch image.
func (c *gradientTextCache) flush() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, e := range c.entries {
		e.img.Deallocate()
	}

	c.entries = nil
	c.clock = 0
	c.pixels = 0
	c.scratch.release()

	if c.pixel != nil {
		c.pixel.Deallocate()
		c.pixel = nil
	}
}

// GradientTextStats reports how the gradient text path has painted since the
// renderer was created.
func (renderer *Renderer) GradientTextStats() (hits, bakes, direct, images uint64) {
	c := &renderer.gradText
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.stats.Hits, c.stats.Bakes, c.stats.Direct, c.stats.Images
}

// SetGradientTextCache turns the composed-run cache on or off. It exists for
// A/B comparison in tests and benchmarks.
func (renderer *Renderer) SetGradientTextCache(on bool) {
	renderer.gradText.off = !on
}

func gradientKeyOf(renderer *Renderer, layer *gradientLayer) gradientLayerKey {
	if !layer.ok {
		return gradientLayerKey{}
	}

	return gradientLayerKey{
		set:   true,
		image: renderer.images.keyFor(&layer.image),
		x:     textPhase(layer.x), y: textPhase(layer.y), w: textPhase(layer.w), h: textPhase(layer.h),
	}
}

// paintGradientRun draws the run onto dst, through the composed-run cache
// when its image fits the caps. The cached image is the run composed at its
// sub-pixel phase and blitted at the integer part of the origin, so a hit
// matches the direct paint.
func (renderer *Renderer) paintGradientRun(dst *ebiten.Image, run *gradientRun) {
	cache := &renderer.gradText
	cache.scratch.made = &cache.stats.Images

	left, top := int(math.Floor(run.geom.Element(0, geomTransCol))), int(math.Floor(run.geom.Element(1, geomTransCol)))
	offX, offY := run.geom.Element(0, geomTransCol)-float64(left), run.geom.Element(1, geomTransCol)-float64(top)

	at := run.geom
	at.SetElement(0, geomTransCol, offX)
	at.SetElement(1, geomTransCol, offY)

	box := deviceBox(run.local, &at)
	place := box.Add(image.Pt(left, top))

	visible := place.Intersect(dst.Bounds())
	if visible.Empty() {
		return
	}

	// A tint changes every frame while it runs, so a composed run would be
	// baked, cached and evicted once per step. A tinted run paints through the
	// scratch pool instead, which reuses its images.
	if cache.off || run.fill.tint.tinted() || box.Dx() > gradientTextMaxSide || box.Dy() > gradientTextMaxSide ||
		box.Dx()*box.Dy() > gradientTextMaxPixels {
		cache.stats.Direct++
		renderer.composeGradientRun(dst, visible, run, run.geom)

		return
	}

	key := renderer.gradientTextKey(run, offX, offY, &at)

	entry, ok := cache.lookup(key)
	if !ok {
		canvas := ebiten.NewImage(box.Dx(), box.Dy())
		cache.stats.Images++

		baked := at
		baked.Translate(-float64(box.Min.X), -float64(box.Min.Y))
		renderer.composeGradientRun(canvas, canvas.Bounds(), run, baked)
		cache.store(key, canvas, box.Min)

		entry = gradientTextEntry{img: canvas, min: box.Min}
	}

	dst.DrawImage(entry.img, &ebiten.DrawImageOptions{GeoM: translateGeo(float64(left+entry.min.X), float64(top+entry.min.Y))})
}

func (renderer *Renderer) gradientTextKey(run *gradientRun, offX, offY float64, at *ebiten.GeoM) gradientTextKey {
	key := gradientTextKey{
		run:    newTextRasterKey(run.op, run.content, offX, offY),
		linear: [4]float64{at.Element(0, 0), at.Element(0, 1), at.Element(1, 0), at.Element(1, 1)},
		color:  rgba(run.op),
		fill:   gradientKeyOf(renderer, &run.fill),
		stroke: gradientKeyOf(renderer, &run.stroke),
	}

	if width, clr, ok := run.op.TextStroke(); ok {
		key.strokeWidth, key.strokeColor = width, clr
	}

	return key
}
