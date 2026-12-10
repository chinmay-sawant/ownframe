package frame

import (
	"image"
	"math"

	"github.com/chinmay-sawant/ownframe/internal/motion"
	"github.com/chinmay-sawant/ownframe/internal/page"
)

// colorKinds is the number of color families a spring can mix: the element's
// own fill, its text ink, and its border and outline.
const colorKinds = 3

// colorFamily is the set of operations color family k recolors. They are the
// same sets a CSS color transition writes, so a spring and a transition agree
// on what "the background of this element" means.
func colorFamily(k int) motion.Kind {
	return [colorKinds]motion.Kind{motion.KindFill, motion.KindInk, motion.KindStroke}[k]
}

// colorChannel is the channel that mixes color family k.
func colorChannel(k int) Channel {
	return [colorKinds]Channel{SpringBackground, SpringColor, SpringBorder}[k]
}

// colorKind reports which color family a channel mixes.
func (c Channel) colorKind() (int, bool) {
	if c < SpringBackground || c > SpringBorder {
		return 0, false
	}

	return int(c - SpringBackground), true
}

// tint is the color a family mixes toward, as 0..1 red, green and blue. Alpha
// is not mixed: an op keeps its own alpha.
type tint struct{ r, g, b float64 }

// colorOps is the retained ops of one color family of one element, with the
// declared color of each and what the set last wrote there. A relayout hands
// back unchanged ops that still carry the written color, so a rebind compares
// against written to tell a carried mix from fresh paint.
type colorOps struct {
	ops           []*page.DisplayOp
	base, written [][3]float64
}

// ColorTo mixes the element's own fill, text ink or border (ch is
// SpringBackground, SpringColor or SpringBorder) toward the color r, g, b,
// each 0..1. The spring runs the mix from the declared color to the tint, so a
// retarget keeps its velocity. Retargeting to a different tint while the mix is
// away from 0 changes the tint at once, not through a blend. It reports false
// when the element is not found, paints no operation of that family, or a value
// is not finite.
func (s *SpringSet) ColorTo(id string, ch Channel, r, g, b float64) bool {
	k, ok := ch.colorKind()
	if !ok || !finite(r, g, b) {
		return false
	}
	e := s.element(id)
	if e == nil || !s.claim(e, ch) {
		return false
	}
	e.tint[k] = tint{clamp01(r), clamp01(g), clamp01(b)}

	return s.Target(id, ch, 1)
}

// Uses reports whether a spring is running or parked on channel ch of id.
func (s *SpringSet) Uses(id string, ch Channel) bool {
	e := s.elems[id]

	return e != nil && ch < channelCount && e.used[ch]
}

// claim starts a spring on channel ch of e at its rest value. A color channel
// first binds the ops of its family and fails when the element paints none.
// A failed claim on an element nothing else uses releases it again.
func (s *SpringSet) claim(e *springElem, ch Channel) bool {
	if e.used[ch] {
		return true
	}
	if k, ok := ch.colorKind(); ok && !s.bindColor(e, k) {
		s.releaseIfUnused(e)

		return false
	}
	e.ch[ch] = motion.NewSpring(ch.config(e.cfg), ch.Rest())
	e.used[ch] = true

	return true
}

// releaseIfUnused forgets an element no channel has claimed.
func (s *SpringSet) releaseIfUnused(e *springElem) {
	for _, u := range e.used {
		if u {
			return
		}
	}
	s.Cancel(e.id)
}

// bindColor resolves the ops of color family k in the bound display. It
// reports false when the element paints none.
func (s *SpringSet) bindColor(e *springElem, k int) bool {
	d := s.d
	var idxs []int
	if d != nil && e.idx >= 0 && e.idx < len(d.Boxes) {
		idxs = motion.Select(d, d.Boxes[e.idx], e.idx, colorFamily(k))
	}
	if len(idxs) == 0 {
		// Drop ops that point into a display that is gone.
		e.colors[k] = colorOps{}

		return false
	}
	prev := e.colors[k]
	carried := len(prev.written) == len(idxs) && len(prev.base) == len(idxs)
	c := colorOps{
		ops:  make([]*page.DisplayOp, 0, len(idxs)),
		base: make([][3]float64, 0, len(idxs)),
	}
	for j, i := range idxs {
		op := &d.Ops[i]
		b := [3]float64{op.R, op.G, op.B}
		if carried && nearColor(b, prev.written[j]) {
			b = prev.base[j]
		}
		c.ops, c.base = append(c.ops, op), append(c.base, b)
	}
	// written stays as the last write put it until the next write, so a second
	// rebind before then still tells a carried mix from fresh paint.
	c.written = prev.written
	e.colors[k] = c

	return true
}

// writeColors mixes each used color family toward its tint and returns the
// damage box. The mix may overshoot, so each component is clamped to 0..1.
func (e *springElem) writeColors(d *page.Display) image.Rectangle {
	var dmg image.Rectangle
	for k := range e.colors {
		ch := colorChannel(k)
		if !e.used[ch] {
			continue
		}
		t, to := e.ch[ch].Value(), e.tint[k]
		c := &e.colors[k]
		c.written = c.written[:0]
		for i, op := range c.ops {
			b := c.base[i]
			m := [3]float64{
				clamp01(b[0] + (to.r-b[0])*t),
				clamp01(b[1] + (to.g-b[1])*t),
				clamp01(b[2] + (to.b-b[2])*t),
			}
			op.R, op.G, op.B = m[0], m[1], m[2]
			c.written = append(c.written, m)
			dmg = dmg.Union(OpBox(d, op))
		}
	}

	return dmg
}

func clamp01(v float64) float64 { return max(0, min(1, v)) }

func finite(vs ...float64) bool {
	for _, v := range vs {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}

	return true
}

// nearColor reports whether two colors agree to within float noise.
func nearColor(a, b [3]float64) bool {
	const tol = 1e-9

	return math.Abs(a[0]-b[0]) <= tol && math.Abs(a[1]-b[1]) <= tol && math.Abs(a[2]-b[2]) <= tol
}
