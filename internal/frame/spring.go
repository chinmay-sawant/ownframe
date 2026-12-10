package frame

import (
	"context"
	"image"
	"math"
	"slices"
	"time"

	"github.com/chinmay-sawant/ownframe/internal/motion"
	"github.com/chinmay-sawant/ownframe/internal/page"
	"github.com/chinmay-sawant/ownframe/internal/page/dirty"
)

// Channel names one spring-driven property of an element.
type Channel uint8

// The properties a SpringSet animates. They compose into one baked transform
// and one alpha per retained op, so they never overwrite each other.
const (
	// SpringX and SpringY translate the element, in CSS pixels, from where
	// layout placed it.
	SpringX Channel = iota
	SpringY
	// SpringScale scales the element about the center of its painted box.
	// 1 is full size.
	SpringScale
	// SpringOpacity multiplies the element's own alpha. 1 is unchanged and 0
	// hides it (the engine's zero alpha means "unset", so a hidden element
	// stops just above zero).
	SpringOpacity
	// SpringRotate rotates the element, in degrees clockwise, about the center
	// of its painted box.
	SpringRotate
	// SpringWidth changes the element's CSS width by this many pixels from its
	// laid-out width. Unlike the other channels it is layout, not paint: each
	// frame it moves, the set asks the page for a one-element relayout, so
	// siblings reflow. The host must be a SpringLayoutHost.
	SpringWidth
	// SpringSkewX and SpringSkewY shear the element, in degrees, about the
	// center of its painted box. SpringSkewX leans the top edge sideways and
	// SpringSkewY lifts the right edge. Both are clamped just under 90.
	SpringSkewX
	SpringSkewY
	// SpringBackground, SpringColor and SpringBorder mix the element's own
	// fill, text ink or border and outline toward a tint set with ColorTo.
	// The value is the mix: 0 is the declared color, 1 is the tint. See
	// spring_color.go.
	SpringBackground
	SpringColor
	SpringBorder

	channelCount
)

// Rest is the value of the channel on an untouched element.
func (c Channel) Rest() float64 {
	if c == SpringScale || c == SpringOpacity {
		return 1
	}

	return 0
}

// Rest bands: how close a channel must be to its target, and how slow, to
// stop. Pixels and scale factors share a band that is invisible at either
// unit; opacity steps are coarser than one 8-bit alpha level.
func (c Channel) config(cfg motion.SpringConfig) motion.SpringConfig {
	const (
		pixelDelta = 0.05  // CSS pixels or degrees: far below one device pixel
		pixelSpeed = 0.5   // CSS pixels or degrees per second
		unitDelta  = 0.001 // scale and opacity
		unitSpeed  = 0.01
	)
	if cfg.RestDelta == 0 || cfg.RestSpeed == 0 {
		delta, speed := unitDelta, unitSpeed
		if c == SpringX || c == SpringY || c == SpringRotate || c == SpringWidth ||
			c == SpringSkewX || c == SpringSkewY {
			delta, speed = pixelDelta, pixelSpeed
		}
		if cfg.RestDelta == 0 {
			cfg.RestDelta = delta
		}
		if cfg.RestSpeed == 0 {
			cfg.RestSpeed = speed
		}
	}

	return cfg
}

// SpringHost is the page surface a SpringSet drives. *page.Page satisfies it.
type SpringHost interface {
	Display() *page.Display
	Generation() uint64
	MarkRect(r image.Rectangle)
	WantFrameAt(at time.Time)
}

// SpringLayoutHost is the optional page surface a SpringWidth channel needs.
// *page.Page satisfies it. A host without it leaves width springs unapplied.
type SpringLayoutHost interface {
	// SetElementWidth lays element id out again at px CSS pixels wide. It
	// reports false, with no error, when the page cannot apply it yet and the
	// call should be repeated on the next frame.
	SetElementWidth(ctx context.Context, id string, px float64) (bool, error)
}

// widthEpsilon is the width change, in CSS pixels, below which a width spring
// does not ask for another relayout.
const widthEpsilon = 0.01

// SpringStats counts the work a SpringSet did, for the benchmark and the
// tests. Relayouts stays 0 for the paint channels, which only write retained
// ops; it counts the one-element relayouts a SpringWidth channel caused.
type SpringStats struct {
	// Steps is the number of Step calls that advanced at least one spring.
	Steps int
	// Rebinds is the number of times the set re-resolved element ops after a
	// Redraw or relayout replaced the display list.
	Rebinds int
	// Relayouts is the number of one-element relayouts the set caused, all of
	// them from SpringWidth.
	Relayouts int
}

// SpringSet drives spring motion for elements of one page over their
// retained display ops. Every channel is a motion.Spring, so a retarget in
// flight keeps position and velocity. The set writes only presentation: a
// baked transform and an alpha. Layout, hit-test boxes and the DOM are not
// touched, and no Redraw happens per frame.
//
// A SpringSet belongs to the page loop. Call it from the tick.
type SpringSet struct {
	host  SpringHost
	cfg   motion.SpringConfig
	elems map[string]*springElem
	// order is the stepping order: element ids in first-target order, so a
	// frame's damage and callbacks are deterministic.
	order []string

	d   *page.Display
	gen uint64
	// ownGen is the display generation a width relayout of this set produced.
	// A generation the set did not produce is a Redraw or patch from outside,
	// which lays width back at its declared value.
	ownGen uint64
	// layoutErr is the last width relayout the engine refused.
	layoutErr error

	last    time.Time
	reduced bool
	paused  bool
	settled func(id string)
	stats   SpringStats
}

// springElem is the springs and bound ops of one element id.
type springElem struct {
	id   string
	ch   [channelCount]motion.Spring
	used [channelCount]bool
	cfg  motion.SpringConfig

	// dirty asks the next apply to write this element's pose; pending asks
	// finish to report it once it settles.
	dirty, pending bool

	ops   []*page.DisplayOp
	base  []mat6
	alpha []float64
	// written and writtenAlpha are what the last write put on each op. A width
	// relayout hands back a display whose unchanged ops still carry that pose,
	// so a rebind compares against them to tell a carried pose from fresh paint
	// and keeps the declared base instead of reading the pose back as one.
	written      []mat6
	writtenAlpha []float64
	// cx, cy is the center of the element's painted box in points, the origin
	// scale turns about.
	cx, cy float64
	// idx is the element's box in the bound display. tint and colors are the
	// color mix state, see spring_color.go.
	idx    int
	tint   [colorKinds]tint
	colors [colorKinds]colorOps

	// boxW is the element's laid-out width in CSS pixels in the bound display.
	// baseW is the width before any spring touched it, the origin a SpringWidth
	// delta is measured from. appliedW is the last width handed to the page and
	// widthSet says it is valid. widthDirty asks the next step to apply the
	// current width.
	boxW, baseW, appliedW float64
	widthSet, widthDirty  bool
}

// NewSpringSet returns an empty set over host. cfg is the physics every new
// element starts with; the zero SpringConfig is the default spring.
func NewSpringSet(host SpringHost, cfg motion.SpringConfig) *SpringSet {
	return &SpringSet{host: host, cfg: cfg, elems: make(map[string]*springElem)}
}

// SetReducedMotion makes every spring jump straight to its target: a target
// set while it is on lands at once and no frames are requested. Turning it on
// also settles springs already in flight.
func (s *SpringSet) SetReducedMotion(on bool) {
	s.reduced = on
	if !on {
		return
	}
	for _, id := range s.order {
		if e := s.elems[id]; e != nil {
			for c := range e.ch {
				if e.used[c] {
					e.ch[c].Snap(e.ch[c].Target())
				}
			}
			e.dirty, e.pending = true, true
			if e.used[SpringWidth] {
				e.widthDirty = true
			}
		}
	}
	s.apply()
	s.finish()
	s.wake(time.Time{})
}

// ReducedMotion reports whether springs snap to their targets.
func (s *SpringSet) ReducedMotion() bool { return s.reduced }

// SetPaused stops stepping and frame requests without losing any state.
// Resuming continues from the same position and velocity: the time spent
// paused is not played back, and one oversized dt is bounded by the spring.
func (s *SpringSet) SetPaused(paused bool) {
	if s.paused && !paused {
		s.last = time.Time{}
	}
	s.paused = paused
}

// Paused reports whether stepping is suspended.
func (s *SpringSet) Paused() bool { return s.paused }

// OnSettled registers fn to run once an element's springs have all come to
// rest. fn runs inside Step after the final pose is written. nil removes it.
func (s *SpringSet) OnSettled(fn func(id string)) { s.settled = fn }

// LayoutError is the last error the page returned for a width relayout, or nil.
// A width the engine refuses is dropped, not retried, until the next target.
func (s *SpringSet) LayoutError() error { return s.layoutErr }

// Stats returns the counters since the set was created.
func (s *SpringSet) Stats() SpringStats { return s.stats }

// Active reports whether any element still has a moving spring. The tick uses
// it to know whether the page needs another frame.
func (s *SpringSet) Active() bool {
	if s.paused {
		return false
	}
	for _, e := range s.elems {
		if e.widthDirty && e.used[SpringWidth] {
			return true
		}
		if !s.reduced && e.moving() {
			return true
		}
	}

	return false
}

// Tracked is the number of elements the set still holds. An element that has
// settled at its rest pose is released, so this counts moving elements and
// elements parked away from rest.
func (s *SpringSet) Tracked() int { return len(s.elems) }

// Target moves one channel of element id toward value. The spring keeps its
// current position and velocity, so retargeting a moving element bends the
// motion instead of snapping it. It reports false when the page has no
// display list or no element with that id painted anything, and then changes
// nothing. A NaN or infinite value is ignored.
func (s *SpringSet) Target(id string, ch Channel, value float64) bool {
	if ch >= channelCount {
		return false
	}
	e := s.element(id)
	if e == nil {
		return false
	}
	if !s.claim(e, ch) {
		return false
	}
	if s.reduced {
		e.ch[ch].Snap(value)
	} else {
		e.ch[ch].SetTarget(value)
	}
	e.dirty, e.pending = true, true
	if ch == SpringWidth {
		e.widthDirty = true
		s.layoutErr = nil
	}
	s.apply()
	s.finish()
	s.wake(time.Time{})

	return true
}

// Jump places one channel at value at once, with no motion and no velocity:
// the way to start an element in its hidden or offset pose before the first
// frame. A spring toward another target on the same channel is cancelled. It
// reports false when the element is not found or value is not finite.
func (s *SpringSet) Jump(id string, ch Channel, value float64) bool {
	if ch >= channelCount || math.IsNaN(value) || math.IsInf(value, 0) {
		return false
	}
	e := s.element(id)
	if e == nil {
		return false
	}
	if !s.claim(e, ch) {
		return false
	}
	e.ch[ch].Snap(value)
	e.dirty = true
	if ch == SpringWidth {
		e.widthDirty = true
	}
	s.apply()
	if !e.moving() && e.atRest() {
		s.Cancel(id)
	}
	s.wake(time.Time{})

	return true
}

// Configure sets the physics of element id from now on. Position and velocity
// carry over. It reports false when the element is not found.
func (s *SpringSet) Configure(id string, cfg motion.SpringConfig) bool {
	e := s.element(id)
	if e == nil {
		return false
	}
	e.cfg = cfg
	for c := range e.ch {
		if e.used[c] {
			e.ch[c].SetConfig(Channel(c).config(cfg))
		}
	}

	return true
}

// Value returns the current value of a channel, or its rest value when the
// element is not tracked.
func (s *SpringSet) Value(id string, ch Channel) float64 {
	if e := s.elems[id]; e != nil && ch < channelCount && e.used[ch] {
		return e.ch[ch].Value()
	}
	if ch < channelCount {
		return ch.Rest()
	}

	return 0
}

// Velocity returns the current velocity of a channel, or 0 when untracked.
func (s *SpringSet) Velocity(id string, ch Channel) float64 {
	if e := s.elems[id]; e != nil && ch < channelCount && e.used[ch] {
		return e.ch[ch].Velocity()
	}

	return 0
}

// Cancel stops stepping element id and forgets it. The element stays in its
// current pose until the next Redraw, which paints it at its laid-out place.
func (s *SpringSet) Cancel(id string) {
	if _, ok := s.elems[id]; !ok {
		return
	}
	delete(s.elems, id)
	for i, v := range s.order {
		if v == id {
			s.order = append(s.order[:i], s.order[i+1:]...)
			break
		}
	}
}

// Step advances every moving spring to now, writes the new poses into the
// retained ops, marks the changed boxes dirty, and asks the host for another
// frame while any spring still moves. It does nothing while paused or when no
// spring is moving. It allocates nothing in steady state.
func (s *SpringSet) Step(now time.Time) { s.StepContext(context.Background(), now) }

// StepContext is Step with the context a width relayout runs under. The page
// tick passes its own.
func (s *SpringSet) StepContext(ctx context.Context, now time.Time) {
	if s.paused || len(s.elems) == 0 {
		return
	}
	s.sync()
	var dt time.Duration
	if !s.last.IsZero() {
		dt = now.Sub(s.last)
	}
	s.last = now
	moved := false
	for _, id := range s.order {
		e := s.elems[id]
		for c := range e.ch {
			if e.used[c] && !e.ch[c].Settled() {
				e.ch[c].Step(dt)
				e.dirty = true
				moved = true
				if Channel(c) == SpringWidth {
					e.widthDirty = true
				}
			}
		}
	}
	if !moved && !s.layoutPending() {
		s.last = time.Time{}
		return
	}
	if moved {
		s.stats.Steps++
	}
	s.applyLayout(ctx)
	s.apply()
	s.finish()
	if !s.Active() {
		// Idle: the next motion starts with a zero dt, not the idle gap.
		s.last = time.Time{}
	}
	s.wake(now)
}

// layoutPending reports whether a width channel still has a width to apply.
func (s *SpringSet) layoutPending() bool {
	for _, e := range s.elems {
		if e.widthDirty && e.used[SpringWidth] {
			return true
		}
	}

	return false
}

// applyLayout hands each dirty width to the page as a one-element relayout.
// The relayout replaces the display, so on success the set rebinds every
// element to the new one before any pose is written. A width the page cannot
// apply yet stays dirty and is retried on the next frame.
func (s *SpringSet) applyLayout(ctx context.Context) {
	lh, ok := s.host.(SpringLayoutHost)
	if !ok {
		return
	}
	for _, id := range slices.Clone(s.order) {
		e := s.elems[id]
		if e == nil || !e.used[SpringWidth] || !e.widthDirty {
			continue
		}
		w := max(e.baseW+e.ch[SpringWidth].Value(), 0)
		if e.widthSet && math.Abs(w-e.appliedW) < widthEpsilon {
			e.widthDirty = false

			continue
		}
		applied, err := lh.SetElementWidth(ctx, id, w)
		if err != nil {
			// The engine refused this element, for example because it sits
			// inside an out-of-flow box. Retrying every frame cannot help, so
			// the width stays where layout put it until the next target.
			s.layoutErr = err
			e.widthDirty = false

			continue
		}
		if !applied {
			continue
		}
		e.appliedW, e.widthSet, e.widthDirty = w, true, false
		s.stats.Relayouts++
		s.d, s.gen = s.host.Display(), s.host.Generation()
		s.ownGen = s.gen
		s.rebind(true)
	}
}

// wake asks the host for the next frame while any spring moves. A zero now
// reads the clock only when a request is needed.
func (s *SpringSet) wake(now time.Time) {
	if !s.Active() {
		return
	}
	if now.IsZero() {
		now = time.Now()
	}
	s.host.WantFrameAt(now)
}

func (e *springElem) moving() bool {
	if e.widthDirty && e.used[SpringWidth] {
		return true
	}
	for c := range e.ch {
		if e.used[c] && !e.ch[c].Settled() {
			return true
		}
	}

	return false
}

// atRest reports whether every used channel sits on its rest value, settled.
func (e *springElem) atRest() bool {
	for c := range e.ch {
		if e.used[c] && (!e.ch[c].Settled() || e.ch[c].Value() != Channel(c).Rest()) {
			return false
		}
	}

	return true
}

// finish reports elements that just settled and releases the ones parked at
// rest, so a finished animation holds no state.
func (s *SpringSet) finish() {
	var done []string
	for _, id := range s.order {
		if e := s.elems[id]; e != nil && e.pending && !e.moving() {
			e.pending = false
			done = append(done, id)
		}
	}
	for _, id := range done {
		if e := s.elems[id]; e != nil && e.atRest() {
			s.Cancel(id)
		}
		if s.settled != nil {
			s.settled(id)
		}
	}
}

// element returns the tracked element for id, binding it to the display when
// it is new. nil means the page has no display or the id painted nothing.
func (s *SpringSet) element(id string) *springElem {
	s.sync()
	if e := s.elems[id]; e != nil {
		return e
	}
	if s.d == nil {
		return nil
	}
	e := &springElem{id: id, cfg: s.cfg}
	if !s.bind(e) {
		return nil
	}
	e.baseW = e.boxW
	s.elems[id] = e
	s.order = append(s.order, id)

	return e
}

// sync follows the page: when a Redraw or relayout replaced the display list,
// it re-resolves every element against the new ops and re-applies the current
// poses, so a settled pose survives a redraw. Elements that no longer paint
// are released.
func (s *SpringSet) sync() {
	d, gen := s.host.Display(), s.host.Generation()
	if d == s.d && gen == s.gen {
		return
	}
	s.d, s.gen = d, gen
	if len(s.elems) == 0 {
		return
	}
	s.rebind(s.ownGen != 0 && gen == s.ownGen)
	s.apply()
}

// rebind re-resolves every element against the bound display and marks every
// pose to be written again. own says the display is the one this set's own
// width relayout produced, so each element's base width is still known. A
// display from anywhere else is laid out at the declared widths, so the base
// is read again and any width spring owes a new relayout.
func (s *SpringSet) rebind(own bool) {
	s.stats.Rebinds++
	var gone []string
	for _, id := range s.order {
		e := s.elems[id]
		if e == nil || !s.bind(e) {
			gone = append(gone, id)

			continue
		}
		if !own {
			e.baseW = e.boxW
			e.widthSet = false
			e.widthDirty = e.used[SpringWidth]
		}
	}
	for _, id := range gone {
		s.Cancel(id)
	}
	for _, id := range s.order {
		s.elems[id].dirty = true
	}
}

// bind resolves the retained ops of e in the current display. It reports
// false when the display is missing or the element painted nothing.
func (s *SpringSet) bind(e *springElem) bool {
	d := s.d
	if d == nil {
		return false
	}
	idx := -1
	for i := range d.Boxes {
		if d.Boxes[i].ID == e.id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return false
	}
	e.boxW = d.Boxes[idx].W
	e.idx = idx
	ops := motion.NewIndex(d).Select(d.Boxes[idx], idx, motion.KindSubtree)
	if len(ops) == 0 {
		return false
	}
	carried := len(e.written) == len(ops) && len(e.base) == len(ops)
	prevBase, prevAlpha := e.base, e.alpha
	e.ops, e.base, e.alpha = e.ops[:0], make([]mat6, 0, len(ops)), make([]float64, 0, len(ops))
	var x0, y0, x1, y1 float64
	first := true
	for k, i := range ops {
		op := &d.Ops[i]
		b, a := baseOf(op), op.Alpha
		if carried {
			if nearMat(b, e.written[k]) {
				b = prevBase[k]
			}
			if a == e.writtenAlpha[k] {
				a = prevAlpha[k]
			}
		}
		e.ops = append(e.ops, op)
		e.base = append(e.base, b)
		e.alpha = append(e.alpha, a)
		ox0, oy0, ox1, oy1 := dirty.LocalPaintBox(op)
		if ox1 <= ox0 || oy1 <= oy0 {
			continue
		}
		if first {
			x0, y0, x1, y1, first = ox0, oy0, ox1, oy1, false
			continue
		}
		x0, y0 = min(x0, ox0), min(y0, oy0)
		x1, y1 = max(x1, ox1), max(y1, oy1)
	}
	e.cx, e.cy = (x0+x1)/halfDivisor, (y0+y1)/halfDivisor
	for k := range e.colors {
		if e.used[colorChannel(k)] {
			s.bindColor(e, k)
		}
	}

	return true
}

// apply writes the pose of every element that moved or was retargeted, and
// marks the union of the old and new boxes dirty.
func (s *SpringSet) apply() {
	d := s.d
	if d == nil {
		return
	}
	var dmg image.Rectangle
	for _, id := range s.order {
		e := s.elems[id]
		if e == nil || !e.dirty {
			continue
		}
		e.dirty = false
		dmg = dmg.Union(e.write(d))
	}
	if !dmg.Empty() {
		s.host.MarkRect(dmg)
	}
}

// write applies the element's channels to its ops: translate, then rotate,
// scale and skew about the painted center, outside the op's own baked transform, and the
// opacity factor on the op's own alpha. It returns the damage box.
func (e *springElem) write(d *page.Display) image.Rectangle {
	dx, dy, scale, opacity, deg, skewX, skewY := 0.0, 0.0, 1.0, 1.0, 0.0, 0.0, 0.0
	if e.used[SpringX] {
		dx = e.ch[SpringX].Value()
	}
	if e.used[SpringY] {
		dy = e.ch[SpringY].Value()
	}
	if e.used[SpringScale] {
		scale = e.ch[SpringScale].Value()
	}
	if e.used[SpringOpacity] {
		opacity = e.ch[SpringOpacity].Value()
	}
	if e.used[SpringRotate] {
		deg = e.ch[SpringRotate].Value()
	}
	if e.used[SpringSkewX] {
		skewX = e.ch[SpringSkewX].Value()
	}
	if e.used[SpringSkewY] {
		skewY = e.ch[SpringSkewY].Value()
	}
	pose := translateBy(dx*d.PointsPerPixel, dy*d.PointsPerPixel).
		mul(rotateAbout(deg, e.cx, e.cy)).
		mul(scaleAbout(scale, e.cx, e.cy)).
		mul(skewAbout(skewX, skewY, e.cx, e.cy))

	e.written, e.writtenAlpha = slices.Grow(e.written[:0], len(e.ops)), slices.Grow(e.writtenAlpha[:0], len(e.ops))
	var dmg image.Rectangle
	for i, op := range e.ops {
		if op == nil {
			e.written, e.writtenAlpha = append(e.written, mat6{}), append(e.writtenAlpha, 0)

			continue
		}
		old := OpBox(d, op)
		m := pose.mul(e.base[i])
		m.write(op)
		if opacity >= 1 {
			op.Alpha = e.alpha[i]
		} else {
			op.Alpha = clampAlpha(rawAlpha(e.alpha[i]) * opacity)
		}
		e.written, e.writtenAlpha = append(e.written, m), append(e.writtenAlpha, op.Alpha)
		dmg = dmg.Union(old).Union(OpBox(d, op))
	}

	return dmg.Union(e.writeColors(d))
}

// rawAlpha reads the engine's zero ("unset") as opaque.
func rawAlpha(a float64) float64 {
	if a > 0 && a < 1 {
		return a
	}

	return 1
}

// nearMat reports whether two matrices agree to within float noise.
func nearMat(a, b mat6) bool {
	const tol = 1e-9
	for i := range a {
		if math.Abs(a[i]-b[i]) > tol {
			return false
		}
	}

	return true
}
