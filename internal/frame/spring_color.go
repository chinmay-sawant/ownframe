package frame

import (
	"image"
	"math"
	"time"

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

// lerp is the tint a fraction u of the way from a to b.
func (a tint) lerp(b tint, u float64) tint {
	return tint{a.r + (b.r-a.r)*u, a.g + (b.g-a.g)*u, a.b + (b.b-a.b)*u}
}

// colorTint is the tint of one color family. A family mixes toward one color
// at a time, but retargeting to another color while the mix is away from 0
// must not change the painted color at once. The tint in force is therefore
// not a constant: it is from blended toward to by blend, a spring of its own
// that runs 0 to 1 when the tint changes. At blend 0 the painted color is
// exactly what it was before the retarget, and the mix spring is untouched, so
// it keeps its velocity. The painted color is
//
//	declared + (from + (to - from)*blend - declared) * mix
//
// which is one spring per family and no per-op state beyond the declared
// colors a family already holds. The other ways to avoid the jump need more:
// re-expressing the painted color as a mix toward the new tint has no solution
// when the painted color is off the line from the declared color to the new
// tint, and restarting the mix from the painted color would lose the declared
// color a restore must return to.
type colorTint struct {
	from, to tint
	blend    motion.Spring
}

// now is the tint in force. The blend is clamped so an overshooting blend
// spring never extrapolates past either color.
func (c *colorTint) now() tint {
	return c.from.lerp(c.to, clamp01(c.blend.Value()))
}

// retint makes to the tint the family mixes toward. mix is the current value
// of the family's mix spring. Near 0 the tint is not visible, so it is set at
// once; otherwise the tint in force becomes from and the blend restarts.
func (c *colorTint) retint(to tint, mix float64, reduced bool) {
	if to == c.to && c.blend.Settled() {
		return
	}
	if reduced || math.Abs(mix) < invisibleMix {
		c.from, c.to = to, to
		c.blend.Snap(1)

		return
	}
	c.from, c.to = c.now(), to
	c.blend.Snap(0)
	c.blend.SetTarget(1)
}

// invisibleMix is the mix below which a color change is not visible, about a
// thousandth of the way to the tint.
const invisibleMix = 1e-3

// colorOps is the retained ops of one color family of one element, with the
// declared color of each and what the set last wrote there. A relayout hands
// back unchanged ops that still carry the written color, so a rebind compares
// against written to tell a carried mix from fresh paint.
//
// fill marks the ops of the text ink family that paint their glyphs with a
// gradient or an image (Op.TextFillImage). That paint is a rasterized image the
// engine laid out, with no color to mix, so a family mix reaches it as a host
// tint on the op (Op.SetTextFillTint): the replay mixes the image toward the
// tint as it draws. The flat color of such an op still mixes like any other, as
// it is what the run falls back to when the image does not decode. fill is nil
// for the other families.
type colorOps struct {
	ops           []*page.DisplayOp
	base, written [][3]float64
	fill          []bool
}

// ColorTo mixes the element's own fill, text ink or border (ch is
// SpringBackground, SpringColor or SpringBorder) toward the color r, g, b,
// each 0..1. The spring runs the mix from the declared color to the tint, so a
// retarget keeps its velocity. Retargeting to a different tint while the mix is
// away from 0 blends from the tint in force to the new one, so the painted
// color does not jump (see colorTint). It reports false when the element is
// not found, paints no operation of that family, or a value is not finite.
func (s *SpringSet) ColorTo(id string, ch Channel, r, g, b float64) bool {
	k, ok := ch.colorKind()
	if !ok || !finite(r, g, b) {
		return false
	}
	e := s.element(id)
	if e == nil || !s.claim(e, ch) {
		return false
	}
	e.tint[k].retint(tint{clamp01(r), clamp01(g), clamp01(b)}, e.ch[ch].Value(), s.reduced)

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
	if k, ok := ch.colorKind(); ok {
		// Settled at 1, so the first tint set on it lands at once.
		e.tint[k].blend = motion.NewSpring(ch.config(e.cfg), 1)
	}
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
	if colorFamily(k) == motion.KindInk {
		c.fill = make([]bool, 0, len(idxs))
	}
	for j, i := range idxs {
		op := &d.Ops[i]
		b := [3]float64{op.R, op.G, op.B}
		if carried && nearColor(b, prev.written[j]) {
			b = prev.base[j]
		}
		c.ops, c.base = append(c.ops, op), append(c.base, b)
		if c.fill != nil {
			_, gradient := op.TextFillImage()
			c.fill = append(c.fill, gradient)
		}
	}
	// written stays as the last write put it until the next write, so a second
	// rebind before then still tells a carried mix from fresh paint.
	c.written = prev.written
	e.colors[k] = c

	return true
}

// writeColors mixes each used color family toward its tint and returns the
// damage box. The mix may overshoot, so each component is clamped to 0..1. A
// gradient or image text run also gets the mix as a fill tint, clamped to 0..1
// as well, so at mix 0 it paints its gradient as laid out again.
func (e *springElem) writeColors(d *page.Display) image.Rectangle {
	var dmg image.Rectangle
	for k := range e.colors {
		ch := colorChannel(k)
		if !e.used[ch] {
			continue
		}
		t, to := e.ch[ch].Value(), e.tint[k].now()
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
			if c.fill != nil && c.fill[i] {
				op.SetTextFillTint(to.r, to.g, to.b, clamp01(t))
			}
			c.written = append(c.written, m)
			dmg = dmg.Union(OpBox(d, op))
		}
	}

	return dmg
}

// stepBlends advances the tint blend of every used color family by dt and
// reports whether any was moving.
func (e *springElem) stepBlends(dt time.Duration) bool {
	moved := false
	for k := range e.tint {
		if e.used[colorChannel(k)] && !e.tint[k].blend.Settled() {
			e.tint[k].blend.Step(dt)
			moved = true
		}
	}

	return moved
}

// blending reports whether any used color family is still blending tints.
func (e *springElem) blending() bool {
	for k := range e.tint {
		if e.used[colorChannel(k)] && !e.tint[k].blend.Settled() {
			return true
		}
	}

	return false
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
