package frame

import (
	"context"
	"math"
	"strconv"

	"github.com/chinmay-sawant/ownframe/internal/motion"
)

// layoutDims is the number of layout sizes a spring can drive: width and height.
const layoutDims = 2

// layoutEpsilon is the size change, in CSS pixels, below which a layout spring
// does not ask for another relayout. It is also the smallest padding and border
// difference the set will correct for.
const layoutEpsilon = 0.01

// layoutChannel is the channel that drives layout dimension i.
func layoutChannel(i int) Channel { return [layoutDims]Channel{SpringWidth, SpringHeight}[i] }

// layoutProp is the CSS property layout dimension i overrides.
func layoutProp(i int) string { return [layoutDims]string{"width", "height"}[i] }

// layoutDim reports which layout dimension a channel drives.
func (c Channel) layoutDim() (int, bool) {
	switch c {
	case SpringWidth:
		return 0, true
	case SpringHeight:
		return 1, true
	}

	return 0, false
}

// layoutDim is the layout state of one dimension of one element.
type layoutDim struct {
	// box is the element's border-box size in CSS pixels in the bound display.
	// base is that size before any spring touched it, the origin a delta is
	// measured from.
	box, base float64
	// chrome is the padding and border the box adds to a content-box CSS size:
	// the engine's override sets the content size, but box and base are the
	// border box. It is learned from the first relayout, see calibrate.
	chrome float64
	// applied is the CSS size last handed to the page and next the one being
	// handed. set says applied is valid, dirty asks the next step to apply the
	// current size, and calibrated says chrome was measured since the last time
	// the element was laid out from outside.
	applied, next float64
	set, dirty    bool
	calibrated    bool
}

// SpringLayoutHost is the optional page surface layout channels need.
// *page.Page satisfies it. A host without it leaves width and height springs
// unapplied.
type SpringLayoutHost interface {
	// SetElementsOverrides lays the requested elements out again in one engine
	// pass with each one's layout property values applied to its cascade. The
	// engine keeps none of them between calls, so every call carries every
	// layout property of every element whose size the set still holds: an
	// element left out goes back to its declared size.
	//
	// It reports false, with no error, when the page cannot apply it yet and the
	// call should be repeated on the next frame. On an error it still reports
	// true when the page adopted a display, which happens when the engine had
	// patched some containing blocks before one failed.
	SetElementsOverrides(ctx context.Context, requests []motion.LayoutRequest) (bool, error)
}

// layoutDirty reports whether a layout channel still has a size to apply.
func (e *springElem) layoutDirty() bool {
	for i := range e.lay {
		if e.used[layoutChannel(i)] && e.lay[i].dirty {
			return true
		}
	}

	return false
}

// markLayoutDirty asks the next step to apply every layout channel in use.
func (e *springElem) markLayoutDirty() {
	for i := range e.lay {
		if e.used[layoutChannel(i)] {
			e.lay[i].dirty = true
		}
	}
}

// resetLayout reads the laid-out sizes again after a display the set did not
// produce: the page is at its declared sizes, so the base is read again and
// every layout channel in use owes a relayout and a new calibration.
func (e *springElem) resetLayout() {
	for i := range e.lay {
		d := &e.lay[i]
		d.base, d.set, d.calibrated = d.box, false, false
		d.dirty = e.used[layoutChannel(i)]
	}
}

// layoutPending reports whether any layout channel still has a size to apply.
func (s *SpringSet) layoutPending() bool {
	for _, e := range s.elems {
		if e.layoutDirty() {
			return true
		}
	}

	return false
}

// applyLayout hands the layout sizes of this frame to the page as one relayout.
// The batch is every element with a dirty size plus every element whose earlier
// size the page still holds, because the engine starts from the declared page
// and keeps no override between calls: leaving a settled sibling out would put
// it back at its declared size. The relayout replaces the display, so on success
// the set rebinds every element to the new one before any pose is written. A
// size the page cannot apply yet stays dirty and is retried on the next frame.
//
// A second pass runs only right after the first relayout of a calibration found
// padding or border the first size did not account for, before any frame is
// drawn, so the wrong size is never painted. Stats().Relayouts counts passes, one
// per call to the page, not one per element.
func (s *SpringSet) applyLayout(ctx context.Context) {
	lh, ok := s.host.(SpringLayoutHost)
	if !ok {
		return
	}
	const passes = 2
	for range passes {
		if !s.layoutBatch() {
			return
		}
		applied, err := lh.SetElementsOverrides(ctx, s.requests)
		if err != nil {
			// The engine refused the batch, for example because an element sits
			// inside an out-of-flow box. Retrying every frame cannot help, so the
			// sizes stay where layout put them until the next target. The page
			// may hold only some of them, so none is assumed applied.
			s.layoutErr = err
			for _, e := range s.batch {
				e.forgetLayout()
			}
			if applied {
				s.adoptLayout()
			}

			return
		}
		if !applied {
			return
		}
		for _, e := range s.batch {
			e.commitLayout()
		}
		s.stats.Relayouts++
		s.adoptLayout()
		again := false
		for _, e := range s.batch {
			again = e.calibrate() || again
		}
		if !again {
			return
		}
	}
}

// adoptLayout binds the set to the display its own relayout produced.
func (s *SpringSet) adoptLayout() {
	s.d, s.gen = s.host.Display(), s.host.Generation()
	s.ownGen = s.gen
	s.rebind(true)
}

// layoutBatch fills s.batch and s.requests with the elements one relayout must
// carry, and reports whether any of them has a size that moved. It reports false
// when nothing moved, and then clears the pending sizes: there is nothing to send.
func (s *SpringSet) layoutBatch() bool {
	s.batch, s.requests = s.batch[:0], s.requests[:0]
	moved := false
	for _, id := range s.order {
		e := s.elems[id]
		if e == nil {
			continue
		}
		var overrides []motion.LayoutOverride
		switch {
		case e.layoutDirty():
			var changed bool
			overrides, changed = e.overrides()
			moved = moved || changed
			if !changed {
				e.clearLayoutDirty()
				if !e.layoutHeld() {
					continue
				}
			}
		case e.layoutHeld():
			overrides, _ = e.overrides()
		default:
			continue
		}
		s.batch = append(s.batch, e)
		s.requests = append(s.requests, motion.LayoutRequest{ElementID: e.id, Overrides: overrides})
	}
	if !moved {
		s.batch, s.requests = s.batch[:0], s.requests[:0]
	}

	return moved
}

// overrides builds the one relayout request for e: every layout channel in use
// at its current size, because the engine does not keep an override between
// calls. changed is false when none of them moved by more than layoutEpsilon.
func (e *springElem) overrides() (request []motion.LayoutOverride, changed bool) {
	e.request = e.request[:0]
	for i := range e.lay {
		ch := layoutChannel(i)
		if !e.used[ch] {
			continue
		}
		d := &e.lay[i]
		d.next = max(d.base+e.ch[ch].Value()-d.chrome, 0)
		if !d.set || math.Abs(d.next-d.applied) >= layoutEpsilon {
			changed = true
		}
		e.request = append(e.request, motion.LayoutOverride{
			Property: layoutProp(i),
			Value:    strconv.FormatFloat(d.next, 'f', 3, 64) + "px",
		})
	}

	return e.request, changed
}

// commitLayout records the sizes the page just applied.
func (e *springElem) commitLayout() {
	for i := range e.lay {
		if d := &e.lay[i]; e.used[layoutChannel(i)] {
			d.applied, d.set, d.dirty = d.next, true, false
		}
	}
}

// clearLayoutDirty drops the pending size of every layout channel in use.
func (e *springElem) clearLayoutDirty() {
	for i := range e.lay {
		e.lay[i].dirty = false
	}
}

// layoutHeld reports whether the page holds a size this element's layout springs
// applied. The engine keeps no override between calls, so every later relayout
// must send it again or the element goes back to its declared size.
func (e *springElem) layoutHeld() bool {
	for i := range e.lay {
		if e.used[layoutChannel(i)] && e.lay[i].set {
			return true
		}
	}

	return false
}

// forgetLayout says the page may no longer hold what was applied, after a
// relayout that failed part way: the next target sends every size again.
func (e *springElem) forgetLayout() {
	for i := range e.lay {
		e.lay[i].dirty, e.lay[i].set = false, false
	}
}

// calibrate measures padding and border once per layout. The override sets the
// CSS size, which a content-box element draws inside its padding and border, but
// the box the page reports, and so the base, is the border box. The first
// relayout sends the border-box size; whatever the page measured beyond it is
// the difference, and calibrate takes it as the chrome of that dimension. It
// reports true when a chrome changed, so the caller applies the corrected size
// before anything is painted. A box that comes out smaller than asked, from a
// flex shrink or a max-width, reads as no chrome.
func (e *springElem) calibrate() (again bool) {
	for i := range e.lay {
		d := &e.lay[i]
		if !e.used[layoutChannel(i)] || d.calibrated {
			continue
		}
		d.calibrated = true
		chrome := max(d.box-d.applied, 0)
		if math.Abs(chrome-d.chrome) >= layoutEpsilon {
			d.chrome, d.dirty = chrome, true
			again = true
		}
	}

	return again
}
