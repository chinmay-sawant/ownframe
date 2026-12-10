package ownframe

import (
	"context"
	"image/color"
	"time"

	"github.com/chinmay-sawant/ownframe/internal/frame"
	"github.com/chinmay-sawant/ownframe/internal/motion"
)

// SpringConfig holds the physical parameters of a damped spring. The animated
// value is unitless; Springs uses CSS pixels for SpringX and SpringY and plain
// factors for SpringScale and SpringOpacity.
//
// Stiffness, Mass, RestDelta and RestSpeed must be finite and positive and
// Damping finite and not negative; any other value takes its default. A zero
// RestDelta or RestSpeed picks a band that suits each property. The zero
// SpringConfig is a slightly under-damped spring. A Damping of exactly 0 next
// to a set Stiffness or Mass is kept, and such a spring never settles.
type SpringConfig struct {
	// Stiffness is the spring constant. A larger value pulls harder.
	Stiffness float64
	// Damping is the friction coefficient.
	Damping float64
	// Mass is the moving mass. A larger value reacts more slowly.
	Mass float64
	// RestDelta is the distance from the target under which the spring rests.
	RestDelta float64
	// RestSpeed is the speed under which the spring rests.
	RestSpeed float64
}

// SpringFromDuration builds a SpringConfig from a duration and a bounce. The
// duration is the period of the undamped oscillation, so the spring is mostly
// settled after about one duration. Bounce 0 is critically damped with no
// overshoot, positive values overshoot, and negative values creep in more
// slowly. Bounce is clamped to [-0.99, 0.99]. A non-positive duration returns
// the default spring.
func SpringFromDuration(duration time.Duration, bounce float64) SpringConfig {
	return SpringConfig(motion.SpringFromDuration(duration, bounce))
}

// SpringProperty names one spring-driven property of an element.
type SpringProperty uint8

// The properties Springs animates. They compose into one transform and one
// alpha per painted operation, so animating several on one element does not
// make them fight.
const (
	// SpringX and SpringY translate the element, in CSS pixels, from where
	// layout placed it.
	SpringX SpringProperty = SpringProperty(frame.SpringX)
	SpringY SpringProperty = SpringProperty(frame.SpringY)
	// SpringScale scales the element about the center of its painted box.
	// 1 is full size.
	SpringScale SpringProperty = SpringProperty(frame.SpringScale)
	// SpringOpacity multiplies the element's own alpha. 1 leaves it as is.
	// 0 hides the element; the engine reads an alpha of exactly 0 as unset, so
	// a hidden element is drawn at a nearly invisible alpha above zero.
	SpringOpacity SpringProperty = SpringProperty(frame.SpringOpacity)
	// SpringRotate rotates the element, in degrees clockwise, about the center
	// of its painted box.
	SpringRotate SpringProperty = SpringProperty(frame.SpringRotate)
	// SpringWidth changes the element's CSS width by this many pixels from its
	// laid-out width. It is layout, not paint: every frame it moves, the page
	// lays that one element out again, so siblings reflow and Stats.Relayouts
	// counts the work. See documentation/springs.md for the cost.
	SpringWidth SpringProperty = SpringProperty(frame.SpringWidth)
	// SpringSkewX and SpringSkewY shear the element, in degrees, about the
	// center of its painted box. SpringSkewX leans the top edge sideways and
	// SpringSkewY lifts the right edge. They are clamped just under 90.
	SpringSkewX SpringProperty = SpringProperty(frame.SpringSkewX)
	SpringSkewY SpringProperty = SpringProperty(frame.SpringSkewY)
	// SpringBackground, SpringColor and SpringBorder mix the element's own
	// fill, text ink or border and outline between its declared color (0) and
	// a tint (1). Set the tint with BackgroundTo, TextColorTo or BorderColorTo;
	// Target on these properties moves the mix only. Alpha is not mixed.
	SpringBackground SpringProperty = SpringProperty(frame.SpringBackground)
	SpringColor      SpringProperty = SpringProperty(frame.SpringColor)
	SpringBorder     SpringProperty = SpringProperty(frame.SpringBorder)
	// SpringHeight changes the element's height by this many pixels from its
	// laid-out height. Like SpringWidth it is layout, not paint: every frame it
	// moves, the page lays that one element out again so siblings reflow, and a
	// width and a height spring on one element share one relayout per frame. See
	// documentation/springs.md for the cost and the limits.
	SpringHeight SpringProperty = SpringProperty(frame.SpringHeight)
	// SpringMarginTop, SpringMarginRight, SpringMarginBottom and
	// SpringMarginLeft change one side of the element's margin by this many
	// pixels from its laid-out margin. They are layout, like SpringWidth: every
	// frame one moves, the page lays that one element out again so siblings
	// reflow, and all of an element's layout properties share one relayout per
	// frame. A margin may go negative. An auto margin reads as 0, so a spring on
	// that side replaces the auto with a length. See documentation/springs.md.
	SpringMarginTop    SpringProperty = SpringProperty(frame.SpringMarginTop)
	SpringMarginRight  SpringProperty = SpringProperty(frame.SpringMarginRight)
	SpringMarginBottom SpringProperty = SpringProperty(frame.SpringMarginBottom)
	SpringMarginLeft   SpringProperty = SpringProperty(frame.SpringMarginLeft)
	// SpringPaddingTop, SpringPaddingRight, SpringPaddingBottom and
	// SpringPaddingLeft change one side of the element's padding by this many
	// pixels from its laid-out padding, never below zero. They are layout and
	// share the one relayout. Alone, a padding spring follows the element's
	// box-sizing: a content-box element grows by the padding and a border-box one
	// keeps its size. With a SpringWidth or SpringHeight on the same axis the
	// border box keeps that spring's size and the content absorbs the padding.
	SpringPaddingTop    SpringProperty = SpringProperty(frame.SpringPaddingTop)
	SpringPaddingRight  SpringProperty = SpringProperty(frame.SpringPaddingRight)
	SpringPaddingBottom SpringProperty = SpringProperty(frame.SpringPaddingBottom)
	SpringPaddingLeft   SpringProperty = SpringProperty(frame.SpringPaddingLeft)
)

// SpringStats counts the work Springs did. Relayouts is the number of engine
// relayouts springs caused: one per frame however many elements moved. It stays
// 0 unless a layout property is used (width, height, margin or padding): every
// other property writes only retained paint.
type SpringStats struct {
	// Steps is the number of frames that advanced at least one spring.
	Steps int
	// Rebinds is the number of times springs re-resolved an element's paint
	// after a Redraw or resize replaced the display list.
	Rebinds int
	// Relayouts is the number of engine relayouts springs caused. All elements
	// whose width or height is sprung go through one relayout per frame.
	Relayouts int
}

// Springs animates elements of one page with spring physics and keeps the
// velocity when a target changes, which a CSS timing function cannot do.
//
// It writes presentation only: a transform and an alpha on the element's
// retained paint operations. Layout, hit-test boxes (Page.Boxes), accessibility
// geometry and the template do not change, and nothing is laid out or redrawn
// per frame. Hit testing therefore still sees the element where layout put it.
// Lay the page out at the resting place and spring the offset.
//
// Springs steps itself every frame through a page tick hook, so the app does
// not register a tick for it and Page.SetTick stays free. Unlike SetTick, the
// hook does not make the page poll: it asks the window for another frame only
// while a spring moves, and a page whose springs have settled parks like a
// static page.
//
// Do not drive a property of an element that a CSS animation or transition
// also writes: the two overwrite each other. Turn the automatic driver off for
// the page with Page.Window().SetAnimations(false) first. See
// documentation/springs.md.
//
// Springs belongs to the page loop. Call it from the tick or from event
// handlers, never from another goroutine.
type Springs struct {
	set    *frame.SpringSet
	remove func()
}

// NewSprings returns springs for p. cfg is the physics every element starts
// with. A nil page returns springs that report false for every target and
// never move anything.
func NewSprings(p *Page, cfg SpringConfig) *Springs {
	inner := innerPage(p)
	if inner == nil {
		return &Springs{}
	}

	s := &Springs{set: frame.NewSpringSet(inner, motion.SpringConfig(cfg))}
	s.remove = inner.AddTickHook(func(ctx context.Context) { s.set.StepContext(ctx, time.Now()) })

	return s
}

// Close stops the springs from stepping with the page. Elements stay in their
// current pose until the next Redraw. It is safe to call more than once and on
// nil springs.
func (s *Springs) Close() {
	if s == nil || s.remove == nil {
		return
	}
	s.remove()
	s.remove = nil
}

// Target moves one property of the element with the given id toward value.
// The spring keeps its position and velocity, so retargeting while it moves
// bends the motion without a snap. It reports false, and changes nothing, when
// the page has no retained display list (a bitmap fallback page), when no
// element with that id painted anything, or when prop is unknown. A NaN or
// infinite value is ignored.
func (s *Springs) Target(id string, prop SpringProperty, value float64) bool {
	if s == nil || s.set == nil {
		return false
	}

	return s.set.Target(id, frame.Channel(prop), value)
}

// Jump places one property at value at once, with no motion. Use it to start
// an element in a hidden or offset pose before the first frame. It reports
// false under the same rules as Target.
func (s *Springs) Jump(id string, prop SpringProperty, value float64) bool {
	if s == nil || s.set == nil {
		return false
	}

	return s.set.Jump(id, frame.Channel(prop), value)
}

// MoveTo springs the element to offset (x, y) CSS pixels from its laid-out
// place.
func (s *Springs) MoveTo(id string, x, y float64) bool {
	ok := s.Target(id, SpringX, x)

	return s.Target(id, SpringY, y) && ok
}

// ScaleTo springs the element to factor times its size about its center.
func (s *Springs) ScaleTo(id string, factor float64) bool {
	return s.Target(id, SpringScale, factor)
}

// RotateTo springs the element to degrees clockwise about its center.
func (s *Springs) RotateTo(id string, degrees float64) bool {
	return s.Target(id, SpringRotate, degrees)
}

// WidthTo springs the element's width to delta CSS pixels wider than its
// laid-out width, measured on the border box (negative is narrower, down to zero). Each
// frame it moves costs one element relayout.
func (s *Springs) WidthTo(id string, delta float64) bool {
	return s.Target(id, SpringWidth, delta)
}

// SkewTo springs the element to a shear of x and y degrees about its center.
func (s *Springs) SkewTo(id string, x, y float64) bool {
	ok := s.Target(id, SpringSkewX, x)

	return s.Target(id, SpringSkewY, y) && ok
}

// BackgroundTo springs the element's own background to c. Only the fills the
// element itself paints change, not its children's. The mix runs from the
// declared color to c, so a retarget keeps velocity. Retargeting to a different
// color while the mix is away from 0 blends from the color in force to the new
// one, with the same physics, so the fill does not jump. It reports false when
// the element paints no fill. c's alpha is ignored: the fill keeps its own.
func (s *Springs) BackgroundTo(id string, c color.Color) bool {
	return s.colorTo(id, SpringBackground, c)
}

// TextColorTo springs the element's own text color to c, with the same rules
// as BackgroundTo. Text painted with a gradient or an image cross-fades toward
// c, and its stroke image keeps its paint (documentation/springs.md).
func (s *Springs) TextColorTo(id string, c color.Color) bool {
	return s.colorTo(id, SpringColor, c)
}

// BorderColorTo springs the element's own border and outline to c, with the
// same rules as BackgroundTo.
func (s *Springs) BorderColorTo(id string, c color.Color) bool {
	return s.colorTo(id, SpringBorder, c)
}

// RestoreColors springs the element's background, text color and border back
// to their declared colors. A family the element has no spring on is skipped.
func (s *Springs) RestoreColors(id string) {
	for _, prop := range [...]SpringProperty{SpringBackground, SpringColor, SpringBorder} {
		if s != nil && s.set != nil && s.set.Uses(id, frame.Channel(prop)) {
			s.Target(id, prop, 0)
		}
	}
}

func (s *Springs) colorTo(id string, prop SpringProperty, c color.Color) bool {
	if s == nil || s.set == nil || c == nil {
		return false
	}
	// RGBA is premultiplied, so divide the alpha out; a fully transparent color
	// has no hue and reads as black.
	r, g, b, a := c.RGBA()
	var fr, fg, fb float64
	if a > 0 {
		fr, fg, fb = float64(r)/float64(a), float64(g)/float64(a), float64(b)/float64(a)
	}

	return s.set.ColorTo(id, frame.Channel(prop), fr, fg, fb)
}

// HeightTo springs the element's height to delta CSS pixels taller than its
// laid-out height, measured on the border box (negative is shorter, down to zero).
// Each frame it moves costs one element relayout, shared with a width spring on
// the same element.
func (s *Springs) HeightTo(id string, delta float64) bool {
	return s.Target(id, SpringHeight, delta)
}

// MarginTo springs the element's margin on each side to a delta, in CSS pixels,
// from its laid-out margin: top, right, bottom, left, as in the CSS shorthand. A
// margin can go negative. Each frame it moves costs one element relayout, shared
// with the element's other layout springs. It reports false if any side is
// refused.
func (s *Springs) MarginTo(id string, top, right, bottom, left float64) bool {
	ok := s.Target(id, SpringMarginTop, top)
	ok = s.Target(id, SpringMarginRight, right) && ok
	ok = s.Target(id, SpringMarginBottom, bottom) && ok

	return s.Target(id, SpringMarginLeft, left) && ok
}

// PaddingTo springs the element's padding on each side to a delta, in CSS
// pixels, from its laid-out padding: top, right, bottom, left. Padding does not
// go below zero. Each frame it moves costs one element relayout, shared with the
// element's other layout springs. It reports false if any side is refused.
func (s *Springs) PaddingTo(id string, top, right, bottom, left float64) bool {
	ok := s.Target(id, SpringPaddingTop, top)
	ok = s.Target(id, SpringPaddingRight, right) && ok
	ok = s.Target(id, SpringPaddingBottom, bottom) && ok

	return s.Target(id, SpringPaddingLeft, left) && ok
}

// FadeTo springs the element's opacity factor to opacity, between 0 and 1.
func (s *Springs) FadeTo(id string, opacity float64) bool {
	return s.Target(id, SpringOpacity, opacity)
}

// Configure sets the physics of one element from now on. Position and
// velocity carry over. It reports false when the element is not found.
func (s *Springs) Configure(id string, cfg SpringConfig) bool {
	if s == nil || s.set == nil {
		return false
	}

	return s.set.Configure(id, motion.SpringConfig(cfg))
}

// Err is the last error the page returned for a layout relayout (width, height,
// margin or padding), or nil. The engine cannot relayout an element that sits inside an out-of-flow
// (absolute or fixed) box; a refused size is dropped, not retried, until the
// next target. Layout springs on several elements of one container are not an
// error: they hold their sizes together.
func (s *Springs) Err() error {
	if s == nil || s.set == nil {
		return nil
	}

	return s.set.LayoutError()
}

// Value is the current value of a property: its resting value when the
// element is not animating.
func (s *Springs) Value(id string, prop SpringProperty) float64 {
	if s == nil || s.set == nil {
		return frame.Channel(prop).Rest()
	}

	return s.set.Value(id, frame.Channel(prop))
}

// Velocity is the current rate of change of a property in units per second,
// or 0 when the element is not animating.
func (s *Springs) Velocity(id string, prop SpringProperty) float64 {
	if s == nil || s.set == nil {
		return 0
	}

	return s.set.Velocity(id, frame.Channel(prop))
}

// Cancel stops animating the element and forgets it. The element stays in its
// current pose until the next Redraw paints it at its laid-out place.
func (s *Springs) Cancel(id string) {
	if s != nil && s.set != nil {
		s.set.Cancel(id)
	}
}

// SetReducedMotion makes springs jump straight to their targets with no
// in-between frames, for users who ask for less motion. Springs already in
// flight settle at their targets at once.
func (s *Springs) SetReducedMotion(on bool) {
	if s != nil && s.set != nil {
		s.set.SetReducedMotion(on)
	}
}

// ReducedMotion reports whether springs jump to their targets.
func (s *Springs) ReducedMotion() bool {
	return s != nil && s.set != nil && s.set.ReducedMotion()
}

// SetPaused suspends stepping and frame requests. Resuming continues from the
// same position and velocity; the time spent paused is not played back.
func (s *Springs) SetPaused(paused bool) {
	if s != nil && s.set != nil {
		s.set.SetPaused(paused)
	}
}

// Paused reports whether springs are suspended.
func (s *Springs) Paused() bool { return s != nil && s.set != nil && s.set.Paused() }

// OnSettled registers fn to run when every spring of an element has come to
// rest, after the final pose is written. nil removes it.
func (s *Springs) OnSettled(fn func(id string)) {
	if s != nil && s.set != nil {
		s.set.OnSettled(fn)
	}
}

// Active reports whether any spring is still moving.
func (s *Springs) Active() bool { return s != nil && s.set != nil && s.set.Active() }

// Tracked is the number of elements still held: moving ones, and ones parked
// away from their rest pose. An element that settles at rest is released.
func (s *Springs) Tracked() int {
	if s == nil || s.set == nil {
		return 0
	}

	return s.set.Tracked()
}

// Stats returns the counters since the springs were created.
func (s *Springs) Stats() SpringStats {
	if s == nil || s.set == nil {
		return SpringStats{}
	}

	return SpringStats(s.set.Stats())
}

// Step advances every moving spring to now. The page tick hook calls it with
// the wall clock each frame; call it directly to drive springs from a clock of
// your own, for example in a test.
func (s *Springs) Step(now time.Time) {
	if s != nil && s.set != nil {
		s.set.Step(now)
	}
}
