package window

import (
	"image"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/hajimehoshi/ebiten/v2"
)

type fixedCacheKey struct {
	display  *layout.Display
	seq      uint64
	layerGen uint64
	bounds   image.Rectangle
}

type fixedCacheState struct {
	buf   *ebiten.Image
	key   fixedCacheKey
	valid bool
	empty bool
}

// drawFixedCached replays viewport-fixed ops into an offscreen buffer once per
// display generation and blits that texture on subsequent frames. Apps whose
// chrome is mostly position:fixed avoid re-blitting hundreds of text and border
// ops on every unchanged present.
func (s *shell) drawFixedCached(clip *ebiten.Image, d *layout.Display) {
	if clip == nil || d == nil {
		return
	}
	bounds := clip.Bounds()
	if bounds.Empty() {
		return
	}
	if bounds.Min != (image.Point{}) {
		s.renderer.DrawFixed(clip, d)
		return
	}

	key := fixedCacheKey{
		display:  d,
		seq:      s.seq,
		layerGen: s.layerGeneration(),
		bounds:   bounds,
	}
	fc := &s.fixedCache
	if !fc.valid || fc.key != key {
		if !displayHasFixed(d) {
			fc.key = key
			fc.valid = true
			fc.empty = true
			return
		}
		if fc.buf == nil || fc.buf.Bounds() != bounds {
			if fc.buf != nil {
				fc.buf.Deallocate()
			}
			fc.buf = ebiten.NewImageWithOptions(bounds, &ebiten.NewImageOptions{Unmanaged: true})
		} else {
			fc.buf.Clear()
		}
		s.renderer.DrawFixed(fc.buf, d)
		fc.key = key
		fc.valid = true
		fc.empty = false
	}

	if !fc.empty && fc.buf != nil {
		clip.DrawImage(fc.buf, nil)
	}
}

func (s *shell) disposeFixedCache() {
	if s.fixedCache.buf != nil {
		s.fixedCache.buf.Deallocate()
	}
	s.fixedCache = fixedCacheState{}
}

func displayHasFixed(d *layout.Display) bool {
	if d == nil {
		return false
	}
	for i := range d.Ops {
		if d.Ops[i].Fixed {
			return true
		}
	}
	return false
}
