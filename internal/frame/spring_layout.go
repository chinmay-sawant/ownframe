package frame

import (
	"context"
	"math"
	"strconv"

	"github.com/chinmay-sawant/ownframe/internal/motion"
	"github.com/chinmay-sawant/ownframe/internal/page"
)

// The layout dimensions a spring can drive. Width and height are sizes of the
// border box and come first. The four sides of margin and then of padding follow
// in CSS order: top, right, bottom, left.
const (
	dimWidth = iota
	dimHeight
	dimMargin
	dimPadding = dimMargin + sides
	layoutDims = dimPadding + sides

	// sizeDims is the number of leading dimensions that are sizes.
	sizeDims = dimMargin
	// sides is the number of sides of a margin or a padding.
	sides = 4
)

// layoutEpsilon is the size change, in CSS pixels, below which a layout spring
// does not ask for another relayout. It is also the smallest padding and border
// difference the set will correct for.
const layoutEpsilon = 0.01

// couplingMin is the padding change, in CSS pixels, that is large enough to
// tell whether padding moves the border box. A smaller change is lost in the
// measurement noise.
const couplingMin = 0.5

// layoutChannel is the channel that drives layout dimension i.
func layoutChannel(i int) Channel {
	return [layoutDims]Channel{
		SpringWidth, SpringHeight,
		SpringMarginTop, SpringMarginRight, SpringMarginBottom, SpringMarginLeft,
		SpringPaddingTop, SpringPaddingRight, SpringPaddingBottom, SpringPaddingLeft,
	}[i]
}

// layoutProp is the CSS property layout dimension i overrides.
func layoutProp(i int) string {
	return [layoutDims]string{
		"width", "height",
		"margin-top", "margin-right", "margin-bottom", "margin-left",
		"padding-top", "padding-right", "padding-bottom", "padding-left",
	}[i]
}

// layoutDim reports which layout dimension a channel drives.
func (c Channel) layoutDim() (int, bool) {
	switch {
	case c == SpringWidth:
		return dimWidth, true
	case c == SpringHeight:
		return dimHeight, true
	case c >= SpringMarginTop && c <= SpringPaddingLeft:
		return dimMargin + int(c-SpringMarginTop), true
	}

	return 0, false
}

// layoutValue is the value of layout dimension i in a box: its border-box size,
// or one side of its computed margin or padding, in CSS pixels.
func layoutValue(b *page.Box, i int) float64 {
	switch {
	case i == dimWidth:
		return b.W
	case i == dimHeight:
		return b.H
	case i < dimPadding:
		return b.Margin[i-dimMargin]
	}

	return b.Padding[i-dimPadding]
}

// layoutDim is the layout state of one dimension of one element. For a margin or
// padding side the value is that side's computed size; for width and height it
// is the border-box size.
type layoutDim struct {
	// box is the dimension's value in CSS pixels in the bound display. base is
	// that value before any spring touched it, the origin a delta is measured
	// from.
	box, base float64
	// chrome is the padding and border the box adds to a content-box CSS size:
	// the engine's override sets the content size, but box and base are the
	// border box. It is learned from the first relayout, see calibrate. It is
	// kept only for width and height.
	chrome float64
	// chromePad is the padding along this axis, in CSS pixels, that chrome was
	// measured at, and chromeSent the chrome the last request assumed. measured
	// says chrome and chromePad come from a measurement, not the starting guess.
	// padFlat says padding does not move the border box, which is how a
	// border-box element behaves; the default is a content-box element, where a
	// padding change moves the border box by the same amount.
	chromePad, chromeSent float64
	measured, padFlat     bool
	// applied is the CSS value last handed to the page and next the one being
	// handed. set says applied is valid, dirty asks the next step to apply the
	// current value, and calibrated says chrome was measured since the last time
	// the element was laid out from outside.
	applied, next float64
	set, dirty    bool
	calibrated    bool
}

// SpringLayoutHost is the optional page surface layout channels need.
// *page.Page satisfies it. A host without it leaves layout springs unapplied.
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
// at its current value, because the engine does not keep an override between
// calls. changed is false when none of them moved by more than layoutEpsilon.
//
// A margin side is its base plus its delta and may go negative. A padding side is
// the same, held at zero or above. A size is the border-box target minus the
// chrome the element is expected to have at the padding this request sets, so a
// padding spring never moves a border box a size spring holds.
func (e *springElem) overrides() (request []motion.LayoutOverride, changed bool) {
	e.request = e.request[:0]
	for i := sizeDims; i < layoutDims; i++ {
		if ch := layoutChannel(i); e.used[ch] {
			d := &e.lay[i]
			d.next = d.base + e.ch[ch].Value()
			if i >= dimPadding {
				d.next = max(d.next, 0)
			}
		}
	}
	for i := range e.lay {
		ch := layoutChannel(i)
		if !e.used[ch] {
			continue
		}
		d := &e.lay[i]
		if i < sizeDims {
			d.chromeSent = d.chrome + d.coupling()*(e.padding(i, true)-d.chromePad)
			d.next = max(d.base+e.ch[ch].Value()-d.chromeSent, 0)
		}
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

// calibrate measures padding and border. The override sets the CSS size, which a
// content-box element draws inside its padding and border, but the box the page
// reports, and so the base, is the border box. The first relayout sends the
// border-box size; whatever the page measured beyond it is the difference, and
// calibrate takes it as the chrome of that dimension, with the padding along the
// axis it was measured at. It reports true when the chrome the request assumed was
// wrong, so the caller applies the corrected size before anything is painted.
//
// It measures once per layout, and again whenever the padding along the axis has
// moved since, so a padding spring under a size spring keeps the border box on its
// size. A padding move also shows whether the chrome moved with it, which is
// whether the element is content-box or border-box; calibrate records that, and
// from then on the request predicts the chrome and one relayout a frame is enough.
// A box that comes out smaller than asked, from a flex shrink or a max-width,
// reads as no chrome.
func (e *springElem) calibrate() (again bool) {
	for i := range sizeDims {
		d := &e.lay[i]
		if !e.used[layoutChannel(i)] {
			continue
		}
		pad := e.padding(i, false)
		if d.calibrated && math.Abs(pad-d.chromePad) < layoutEpsilon {
			continue
		}
		d.calibrated = true
		chrome := max(d.box-d.applied, 0)
		d.learnCoupling(chrome, pad)
		wrong := math.Abs(chrome-d.chromeSent) >= layoutEpsilon
		d.chrome, d.chromePad, d.measured = chrome, pad, true
		if wrong {
			d.dirty = true
			again = true
		}
	}

	return again
}

// learnCoupling decides from a measurement whether padding moves the border box.
// With an earlier measurement it compares how the chrome changed with the padding.
// Without one it reads the first box alone: padding and no chrome is a border-box
// element, chrome is a content-box one, and neither says nothing, so the
// content-box default stands until padding moves.
func (d *layoutDim) learnCoupling(chrome, pad float64) {
	if d.measured {
		if dp := pad - d.chromePad; math.Abs(dp) >= couplingMin {
			d.padFlat = (chrome-d.chrome)/dp < couplingHalf
		}

		return
	}
	switch {
	case chrome >= layoutEpsilon:
		d.padFlat = false
	case pad >= couplingMin:
		d.padFlat = true
	}
}

// coupling is how far one pixel of padding moves the border box: 1 for a
// content-box element, 0 for a border-box one.
func (d *layoutDim) coupling() float64 {
	if d.padFlat {
		return 0
	}

	return 1
}

// The sides of a margin or a padding, in CSS order.
const (
	sideTop = iota
	sideRight
	sideBottom
	sideLeft
)

// couplingHalf separates a padding that moves the border box (ratio near 1) from
// one that does not (ratio near 0).
const couplingHalf = 0.5

// padding is the padding along the axis of size dimension i, in CSS pixels: the
// two sides it runs across. With next it is the padding the pending request sets,
// taking a spring's next value on each side that has one; without it, the padding
// the bound display shows.
func (e *springElem) padding(i int, next bool) float64 {
	first, second := dimPadding+sideTop, dimPadding+sideBottom
	if i == dimWidth {
		first, second = dimPadding+sideLeft, dimPadding+sideRight
	}
	sum := 0.0
	for _, side := range [2]int{first, second} {
		if next && e.used[layoutChannel(side)] {
			sum += e.lay[side].next
		} else {
			sum += e.lay[side].box
		}
	}

	return sum
}

// startChrome sets the starting guess for the chrome of a new element: none, at
// the padding it has now.
func (e *springElem) startChrome() {
	for i := range sizeDims {
		e.lay[i].chromePad = e.padding(i, false)
	}
}
