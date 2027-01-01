package window

import (
	"image"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/hajimehoshi/ebiten/v2"
)

type paintSurface uint8

const (
	surfaceUnset paintSurface = iota
	surfaceFitted
	surfaceBitmapView
	surfaceBitmap
	surfaceSticky
	surfaceScaled
	surfaceDirect
	surfaceBackdrop
	surfaceViewport
	surfaceTiles
	surfaceZoomed
)

type surfaceFrame struct {
	mode    paintSurface
	damage  dirtyTaker
	content image.Point
	display *layout.Display
	// bypass marks a direct frame chosen over the tile grid because the
	// animation damages most of the viewport.
	bypass bool
	// stickyOverlay marks a surfaceViewport frame that draws s.stickyComp.base
	// and composites the translated sticky ops right before fixed chrome.
	stickyOverlay bool
}

// drawContent selects a surface once. Both its resources and subsequent
// idle decision follow the mode that actually painted the frame.
func (s *shell) drawContent(dst *ebiten.Image) {
	var frame surfaceFrame
	switch {
	case s.viewLocked():
		frame.mode = surfaceFitted
	case s.bitmapView.img != nil:
		frame.mode = surfaceBitmapView
	case s.display == nil:
		frame.mode = surfaceBitmap
	case s.zoomDst != nil:
		frame.mode = surfaceZoomed
	case s.viewportSticky:
		if !s.stretched() {
			replay := s.replaySurface()
			if (replay.mode == surfaceViewport || replay.mode == surfaceTiles) && s.prepareStickyOverlay() {
				frame = surfaceFrame{
					mode:          surfaceViewport,
					damage:        replay.damage,
					display:       s.stickyComp.base,
					stickyOverlay: true,
				}
				break
			}
		}
		if sticky := s.stickyDisplay(); sticky != s.display {
			frame.mode = surfaceSticky
			frame.display = sticky
		} else if s.stretched() {
			frame.mode = surfaceScaled
		} else {
			frame = s.replaySurface()
		}
	case s.stretched():
		frame.mode = surfaceScaled
	default:
		frame = s.replaySurface()
	}
	s.paintFrame(dst, frame)
}

func (s *shell) replaySurface() surfaceFrame {
	damage, canTake := s.damageTaker()
	if s.renderer.HasBackdropFilter(s.display) {
		return surfaceFrame{mode: surfaceBackdrop, damage: damage}
	}
	if !canTake || s.fullReplay() || !s.bufferOrderSafe() {
		return surfaceFrame{mode: surfaceDirect}
	}
	w, h := s.contentSize()
	if oversized(w, h) || s.gridTooBig(w, h) || s.windowing() {
		return surfaceFrame{mode: surfaceViewport, damage: damage}
	}
	if s.bypassTiles() {
		return surfaceFrame{mode: surfaceDirect, damage: damage, bypass: true}
	}
	return surfaceFrame{mode: surfaceTiles, damage: damage, content: image.Pt(w, h)}
}

// usePaintSurface is the transition for the replay buffers and promoted
// layers. Transient scaling textures are released before drawing again.
// Backdrop replay can reuse its texture only across consecutive filtered
// frames. A direct replay can hold the old grid until the next mode switch.
func (s *shell) usePaintSurface(next paintSurface) bool {
	previous := s.surface
	s.surface = next

	hadViewport := s.viewport.buf != nil || s.viewport.valid
	if next != surfaceViewport {
		s.disposeViewport()
	}
	if next != surfaceViewport && next != surfaceTiles {
		s.disposeFixedCache()
	}
	if next != surfaceBackdrop || previous != surfaceBackdrop {
		s.dropScaleBuf()
	}
	if next != surfaceBackdrop {
		s.partial.backdropDisplay = nil
		s.partial.backdropClean = false
		if next != surfaceSticky {
			s.renderer.ReleaseBackdrops()
		}
	}

	switch next {
	case surfaceTiles:
		s.dropRetainedTiles()
		if previous == surfaceDirect {
			// Direct replay may have demoted layers whose pixels the old
			// grid did not paint. Rebuild the grid before presenting it again.
			s.dropTiles()
		}
	case surfaceViewport:
		if s.partial.tiles != nil {
			s.dropTiles()
			s.partial = partialState{}
		}
	case surfaceDirect:
		s.dropRetainedTiles()
	default:
		s.dropTiles()
	}
	if next != surfaceViewport && (next != surfaceTiles || hadViewport) {
		s.demoteLayers()
	}

	s.partial.paints, s.partial.paintPx, s.partial.pins = 0, 0, 0
	s.partial.blits, s.partial.blitPx = 0, 0
	return previous == next
}

func (s *shell) paintFrame(dst *ebiten.Image, frame surfaceFrame) {
	display := s.display
	if frame.mode == surfaceSticky {
		if frame.display != nil {
			display = frame.display
		} else {
			display = s.stickyDisplay()
		}
	}
	sameSurface := s.usePaintSurface(frame.mode)
	switch frame.mode {
	case surfaceBackdrop:
		s.drawBackdrop(dst, frame.damage, sameSurface)
		return
	case surfaceViewport:
		stale := s.frameStale(dst) || !sameSurface
		if frame.stickyOverlay {
			s.syncStickyViewport()
			s.drawViewport(dst, frame.display, frame.damage)
		} else {
			s.drawViewport(dst, s.display, frame.damage)
		}
		if stale {
			s.viewport.blitOnly = false
		}
		return
	case surfaceTiles:
		s.drawTileSurface(dst, frame, s.frameStale(dst) || !sameSurface)
		return
	case surfaceZoomed:
		// The page paints onto the window itself; dst is the transparent chrome layer.
		s.drawZoomedPage(display)
		return
	}

	dst.Fill(s.pageBackground())
	switch frame.mode {
	case surfaceFitted:
		s.drawFitted(dst)
	case surfaceBitmapView:
		dst.DrawImage(s.bitmapView.img, nil)
	case surfaceBitmap:
		s.drawBitmapPage(dst)
	case surfaceSticky:
		switch {
		case s.stretched():
			s.drawReplayScaled(dst, display)
		case s.renderer.HasBackdropFilter(display):
			s.renderer.DrawBackdropFrame(dst, s.backdropFrame(display, nil))
		default:
			s.directReplay(dst, display)
		}
	case surfaceScaled:
		s.drawReplayScaled(dst, s.display)

	case surfaceDirect:
		if frame.bypass {
			// A bypassed frame is an animation: never clean.
			s.directClean = false
			s.bypass.take(frame.damage, s.visibleRect())
		} else {
			s.noteDirectFrame(dst, sameSurface)
		}
		s.directReplay(dst, s.display)
	}
}

// drawFitted paints the whole page inside the window.
// One scale serves both axes, and the page stays centered.
func (s *shell) drawFitted(dst *ebiten.Image) {
	scale, ox, oy := s.fit()
	w, h := s.contentSize()
	if w < 1 || h < 1 || scale <= 0 {
		return
	}

	if s.display != nil {
		s.blitFitted(dst, w, h, scale, ox, oy, func(buf *ebiten.Image) {
			s.renderer.Draw(buf, s.display, 0, 0)
		})

		return
	}

	if s.img == nil {
		return
	}

	s.blitFitted(dst, w, h, scale, ox, oy, func(buf *ebiten.Image) {
		buf.DrawImage(s.img, nil)
	})
}

func (s *shell) blitFitted(dst *ebiten.Image, w, h int, scale, ox, oy float64, paint func(*ebiten.Image)) {
	if oversized(w, h) {
		// No image can hold the page, so the fit drops the scale.
		if s.display != nil {
			s.directReplay(dst, s.display)
		}

		return
	}

	buf := s.ensureScaleBuf(w, h)

	fillBackground(buf, s.pageBackground())
	paint(buf)

	var op ebiten.DrawImageOptions
	op.Filter = ebiten.FilterLinear
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(ox, oy)
	dst.DrawImage(buf, &op)
}

// stickyKey is what a sticky projection depends on.
type stickyKey struct {
	display                         *layout.Display
	gen                             uint64
	scrollX, scrollY, width, height int
}

// evictStickyBuf drops the cached sticky projection and evicts any renderer
// plan built for its display buffer.
func (s *shell) evictStickyBuf() {
	if s.stickyBuf != nil {
		s.renderer.EvictDisplay(s.stickyBuf)
		s.stickyBuf = nil
		s.stickyBufFrom = nil
		s.stickyBufGen = 0
	}
	s.sticky = nil
	s.stickyFrom = stickyKey{}
}

// stickyDisplay projects the scroll-dependent operations without changing
// the source display stored on the shell. The projection copies every
// operation and box, and the renderer plans replay per display, so an
// unchanged frame returns the same one.
func (s *shell) stickyDisplay() *layout.Display {
	s.syncStickyViewport()
	width, height := s.viewSize()
	key := stickyKey{
		display: s.display, gen: s.app.Generation(),
		scrollX: s.scrollX, scrollY: s.scrollY, width: width, height: height,
	}
	// A running animation patches operations in place.
	live := (s.isTicking() && s.frameOptIn) || s.motionActive()
	if !live && s.sticky != nil && key == s.stickyFrom {
		return s.sticky
	}

	// Scrolling rewrites the last projection of this content in place. Evict
	// any renderer plan for the buffer right before mutating it so unchanged
	// frames keep their plan across paints.
	var previous *layout.Display
	if s.stickyBuf != nil {
		if s.stickyBufFrom == s.display && s.stickyBufGen == key.gen {
			previous = s.stickyBuf
			s.renderer.EvictDisplay(previous)
		} else {
			s.evictStickyBuf()
		}
	}

	view := layout.StickyViewInto(
		previous,
		s.display,
		float64(s.scrollX),
		float64(s.scrollY),
		float64(width),
		float64(height),
	)
	s.sticky, s.stickyFrom = view, key
	if view != s.display {
		s.stickyBuf, s.stickyBufFrom, s.stickyBufGen = view, s.display, key.gen
	}

	return view
}

// noteDirectFrame records whether this direct replay draws the same picture
// as the one before. A direct frame always repaints the whole page, so this
// only feeds the pacer: without it a page that keeps to the direct path (for
// one, pinned chrome under later unpinned paint) presents at the full rate
// forever while nothing changes.
func (s *shell) noteDirectFrame(dst *ebiten.Image, sameSurface bool) {
	damaged := false
	taker, reports := s.damageTaker()
	if reports {
		_, damaged = taker.TakeDirtyRects()
	}

	key := zoomPaintKey{
		display: s.display, gen: s.app.Generation(),
		scrollX: s.scrollX, scrollY: s.scrollY, redrawX: s.redrawX, redrawY: s.redrawY,
		size: dst.Bounds().Size(),
	}
	s.directClean = sameSurface && reports && !damaged && key == s.directPaint &&
		!s.fullReplay() && (!s.isTicking() || !s.frameOptIn) && !s.motionActive() && !s.renderer.LayersActive(s.display)
	s.directPaint = key
}
