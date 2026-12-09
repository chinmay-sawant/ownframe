package motion

import (
	"math"
	"testing"
	"time"
)

const frame60 = time.Second / 60

// springRegimes covers every branch of springAdvance.
var springRegimes = []struct {
	name string
	cfg  SpringConfig
}{
	{"under-damped", SpringConfig{Stiffness: 170, Damping: 12, Mass: 1}},
	{"critical", SpringConfig{Stiffness: 100, Damping: 20, Mass: 1}},
	{"over-damped", SpringConfig{Stiffness: 100, Damping: 60, Mass: 1}},
	{"heavy", SpringConfig{Stiffness: 40, Damping: 5, Mass: 8}},
}

// settle steps s at 60 FPS until it rests and returns the frames used.
func settle(t *testing.T, s *Spring) int {
	t.Helper()
	const limit = 60 * 120
	for i := 1; i <= limit; i++ {
		s.Step(frame60)
		if s.Settled() {
			return i
		}
	}
	t.Fatalf("spring still moving after %d frames: value=%v velocity=%v", limit, s.Value(), s.Velocity())
	return 0
}

func TestSpringSettlesOnTargetWithinEpsilon(t *testing.T) {
	for _, r := range springRegimes {
		t.Run(r.name, func(t *testing.T) {
			s := NewSpring(r.cfg, 0)
			s.SetTarget(250)
			settle(t, &s)
			if s.Value() != 250 || s.Velocity() != 0 {
				t.Fatalf("settled at value=%v velocity=%v, want exactly 250 and 0", s.Value(), s.Velocity())
			}
			// Settled means parked: further steps change nothing.
			for range 10 {
				if got := s.Step(frame60); got != 250 {
					t.Fatalf("Step after settle = %v, want 250", got)
				}
			}
		})
	}
}

func TestSpringStartsSettledAndSetTargetWakesIt(t *testing.T) {
	s := NewSpring(SpringConfig{}, 5)
	if !s.Settled() || s.Value() != 5 || s.Target() != 5 {
		t.Fatalf("new spring: settled=%v value=%v target=%v", s.Settled(), s.Value(), s.Target())
	}
	s.SetTarget(5)
	if !s.Settled() {
		t.Fatal("retargeting onto the current position must stay settled")
	}
	s.SetTarget(9)
	if s.Settled() {
		t.Fatal("SetTarget to a distant target must wake the spring")
	}
	s.SetTarget(5 + defaultSpringRestDelta/2)
	if !s.Settled() || s.Value() != 5+defaultSpringRestDelta/2 {
		t.Fatalf("a target inside the rest band should settle at once, got settled=%v value=%v", s.Settled(), s.Value())
	}
}

func TestSpringRetargetKeepsPositionAndVelocity(t *testing.T) {
	for _, r := range springRegimes {
		t.Run(r.name, func(t *testing.T) {
			s := NewSpring(r.cfg, 0)
			s.SetTarget(100)
			for range 8 {
				s.Step(frame60)
			}
			value, velocity := s.Value(), s.Velocity()
			if velocity == 0 {
				t.Fatal("test needs a spring in flight")
			}
			s.SetTarget(-40)
			if s.Value() != value || s.Velocity() != velocity {
				t.Fatalf("retarget changed state: value %v -> %v, velocity %v -> %v",
					value, s.Value(), velocity, s.Velocity())
			}
			// The next frame continues from that state: no snap to the new
			// target and no velocity reset. One frame can move the value by at
			// most |v|*dt plus the pull of the new target.
			next := s.Step(frame60)
			bound := math.Abs(velocity)*frame60.Seconds() + math.Abs(value-s.Target())*0.5
			if math.Abs(next-value) > bound {
				t.Fatalf("value jumped %v -> %v on the retarget frame (bound %v)", value, next, bound)
			}
		})
	}
}

func TestSpringRapidRetargetingNeverSnaps(t *testing.T) {
	s := NewSpring(SpringConfig{Stiffness: 170, Damping: 14, Mass: 1}, 0)
	prev := s.Value()
	const maxSpeedPerFrame = 20.0 // generous: target spans 0..100 in ~1 s
	for i := range 240 {
		if i%7 == 0 {
			if (i/7)%2 == 0 {
				s.SetTarget(100)
			} else {
				s.SetTarget(0)
			}
		}
		got := s.Step(frame60)
		if math.IsNaN(got) || math.Abs(got-prev) > maxSpeedPerFrame {
			t.Fatalf("frame %d: value %v after %v", i, got, prev)
		}
		prev = got
	}
}

func TestSpringIsFiniteAfterLongPause(t *testing.T) {
	pauses := []time.Duration{time.Hour, 24 * time.Hour, time.Duration(math.MaxInt64)}
	for _, r := range springRegimes {
		for _, pause := range pauses {
			s := NewSpring(r.cfg, 0)
			s.SetTarget(500)
			s.Step(frame60)
			got := s.Step(pause)
			if math.IsNaN(got) || math.IsInf(got, 0) || math.IsNaN(s.Velocity()) || math.IsInf(s.Velocity(), 0) {
				t.Fatalf("%s pause %v: value=%v velocity=%v", r.name, pause, got, s.Velocity())
			}
		}
	}
}

func TestSpringResumeAfterPauseDoesNotJumpToRest(t *testing.T) {
	s := NewSpring(SpringConfig{Stiffness: 100, Damping: 20, Mass: 1}, 0)
	s.SetTarget(100)
	s.Step(frame60)
	s.Step(24 * time.Hour)
	if s.Settled() {
		t.Fatal("a huge dt was clamped to SpringMaxStep, so the spring should still be moving")
	}
	if s.Value() <= 0 || s.Value() >= 100 {
		t.Fatalf("value %v should be partway to 100", s.Value())
	}
}

func TestSpringIgnoresNonPositiveAndExtremeDT(t *testing.T) {
	s := NewSpring(SpringConfig{}, 0)
	s.SetTarget(10)
	for _, dt := range []time.Duration{0, -time.Second, time.Duration(math.MinInt64)} {
		if got := s.Step(dt); got != 0 || s.Velocity() != 0 {
			t.Fatalf("Step(%v) moved the spring: value=%v velocity=%v", dt, got, s.Velocity())
		}
	}
}

// TestSpringStepSizeInvariance pins the closed form: the same 100 ms advanced
// in one step, ten steps or a hundred steps lands on the same state.
func TestSpringStepSizeInvariance(t *testing.T) {
	for _, r := range springRegimes {
		t.Run(r.name, func(t *testing.T) {
			run := func(steps int) (float64, float64) {
				s := NewSpring(r.cfg, 0)
				s.SetTarget(1000)
				dt := SpringMaxStep / time.Duration(steps)
				for range steps {
					s.Step(dt)
				}
				return s.Value(), s.Velocity()
			}
			wantX, wantV := run(1)
			for _, steps := range []int{10, 100} {
				x, v := run(steps)
				if math.Abs(x-wantX) > 1e-6 || math.Abs(v-wantV) > 1e-4 {
					t.Fatalf("%d steps: x=%v v=%v, one step: x=%v v=%v", steps, x, v, wantX, wantV)
				}
			}
		})
	}
}

// TestSpringMatchesNumericalIntegration checks every closed form against an
// independent RK4 integration of acceleration = (-k x - c velocity) / m.
func TestSpringMatchesNumericalIntegration(t *testing.T) {
	const (
		h           = 1e-4
		steps       = 5000 // RK4 steps: 0.5 s of simulated time
		springSteps = 5    // the same 0.5 s in SpringMaxStep steps
	)
	for _, r := range springRegimes {
		t.Run(r.name, func(t *testing.T) {
			cfg := r.cfg.normalized()
			accel := func(x, v float64) float64 { return (-cfg.Stiffness*x - cfg.Damping*v) / cfg.Mass }
			x, v := 1.0, -3.0 // displacement from the target and initial speed
			for range steps {
				k1x, k1v := v, accel(x, v)
				k2x, k2v := v+h/2*k1v, accel(x+h/2*k1x, v+h/2*k1v)
				k3x, k3v := v+h/2*k2v, accel(x+h/2*k2x, v+h/2*k2v)
				k4x, k4v := v+h*k3v, accel(x+h*k3x, v+h*k3v)
				x += h / 6 * (k1x + 2*k2x + 2*k3x + k4x)
				v += h / 6 * (k1v + 2*k2v + 2*k3v + k4v)
			}

			s := NewSpring(r.cfg, 1)
			s.SetTarget(0)
			s.velocity = -3
			for range springSteps {
				s.Step(SpringMaxStep)
			}
			if math.Abs(s.Value()-x) > 1e-6 || math.Abs(s.Velocity()-v) > 1e-5 {
				t.Fatalf("closed form x=%v v=%v, RK4 x=%v v=%v", s.Value(), s.Velocity(), x, v)
			}
		})
	}
}

func TestSpringCriticalBandIsContinuous(t *testing.T) {
	// Damping ratios either side of the critical band must give the same
	// trajectory as the critical branch itself.
	const k, m = 100.0, 1.0
	critical := 2 * math.Sqrt(k*m)
	base := func(c float64) float64 {
		s := NewSpring(SpringConfig{Stiffness: k, Damping: c, Mass: m}, 0)
		s.SetTarget(1)
		s.Step(SpringMaxStep)
		return s.Value()
	}
	want := base(critical)
	for _, c := range []float64{critical * (1 - 1e-5), critical * (1 + 1e-5), critical * (1 - 2e-6), critical * (1 + 2e-6)} {
		if got := base(c); math.Abs(got-want) > 1e-4 {
			t.Fatalf("damping %v: value %v, critical %v", c, got, want)
		}
	}
}

func TestSpringOvershootFollowsDampingRatio(t *testing.T) {
	peak := func(cfg SpringConfig) float64 {
		s := NewSpring(cfg, 0)
		s.SetTarget(1)
		high := 0.0
		for !s.Settled() {
			high = math.Max(high, s.Step(frame60))
		}
		return high
	}
	if p := peak(SpringConfig{Stiffness: 170, Damping: 10, Mass: 1}); p <= 1.05 {
		t.Fatalf("under-damped peak = %v, want a clear overshoot", p)
	}
	if p := peak(SpringConfig{Stiffness: 100, Damping: 20, Mass: 1}); p > 1+defaultSpringRestDelta {
		t.Fatalf("critically damped peak = %v, want no overshoot", p)
	}
	if p := peak(SpringConfig{Stiffness: 100, Damping: 60, Mass: 1}); p > 1+defaultSpringRestDelta {
		t.Fatalf("over-damped peak = %v, want no overshoot", p)
	}
}

func TestSpringUndampedKeepsOscillating(t *testing.T) {
	s := NewSpring(SpringConfig{Stiffness: 100, Damping: 0, Mass: 1}, 0)
	if s.DampingRatio() != 0 {
		t.Fatalf("damping ratio = %v, want 0", s.DampingRatio())
	}
	s.SetTarget(1)
	lo, hi := 1.0, 0.0
	for range 60 * 20 {
		v := s.Step(frame60)
		lo, hi = math.Min(lo, v), math.Max(hi, v)
	}
	if s.Settled() {
		t.Fatal("an undamped spring must not settle")
	}
	if hi < 1.9 || lo > 0.1 {
		t.Fatalf("undamped amplitude collapsed: range [%v, %v], want about [0, 2]", lo, hi)
	}
}

func TestSpringExtremeDampingStaysFinite(t *testing.T) {
	for _, c := range []float64{1e3, 1e6, 1e9} {
		s := NewSpring(SpringConfig{Stiffness: 100, Damping: c, Mass: 1}, 0)
		s.SetTarget(1)
		for range 600 {
			if v := s.Step(frame60); math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 1 {
				t.Fatalf("damping %v: value %v", c, v)
			}
		}
	}
}

func TestSpringConfigFallsBackToDefaults(t *testing.T) {
	want := SpringConfig{
		Stiffness: defaultSpringStiffness, Damping: defaultSpringDamping, Mass: defaultSpringMass,
		RestDelta: defaultSpringRestDelta, RestSpeed: defaultSpringRestSpeed,
	}
	bad := math.NaN()
	for name, cfg := range map[string]SpringConfig{
		"zero":     {},
		"negative": {Stiffness: -1, Damping: -1, Mass: -1, RestDelta: -1, RestSpeed: -1},
		"nan":      {Stiffness: bad, Damping: bad, Mass: bad, RestDelta: bad, RestSpeed: bad},
		"inf":      {Stiffness: math.Inf(1), Damping: math.Inf(1), Mass: math.Inf(1), RestDelta: math.Inf(1), RestSpeed: math.Inf(1)},
	} {
		if got := cfg.normalized(); got != want {
			t.Errorf("%s: normalized = %+v, want %+v", name, got, want)
		}
	}
	explicit := SpringConfig{Stiffness: 50, Damping: 0, Mass: 2}.normalized()
	if explicit.Damping != 0 || explicit.Stiffness != 50 || explicit.Mass != 2 {
		t.Fatalf("explicit undamped config was altered: %+v", explicit)
	}
	s := NewSpring(SpringConfig{}, math.NaN())
	if s.Value() != 0 || !s.Settled() {
		t.Fatalf("NaN start: value=%v settled=%v", s.Value(), s.Settled())
	}
}

func TestSpringFromDuration(t *testing.T) {
	d := 500 * time.Millisecond
	omega := 2 * math.Pi / d.Seconds()
	cases := []struct {
		bounce float64
		check  func(zeta float64) bool
		want   string
	}{
		{0, func(z float64) bool { return math.Abs(z-1) < 1e-9 }, "critically damped"},
		{0.5, func(z float64) bool { return math.Abs(z-0.5) < 1e-9 }, "ratio 0.5"},
		{-0.5, func(z float64) bool { return z > 1 }, "over-damped"},
		{5, func(z float64) bool { return z > 0 && z < 0.1 }, "clamped, still damped"},
		{-5, func(z float64) bool { return z > 1 && !math.IsInf(z, 0) }, "clamped, finite"},
	}
	for _, c := range cases {
		cfg := SpringFromDuration(d, c.bounce)
		s := NewSpring(cfg, 0)
		if math.Abs(math.Sqrt(cfg.Stiffness/cfg.Mass)-omega) > 1e-9 {
			t.Errorf("bounce %v: natural frequency %v, want %v", c.bounce, math.Sqrt(cfg.Stiffness/cfg.Mass), omega)
		}
		if !c.check(s.DampingRatio()) {
			t.Errorf("bounce %v: damping ratio %v, want %s", c.bounce, s.DampingRatio(), c.want)
		}
	}
	for _, bad := range []time.Duration{0, -time.Second} {
		if got := SpringFromDuration(bad, 0.2); got != (SpringConfig{}).normalized() {
			t.Errorf("duration %v: %+v, want the default config", bad, got)
		}
	}
	if got := SpringFromDuration(d, math.NaN()); got != (SpringConfig{}).normalized() {
		t.Errorf("NaN bounce: %+v, want the default config", got)
	}
}

func TestSpringSnapAndInvalidInputs(t *testing.T) {
	s := NewSpring(SpringConfig{}, 0)
	s.SetTarget(100)
	s.Step(frame60)
	s.Snap(42)
	if !s.Settled() || s.Value() != 42 || s.Target() != 42 || s.Velocity() != 0 {
		t.Fatalf("Snap: settled=%v value=%v target=%v velocity=%v", s.Settled(), s.Value(), s.Target(), s.Velocity())
	}
	s.Snap(math.NaN())
	s.SetTarget(math.Inf(1))
	s.SetTarget(math.NaN())
	if s.Value() != 42 || s.Target() != 42 || !s.Settled() {
		t.Fatalf("invalid inputs changed the spring: value=%v target=%v settled=%v", s.Value(), s.Target(), s.Settled())
	}
}

func TestSpringStepAllocatesNothing(t *testing.T) {
	s := NewSpring(SpringConfig{Stiffness: 170, Damping: 12, Mass: 1}, 0)
	allocs := testing.AllocsPerRun(1000, func() {
		s.SetTarget(1)
		for range 8 {
			s.Step(frame60)
		}
		s.Snap(0)
	})
	if allocs != 0 {
		t.Fatalf("spring stepping allocated %v times per run, want 0", allocs)
	}
}

func BenchmarkSpringStep(b *testing.B) {
	s := NewSpring(SpringConfig{Stiffness: 170, Damping: 12, Mass: 1}, 0)
	b.ReportAllocs()
	for i := range b.N {
		if s.Settled() {
			s.SetTarget(float64(i & 1))
		}
		s.Step(frame60)
	}
}

func TestSpringSetConfigKeepsStateAndChangesPhysics(t *testing.T) {
	s := NewSpring(SpringConfig{Stiffness: 100, Damping: 4, Mass: 1}, 0)
	s.SetTarget(10)
	for range 5 {
		s.Step(frame60)
	}
	value, velocity, target := s.Value(), s.Velocity(), s.Target()
	if s.DampingRatio() >= 1 {
		t.Fatalf("test needs an under-damped start, ratio %v", s.DampingRatio())
	}

	s.SetConfig(SpringConfig{Stiffness: 100, Damping: 20, Mass: 1})
	if s.Value() != value || s.Velocity() != velocity || s.Target() != target {
		t.Fatal("SetConfig changed position, velocity or target")
	}
	if r := s.DampingRatio(); r < 0.999 || r > 1.001 {
		t.Fatalf("damping ratio = %v, want critical (1)", r)
	}
	settle(t, &s)
	if s.Value() != 10 {
		t.Fatalf("settled at %v, want 10", s.Value())
	}

	// Bad values fall back to defaults rather than breaking the spring.
	s.SetConfig(SpringConfig{Stiffness: math.NaN(), Mass: -1, Damping: math.Inf(1)})
	if got := s.Config(); got.Stiffness != defaultSpringStiffness || got.Mass != defaultSpringMass {
		t.Fatalf("config after bad SetConfig = %+v", got)
	}
}
