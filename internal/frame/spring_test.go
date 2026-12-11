package frame

import (
	"image"
	"math"
	"testing"
	"time"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/motion"
	"github.com/chinmay-sawant/ownframe/internal/page"
)

const testFrame = time.Second / 60

// springHost is a minimal page: one display, a generation, and a record of
// the damage and frame requests the set made.
type springHost struct {
	d     *page.Display
	gen   uint64
	marks int // MarkRect calls
	last  image.Rectangle
	wants int
}

func (h *springHost) Display() *page.Display     { return h.d }
func (h *springHost) Generation() uint64         { return h.gen }
func (h *springHost) MarkRect(r image.Rectangle) { h.marks++; h.last = r }
func (h *springHost) WantFrameAt(at time.Time)   { h.wants++ }
func (h *springHost) redraw(d *page.Display)     { h.d, h.gen = d, h.gen+1 }
func (h *springHost) resetCounters()             { h.marks, h.wants = 0, 0 }
func newSpringHost() *springHost                 { return &springHost{d: springDisplay(), gen: 1} }
func (h *springHost) op(i int) *page.DisplayOp   { return &h.d.Ops[i] }
func newTestSet(h *springHost) *SpringSet        { return NewSpringSet(h, motion.SpringConfig{}) }
func stepFrames(s *SpringSet, from time.Time, n int) time.Time {
	for range n {
		from = from.Add(testFrame)
		s.Step(from)
	}

	return from
}

// springDisplay is a 400x200 canvas with a "knob" (one fill) and a "card"
// (a fill and a text run), each owned by a box with that id.
func springDisplay() *page.Display {
	return &page.Display{
		Width: 400, Height: 200,
		PointsPerPixel: 0.75, PixelPerPoint: 4.0 / 3,
		Ops: []layout.DisplayOp{
			{ID: 1, Kind: layout.DisplayOpFillRect, X: 10, Y: 10, W: 20, H: 10, R: 1, G: 1, B: 1, Alpha: 1},
			{ID: 2, Kind: layout.DisplayOpFillRect, X: 100, Y: 40, W: 80, H: 40, R: 1, G: 1, B: 1, Alpha: 0.5},
			{ID: 3, Kind: layout.DisplayOpFillRect, X: 110, Y: 50, W: 20, H: 10, R: 0, G: 0, B: 0},
		},
		Order: []int{0, 1, 2},
		Boxes: []layout.Box{
			{ID: "knob", ParentIndex: -1, OperationIDs: []uint64{1}},
			{ID: "card", ParentIndex: -1, OperationIDs: []uint64{2, 3}},
		},
	}
}

func poseOf(op *page.DisplayOp) mat6 { return baseOf(op) }

func within(a, b, eps float64) bool { return math.Abs(a-b) <= eps }

func TestSpringSetTranslatesToTargetAndReleases(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	if !s.Target("knob", SpringX, 24) {
		t.Fatal("Target did not find the knob")
	}
	if !s.Active() || s.Tracked() != 1 {
		t.Fatalf("active=%v tracked=%d, want a moving knob", s.Active(), s.Tracked())
	}
	now := time.Unix(100, 0)
	for i := 0; s.Active(); i++ {
		if i > 600 {
			t.Fatal("knob never settled")
		}
		now = now.Add(testFrame)
		s.Step(now)
	}
	// 24 CSS px = 18 points.
	m := poseOf(h.op(0))
	if m[4] != 24*0.75 || m[5] != 0 || m[0] != 1 {
		t.Fatalf("settled pose %v, want a pure 18pt x translation", m)
	}
	if s.Value("knob", SpringX) != 24 {
		t.Fatalf("value = %v, want 24", s.Value("knob", SpringX))
	}
	// Parked away from rest, so the set still holds it for the next Redraw.
	if s.Tracked() != 1 {
		t.Fatalf("tracked = %d, want the displaced knob kept", s.Tracked())
	}
	if s.Active() {
		t.Fatal("a settled set must not be active")
	}
	before := h.wants
	s.Step(now.Add(time.Hour))
	if h.wants != before {
		t.Fatal("a settled set requested another frame")
	}
}

func TestSpringSetRequestsFramesOnlyWhileMoving(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	s.Target("knob", SpringX, 40)
	if h.wants == 0 {
		t.Fatal("no frame requested for a moving spring")
	}
	now := stepFrames(s, time.Unix(1, 0), 600)
	if s.Active() {
		t.Fatal("still active after ten seconds")
	}
	h.resetCounters()
	stepFrames(s, now, 30)
	if h.wants != 0 || h.marks != 0 {
		t.Fatalf("idle set made %d frame requests and %d marks", h.wants, h.marks)
	}
}

func TestSpringSetMarksDamageAndNeverRelayouts(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	s.Target("card", SpringY, 30)
	stepFrames(s, time.Unix(1, 0), 20)
	if h.marks == 0 {
		t.Fatal("moving ops marked no damage")
	}
	if h.last.Empty() {
		t.Fatalf("empty damage rect %v", h.last)
	}
	if h.gen != 1 || s.Stats().Relayouts != 0 {
		t.Fatalf("generation %d, relayouts %d: springs must not lay out", h.gen, s.Stats().Relayouts)
	}
	// Hit-test boxes are layout, not presentation: they stay where layout put
	// them for the whole animation.
	if len(h.d.Boxes) != 2 || h.d.Boxes[1].ID != "card" {
		t.Fatal("display boxes changed")
	}
}

func TestSpringSetRetargetKeepsValueAndVelocity(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	s.Target("knob", SpringX, 100)
	stepFrames(s, time.Unix(1, 0), 8)
	value, velocity := s.Value("knob", SpringX), s.Velocity("knob", SpringX)
	if velocity == 0 {
		t.Fatal("test needs a spring in flight")
	}
	s.Target("knob", SpringX, -50)
	if s.Value("knob", SpringX) != value || s.Velocity("knob", SpringX) != velocity {
		t.Fatalf("retarget changed state: value %v -> %v, velocity %v -> %v",
			value, s.Value("knob", SpringX), velocity, s.Velocity("knob", SpringX))
	}
	// The op on screen moved with the spring, not to the new target.
	if got := poseOf(h.op(0))[4]; !within(got, value*0.75, 1e-9) {
		t.Fatalf("op translation %v, want %v", got, value*0.75)
	}
}

func TestSpringSetUnknownElementChangesNothing(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	if s.Target("nope", SpringX, 5) || s.Configure("nope", motion.SpringConfig{}) {
		t.Fatal("unknown id reported success")
	}
	if s.Target("knob", Channel(99), 5) {
		t.Fatal("unknown channel reported success")
	}
	if s.Tracked() != 0 || h.wants != 0 || h.marks != 0 {
		t.Fatal("a failed Target changed state")
	}
	empty := NewSpringSet(&springHost{}, motion.SpringConfig{})
	if empty.Target("knob", SpringX, 5) {
		t.Fatal("a page with no display reported success")
	}
}

func TestSpringSetNonFiniteTargetIsIgnored(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	s.Target("knob", SpringX, math.NaN())
	s.Target("knob", SpringX, math.Inf(1))
	stepFrames(s, time.Unix(1, 0), 5)
	if v := s.Value("knob", SpringX); v != 0 {
		t.Fatalf("value = %v after non-finite targets", v)
	}
}

func TestSpringSetScaleKeepsPaintedCenter(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	s.Target("card", SpringScale, 1.5)
	stepFrames(s, time.Unix(1, 0), 600)
	// The card's two ops span (100,40)-(180,80) in points: center (140, 60).
	for _, i := range []int{1, 2} {
		m := poseOf(h.op(i))
		if !within(m[0], 1.5, 1e-9) || !within(m[3], 1.5, 1e-9) {
			t.Fatalf("op %d scale = %v,%v, want 1.5", i, m[0], m[3])
		}
		cx, cy := m[0]*140+m[4], m[3]*60+m[5]
		if !within(cx, 140, 1e-9) || !within(cy, 60, 1e-9) {
			t.Fatalf("op %d moved the card center to (%v, %v)", i, cx, cy)
		}
	}
	// The knob was never targeted: still untouched.
	if m := poseOf(h.op(0)); m != (mat6{1, 0, 0, 1, 0, 0}) {
		t.Fatalf("untargeted knob transform %v", m)
	}
}

func TestSpringSetChannelsCompose(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	s.Target("card", SpringX, 40)
	s.Target("card", SpringScale, 2)
	stepFrames(s, time.Unix(1, 0), 600)
	m := poseOf(h.op(1))
	// Scale about (140,60) then translate by 30pt: x' = 2x - 140 + 30.
	if !within(m[0], 2, 1e-9) || !within(m[4], -140+30, 1e-9) {
		t.Fatalf("composed pose %v", m)
	}
}

func TestSpringSetRotatesAboutThePaintedCenter(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	s.Target("card", SpringRotate, 90)
	s.Target("card", SpringScale, 2)
	stepFrames(s, time.Unix(1, 0), 600)
	m := poseOf(h.op(1))
	// 90 degrees clockwise then a 2x scale: the basis vectors are (0, 2) and
	// (-2, 0), and the card center stays where it was.
	if !within(m[0], 0, 1e-9) || !within(m[1], 2, 1e-9) || !within(m[2], -2, 1e-9) || !within(m[3], 0, 1e-9) {
		t.Fatalf("rotated and scaled pose %v", m)
	}
	cx, cy := m[0]*140+m[2]*60+m[4], m[1]*140+m[3]*60+m[5]
	if !within(cx, 140, 1e-9) || !within(cy, 60, 1e-9) {
		t.Fatalf("rotation moved the card center to (%v, %v)", cx, cy)
	}
	s.Target("card", SpringRotate, 0)
	s.Target("card", SpringScale, 1)
	stepFrames(s, time.Unix(100, 0), 600)
	if m := poseOf(h.op(1)); m != (mat6{1, 0, 0, 1, 0, 0}) || s.Tracked() != 0 {
		t.Fatalf("rest pose %v with %d tracked, want identity and released", m, s.Tracked())
	}
}

func TestSpringSetOpacityMultipliesOwnAlpha(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	s.Target("card", SpringOpacity, 0.5)
	stepFrames(s, time.Unix(1, 0), 600)
	if got := h.op(1).Alpha; !within(got, 0.25, 1e-9) { // 0.5 own alpha * 0.5
		t.Fatalf("translucent op alpha = %v, want 0.25", got)
	}
	if got := h.op(2).Alpha; !within(got, 0.5, 1e-9) { // unset alpha reads as 1
		t.Fatalf("unset op alpha = %v, want 0.5", got)
	}
	s.Target("card", SpringOpacity, 1)
	stepFrames(s, time.Unix(100, 0), 600)
	if h.op(1).Alpha != 0.5 || h.op(2).Alpha != 0 {
		t.Fatalf("alpha not restored: %v and %v, want the original 0.5 and unset 0", h.op(1).Alpha, h.op(2).Alpha)
	}
	if s.Tracked() != 0 {
		t.Fatalf("tracked = %d, want the card released at its rest pose", s.Tracked())
	}
}

func TestSpringSetFullFadeStaysAboveUnset(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	s.Target("knob", SpringOpacity, 0)
	stepFrames(s, time.Unix(1, 0), 600)
	if a := h.op(0).Alpha; a <= 0 || a > 0.01 {
		t.Fatalf("hidden alpha = %v, want just above 0 (0 means unset)", a)
	}
}

func TestSpringSetPoseSurvivesRedraw(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	s.Target("knob", SpringX, 24)
	now := stepFrames(s, time.Unix(1, 0), 600)

	h.redraw(springDisplay()) // a fresh display at the laid-out pose
	if poseOf(h.op(0)) != (mat6{1, 0, 0, 1, 0, 0}) {
		t.Fatal("test display should start unmoved")
	}
	h.resetCounters()
	s.Step(now.Add(testFrame))
	if got := poseOf(h.op(0))[4]; got != 18 {
		t.Fatalf("after Redraw the knob is at %vpt, want its 18pt pose back", got)
	}
	if s.Stats().Rebinds != 1 {
		t.Fatalf("rebinds = %d, want 1", s.Stats().Rebinds)
	}
	if h.marks == 0 {
		t.Fatal("restoring the pose marked no damage")
	}
}

func TestSpringSetMotionContinuesAcrossRedraw(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	s.Target("knob", SpringX, 100)
	now := stepFrames(s, time.Unix(1, 0), 6)
	value, velocity := s.Value("knob", SpringX), s.Velocity("knob", SpringX)

	h.redraw(springDisplay())
	s.Step(now.Add(testFrame))
	if v := s.Value("knob", SpringX); v <= value {
		t.Fatalf("spring stalled across a Redraw: %v then %v", value, v)
	}
	if s.Velocity("knob", SpringX) == 0 || velocity == 0 {
		t.Fatal("velocity lost across a Redraw")
	}
	if got := poseOf(h.op(0))[4]; !within(got, s.Value("knob", SpringX)*0.75, 1e-9) {
		t.Fatalf("new op at %v, spring at %v", got, s.Value("knob", SpringX)*0.75)
	}
}

func TestSpringSetReleasesElementsThatVanish(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	s.Target("knob", SpringX, 50)
	d := springDisplay()
	d.Boxes = d.Boxes[1:] // the knob is gone after the Redraw
	h.redraw(d)
	s.Step(time.Unix(1, 0))
	if s.Tracked() != 0 {
		t.Fatalf("tracked = %d, want the vanished knob released", s.Tracked())
	}
}

func TestSpringSetReducedMotionSnaps(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	s.SetReducedMotion(true)
	s.Target("knob", SpringX, 24)
	if got := poseOf(h.op(0))[4]; got != 18 {
		t.Fatalf("reduced motion left the knob at %vpt, want 18", got)
	}
	if s.Active() || h.wants != 0 {
		t.Fatal("reduced motion asked for animation frames")
	}

	// Turning it on mid-flight settles the spring where it was headed.
	s.SetReducedMotion(false)
	s.Target("knob", SpringX, 100)
	stepFrames(s, time.Unix(1, 0), 4)
	s.SetReducedMotion(true)
	if s.Value("knob", SpringX) != 100 || s.Active() {
		t.Fatalf("value = %v active=%v, want an immediate settle at 100", s.Value("knob", SpringX), s.Active())
	}
}

func TestSpringSetPauseResumeKeepsState(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	s.Target("knob", SpringX, 100)
	now := stepFrames(s, time.Unix(1, 0), 6)
	value, velocity := s.Value("knob", SpringX), s.Velocity("knob", SpringX)

	s.SetPaused(true)
	h.resetCounters()
	s.Step(now.Add(time.Minute))
	if s.Value("knob", SpringX) != value || h.wants != 0 || s.Active() {
		t.Fatal("a paused set moved or asked for frames")
	}
	s.SetPaused(false)
	if !s.Active() {
		t.Fatal("resume did not reactivate the spring")
	}
	s.Step(now.Add(time.Minute + testFrame))
	s.Step(now.Add(time.Minute + 2*testFrame))
	if s.Velocity("knob", SpringX) == 0 || s.Value("knob", SpringX) <= value {
		t.Fatalf("resume lost motion: value %v->%v velocity %v->%v",
			value, s.Value("knob", SpringX), velocity, s.Velocity("knob", SpringX))
	}
	// The minute asleep was not played back: one frame later the spring has
	// moved a frame's worth, not run to its end.
	if s.Value("knob", SpringX) > value+30 {
		t.Fatalf("value jumped to %v after resume", s.Value("knob", SpringX))
	}
}

func TestSpringSetCancelFreezesAndForgets(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	s.Target("knob", SpringX, 100)
	now := stepFrames(s, time.Unix(1, 0), 6)
	frozen := poseOf(h.op(0))
	s.Cancel("knob")
	s.Cancel("knob") // twice is harmless
	stepFrames(s, now, 10)
	if s.Tracked() != 0 || poseOf(h.op(0)) != frozen {
		t.Fatal("a canceled element kept moving")
	}
}

func TestSpringSetOnSettledFiresOnce(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	var got []string
	s.OnSettled(func(id string) { got = append(got, id) })
	s.Target("knob", SpringX, 24)
	s.Target("card", SpringY, 10)
	stepFrames(s, time.Unix(1, 0), 600)
	if len(got) != 2 {
		t.Fatalf("settled callbacks = %v, want one each for knob and card", got)
	}
	stepFrames(s, time.Unix(100, 0), 60)
	if len(got) != 2 {
		t.Fatalf("settled callbacks repeated: %v", got)
	}
	// Retargeting onto the spot it already rests on settles at once.
	s.Target("knob", SpringX, 24)
	if len(got) != 3 || got[2] != "knob" {
		t.Fatalf("an immediate settle did not report: %v", got)
	}
}

func TestSpringSetRetargetAfterIdleHasNoJump(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	s.Target("knob", SpringX, 24)
	stepFrames(s, time.Unix(1, 0), 600)
	// Long idle: the next step must not integrate the whole gap.
	s.Target("knob", SpringX, 48)
	s.Step(time.Unix(1, 0).Add(time.Hour))
	if v := s.Value("knob", SpringX); v != 24 {
		t.Fatalf("first step after a long idle moved the knob to %v, want 24", v)
	}
	s.Step(time.Unix(1, 0).Add(time.Hour + testFrame))
	if v := s.Value("knob", SpringX); v <= 24 || v > 26 {
		t.Fatalf("second step = %v, want one frame of travel", v)
	}
}

func TestSpringSetConfigureChangesPhysics(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	s.Target("knob", SpringX, 100)
	stepFrames(s, time.Unix(1, 0), 4)
	value := s.Value("knob", SpringX)
	if !s.Configure("knob", motion.SpringFromDuration(200*time.Millisecond, 0)) {
		t.Fatal("Configure failed")
	}
	if s.Value("knob", SpringX) != value {
		t.Fatal("Configure changed the position")
	}
	stepFrames(s, time.Unix(2, 0), 120)
	if s.Active() || s.Value("knob", SpringX) != 100 {
		t.Fatalf("critically damped 200 ms spring: value %v active %v", s.Value("knob", SpringX), s.Active())
	}
}

func TestSpringSetStepAllocatesNothing(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	s.Target("card", SpringX, 400)
	s.Target("card", SpringScale, 3)
	now := time.Unix(1, 0)
	allocs := testing.AllocsPerRun(100, func() {
		now = now.Add(testFrame)
		s.Step(now)
		if !s.Active() {
			s.Target("card", SpringX, 0)
			s.Target("card", SpringX, 400)
		}
	})
	if allocs != 0 {
		t.Fatalf("an active spring frame allocated %v times, want 0", allocs)
	}
}

func BenchmarkSpringSetStep(b *testing.B) {
	h := newSpringHost()
	s := newTestSet(h)
	s.Target("card", SpringX, 400)
	s.Target("card", SpringScale, 3)
	now := time.Unix(1, 0)
	b.ReportAllocs()
	for i := range b.N {
		now = now.Add(testFrame)
		s.Step(now)
		if !s.Active() {
			s.Target("card", SpringX, float64(i&1)*400)
		}
	}
}

func TestSpringSetJumpPlacesWithoutMotion(t *testing.T) {
	h := newSpringHost()
	s := newTestSet(h)
	s.Target("knob", SpringX, 100)
	stepFrames(s, time.Unix(1, 0), 4)
	if !s.Jump("knob", SpringX, -60) {
		t.Fatal("Jump failed")
	}
	if s.Active() || s.Value("knob", SpringX) != -60 || s.Velocity("knob", SpringX) != 0 {
		t.Fatalf("jump left value=%v velocity=%v active=%v", s.Value("knob", SpringX), s.Velocity("knob", SpringX), s.Active())
	}
	if got := poseOf(h.op(0))[4]; got != -45 {
		t.Fatalf("op translation %vpt, want -45", got)
	}
	if s.Jump("nope", SpringX, 1) || s.Jump("knob", SpringX, math.NaN()) || s.Jump("knob", Channel(9), 1) {
		t.Fatal("an invalid jump reported success")
	}
	// A jump back to rest releases the element.
	s.Jump("knob", SpringX, 0)
	if s.Tracked() != 0 {
		t.Fatalf("tracked = %d, want release at rest", s.Tracked())
	}
}

func TestMarginAndPaddingChannelsUsePixelRestBand(t *testing.T) {
	t.Parallel()
	for ch := SpringMarginTop; ch <= SpringPaddingLeft; ch++ {
		cfg := ch.config(motion.SpringConfig{})
		if cfg.RestDelta != 0.05 || cfg.RestSpeed != 0.5 {
			t.Fatalf("channel %d config = %+v, want pixel band (RestDelta=0.05, RestSpeed=0.5)", ch, cfg)
		}
	}
}
