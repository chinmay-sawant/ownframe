package motion

import (
	"math"
	"time"
)

// Spring defaults. They describe a slightly under-damped UI spring and are
// used for any config field that is unusable (see SpringConfig).
const (
	defaultSpringStiffness = 170.0
	defaultSpringDamping   = 26.0
	defaultSpringMass      = 1.0
	// defaultSpringRestDelta and defaultSpringRestSpeed are the distance and
	// speed, in the animated value's own unit, under which a spring is at rest.
	defaultSpringRestDelta = 0.001
	defaultSpringRestSpeed = 0.01

	// SpringMaxStep is the longest time one Step call integrates. A window that
	// was hidden or a process that was paused resumes with a huge dt; the
	// spring plays on from where it was instead of jumping to rest.
	SpringMaxStep = 100 * time.Millisecond

	// springCriticalBand is how close to 1 the damping ratio must be for the
	// critically damped formula to be used. The over- and under-damped
	// closed forms both lose precision as the ratio approaches 1.
	springCriticalBand = 1e-6
	// springCriticalFactor scales sqrt(k*m) to the critical damping coefficient.
	springCriticalFactor = 2
	// springMaxBounce keeps a duration/bounce spring from being undamped
	// (bounce 1) or having an infinite damping coefficient (bounce -1).
	springMaxBounce = 0.99
	// springTwoPi is the angular frequency of a one-second period.
	springTwoPi = 2 * math.Pi
	// springBounceDampingScale converts a duration and bounce into a damping
	// coefficient for a unit mass: 4*pi*(1-bounce)/duration.
	springBounceDampingScale = 2 * springTwoPi
)

// SpringConfig holds the physical parameters of a damped spring. The animated
// value is unitless: callers pick pixels, a scale factor or an opacity and
// choose RestDelta and RestSpeed to match.
//
// Stiffness, Mass, RestDelta and RestSpeed must be finite and positive, and
// Damping finite and not negative; any other value is replaced by its default.
// A Damping of exactly 0 is kept (an undamped spring never settles) unless
// Stiffness, Mass and Damping are all 0, so the zero SpringConfig is the
// default spring.
type SpringConfig struct {
	// Stiffness is the spring constant k. A larger value pulls harder.
	Stiffness float64
	// Damping is the friction coefficient c.
	Damping float64
	// Mass is the moving mass m. A larger value reacts more slowly.
	Mass float64
	// RestDelta is the distance from the target under which the spring may rest.
	RestDelta float64
	// RestSpeed is the speed under which the spring may rest.
	RestSpeed float64
}

// SpringFromDuration builds a designer-friendly config. The duration is the
// period of the undamped oscillation, so the spring is mostly settled after
// about one duration. Bounce runs from -1 (heavily over-damped) through 0
// (critically damped, no overshoot) to 1 (undamped); it is clamped to
// [-0.99, 0.99]. A non-positive duration returns the default config.
func SpringFromDuration(duration time.Duration, bounce float64) SpringConfig {
	seconds := duration.Seconds()
	if seconds <= 0 || math.IsNaN(bounce) {
		return SpringConfig{}.normalized()
	}
	bounce = math.Max(-springMaxBounce, math.Min(springMaxBounce, bounce))
	omega := springTwoPi / seconds
	cfg := SpringConfig{Stiffness: omega * omega, Mass: 1}
	if bounce >= 0 {
		cfg.Damping = springBounceDampingScale * (1 - bounce) / seconds
	} else {
		cfg.Damping = springBounceDampingScale / (seconds * (1 + bounce))
	}
	return cfg.normalized()
}

func positiveFinite(v float64) bool { return v > 0 && !math.IsInf(v, 1) }

// normalized returns the config with every unusable field defaulted.
func (c SpringConfig) normalized() SpringConfig {
	unset := c.Stiffness == 0 && c.Damping == 0 && c.Mass == 0
	if !positiveFinite(c.Stiffness) {
		c.Stiffness = defaultSpringStiffness
	}
	if !positiveFinite(c.Mass) {
		c.Mass = defaultSpringMass
	}
	if unset || c.Damping < 0 || math.IsNaN(c.Damping) || math.IsInf(c.Damping, 1) {
		c.Damping = defaultSpringDamping
	}
	if !positiveFinite(c.RestDelta) {
		c.RestDelta = defaultSpringRestDelta
	}
	if !positiveFinite(c.RestSpeed) {
		c.RestSpeed = defaultSpringRestSpeed
	}
	return c
}

// Spring is one animated value that chases a target under spring physics.
// It carries position and velocity, so SetTarget while the spring is moving
// bends the motion smoothly; nothing snaps and the velocity is never reset.
//
// A Spring owns no clock. The caller passes the elapsed time to Step, which
// keeps stepping deterministic and lets the frame scheduler decide when the
// next frame is due: ask Settled after each Step and stop requesting frames
// once it reports true. Build one with NewSpring; the zero Spring has no
// physics and never moves.
type Spring struct {
	cfg      SpringConfig
	omega0   float64 // natural angular frequency sqrt(k/m)
	zeta     float64 // damping ratio c / (2 sqrt(k m))
	value    float64
	velocity float64
	target   float64
	settled  bool
}

// NewSpring returns a spring at rest at value. A NaN or infinite value starts
// the spring at 0.
func NewSpring(cfg SpringConfig, value float64) Spring {
	cfg = cfg.normalized()
	if math.IsNaN(value) || math.IsInf(value, 0) {
		value = 0
	}
	return Spring{
		cfg:     cfg,
		omega0:  math.Sqrt(cfg.Stiffness / cfg.Mass),
		zeta:    cfg.Damping / (springCriticalFactor * math.Sqrt(cfg.Stiffness*cfg.Mass)),
		value:   value,
		target:  value,
		settled: true,
	}
}

// SetConfig changes the physics from now on. Position, velocity and target
// carry over, so a spring in flight bends instead of restarting. Rest bands
// that tighten may un-settle a settled spring only through SetTarget.
func (s *Spring) SetConfig(cfg SpringConfig) {
	cfg = cfg.normalized()
	s.cfg = cfg
	s.omega0 = math.Sqrt(cfg.Stiffness / cfg.Mass)
	s.zeta = cfg.Damping / (springCriticalFactor * math.Sqrt(cfg.Stiffness*cfg.Mass))
	if !s.settled {
		s.rest()
	}
}

// Value is the current position.
func (s *Spring) Value() float64 { return s.value }

// Velocity is the current rate of change, in value units per second.
func (s *Spring) Velocity() float64 { return s.velocity }

// Target is the position the spring is moving toward.
func (s *Spring) Target() float64 { return s.target }

// Config returns the normalized config in use.
func (s *Spring) Config() SpringConfig { return s.cfg }

// DampingRatio is 0 for an undamped spring, below 1 for an under-damped
// spring that overshoots, 1 for critical damping and above 1 for an
// over-damped spring that creeps in without overshoot.
func (s *Spring) DampingRatio() float64 { return s.zeta }

// Settled reports whether the spring is at rest on its target. A settled
// spring needs no further frames until SetTarget or Snap runs.
func (s *Spring) Settled() bool { return s.settled }

// SetTarget retargets the spring. Position and velocity carry over, so a
// retarget in flight continues the motion without a jump. A NaN or infinite
// target is ignored.
func (s *Spring) SetTarget(target float64) {
	if math.IsNaN(target) || math.IsInf(target, 0) {
		return
	}
	s.target = target
	s.settled = false
	s.rest()
}

// Snap jumps to value with no velocity and rests there: the reduced-motion
// path, and the way to place a spring before its first frame. A NaN or
// infinite value is ignored.
func (s *Spring) Snap(value float64) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return
	}
	s.value, s.target, s.velocity, s.settled = value, value, 0, true
}

// Step advances the spring by dt and returns the new position. The step is
// the exact closed-form solution of the damped oscillator, so the result does
// not depend on how a span of time is divided into steps, and no step size
// can make it unstable. dt is clamped to [0, SpringMaxStep]; a zero or
// negative dt changes nothing. Step allocates nothing.
func (s *Spring) Step(dt time.Duration) float64 {
	if s.settled || dt <= 0 {
		return s.value
	}
	if dt > SpringMaxStep {
		dt = SpringMaxStep
	}
	x, v := springAdvance(s.value-s.target, s.velocity, s.omega0, s.zeta, dt.Seconds())
	if math.IsNaN(x) || math.IsInf(x, 0) || math.IsNaN(v) || math.IsInf(v, 0) {
		// Not reachable for a normalized config; kept so a float edge case
		// parks the spring on its target instead of poisoning the layout.
		s.value, s.velocity, s.settled = s.target, 0, true
		return s.value
	}
	s.value, s.velocity = s.target+x, v
	s.rest()
	return s.value
}

// rest settles the spring when it is close enough and slow enough, placing it
// exactly on the target so no residual offset or velocity is left behind.
func (s *Spring) rest() {
	if math.Abs(s.value-s.target) <= s.cfg.RestDelta && math.Abs(s.velocity) <= s.cfg.RestSpeed {
		s.value, s.velocity, s.settled = s.target, 0, true
	}
}

// springAdvance returns displacement and velocity t seconds after (x0, v0),
// where x is measured from the target. It solves acceleration = -w^2 x - 2 z w velocity.
func springAdvance(x0, v0, omega, zeta, t float64) (x, v float64) {
	switch {
	case math.Abs(zeta-1) < springCriticalBand:
		// x = e^(-wt) (x0 + c t) with c = v0 + w x0.
		c := v0 + omega*x0
		e := math.Exp(-omega * t)
		return e * (x0 + c*t), e * (v0 - omega*c*t)
	case zeta < 1:
		// Under-damped: a decaying cosine/sine pair at the damped frequency.
		decay := zeta * omega
		wd := omega * math.Sqrt(1-zeta*zeta)
		b := (v0 + decay*x0) / wd
		e := math.Exp(-decay * t)
		cos, sin := math.Cos(wd*t), math.Sin(wd*t)
		return e * (x0*cos + b*sin), e * (v0*cos - (decay*b+wd*x0)*sin)
	default:
		// Over-damped: two decaying exponentials. r1 is the slow root. Both
		// are written without subtracting nearly equal numbers, which keeps
		// them accurate for a very large damping ratio.
		root := math.Sqrt(zeta*zeta - 1)
		r1 := -omega / (zeta + root)
		r2 := -omega * (zeta + root)
		c2 := (r1*x0 - v0) / (r1 - r2)
		c1 := x0 - c2
		e1, e2 := math.Exp(r1*t), math.Exp(r2*t)
		return c1*e1 + c2*e2, c1*r1*e1 + c2*r2*e2
	}
}
