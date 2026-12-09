package ownframe_test

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

const springHTML = `<html><body style="margin:0;background:#fff">
<div id="card" style="position:absolute;left:40px;top:40px;width:120px;height:60px;background:#2563eb;color:#fff">{{.Label}}</div>
<div id="knob" style="position:absolute;left:40px;top:140px;width:30px;height:30px;background:#16a34a"></div>
</body></html>`

const springFrame = time.Second / 60

func newSpringPage(t *testing.T) *ownframe.Page {
	t.Helper()
	p, err := ownframe.New(ownframe.Config{HTML: springHTML, Width: 320, Height: 220})
	if err != nil {
		t.Fatal(err)
	}
	p.SetData(map[string]string{"Label": "Card"})
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}
	p.Probe().TakeDirty()

	return p
}

// elementOps returns the retained ops the element id painted.
func elementOps(t *testing.T, p *ownframe.Page, id string) []*ownframe.DisplayOp {
	t.Helper()
	d := p.Probe().Display()
	if d == nil {
		t.Fatal("page has no display list")
	}
	for _, b := range d.Boxes {
		if b.ID != id {
			continue
		}
		var out []*ownframe.DisplayOp
		for i := range d.Ops {
			for _, want := range b.OperationIDs {
				if d.Ops[i].ID == want {
					out = append(out, &d.Ops[i])
				}
			}
		}
		if len(out) == 0 {
			t.Fatalf("element %q painted no ops", id)
		}

		return out
	}
	t.Fatalf("no element %q", id)

	return nil
}

// runSprings steps springs on a fake clock until they settle.
func runSprings(t *testing.T, s *ownframe.Springs, now time.Time) time.Time {
	t.Helper()
	for i := 0; s.Active(); i++ {
		if i > 1200 {
			t.Fatal("springs never settled")
		}
		now = now.Add(springFrame)
		s.Step(now)
	}

	return now
}

func TestSpringsMoveWithoutRelayoutOrBoxChange(t *testing.T) {
	p := newSpringPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	boxesBefore := fmt.Sprintf("%+v", p.Boxes()) // a value snapshot, not an alias
	genBefore := p.Probe().Generation()
	pngBefore := p.Probe().PNG()

	if !s.MoveTo("card", 60, 20) {
		t.Fatal("MoveTo did not find the card")
	}
	if !s.Active() {
		t.Fatal("a spring toward a new target must be active")
	}
	if at := p.Testing().NextFrameAt(); at.IsZero() {
		t.Fatal("an active spring asked the window for no frame")
	}

	now := time.Unix(100, 0)
	for range 8 {
		now = now.Add(springFrame)
		s.Step(now)
	}
	if got := p.Probe().PNG(); bytes.Equal(got, pngBefore) {
		t.Fatal("the picture did not change while the card moved")
	}
	if _, dirty := p.Probe().TakeDirty(); !dirty {
		t.Fatal("moving springs left no damage for the window")
	}

	runSprings(t, s, now)
	m := elementOps(t, p, "card")[0].Transform()
	// 60 and 20 CSS px are 45 and 15 points.
	if math.Abs(m.E-45) > 1e-9 || math.Abs(m.F-15) > 1e-9 {
		t.Fatalf("settled translation (%v, %v)pt, want (45, 15)", m.E, m.F)
	}
	if p.Probe().Generation() != genBefore {
		t.Fatal("springs caused a relayout or redraw")
	}
	if s.Stats().Relayouts != 0 {
		t.Fatalf("relayouts = %d, want 0", s.Stats().Relayouts)
	}
	if boxesAfter := fmt.Sprintf("%+v", p.Boxes()); boxesAfter != boxesBefore {
		t.Fatalf("hit-test boxes changed:\n%s\n%s", boxesBefore, boxesAfter)
	}
	// A settled set asks for nothing more.
	p.Testing().NextFrameAt()
	s.Step(now.Add(time.Hour))
	if at := p.Testing().NextFrameAt(); !at.IsZero() {
		t.Fatalf("a settled spring still asks for a frame at %v", at)
	}
}

func TestSpringsReturnToRestRestoresThePicture(t *testing.T) {
	p := newSpringPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	pngBefore := p.Probe().PNG()

	s.MoveTo("knob", 100, 0)
	s.ScaleTo("knob", 2)
	s.FadeTo("knob", 0.5)
	now := runSprings(t, s, time.Unix(1, 0))
	if bytes.Equal(p.Probe().PNG(), pngBefore) {
		t.Fatal("the picture did not change")
	}
	if s.Tracked() != 1 {
		t.Fatalf("tracked = %d, want the displaced knob held", s.Tracked())
	}

	s.MoveTo("knob", 0, 0)
	s.ScaleTo("knob", 1)
	s.FadeTo("knob", 1)
	runSprings(t, s, now)
	if s.Tracked() != 0 {
		t.Fatalf("tracked = %d, want the knob released at rest", s.Tracked())
	}
	if !bytes.Equal(p.Probe().PNG(), pngBefore) {
		t.Fatal("the picture at rest differs from the original")
	}
}

func TestSpringsPoseSurvivesRedraw(t *testing.T) {
	ctx := context.Background()
	p := newSpringPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	s.MoveTo("card", 50, 0)
	now := runSprings(t, s, time.Unix(1, 0))

	// New data makes the redraw build a fresh display at the laid-out pose.
	p.SetData(map[string]string{"Label": "Card!"})
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	if m := elementOps(t, p, "card")[0].Transform(); m.E != 0 {
		t.Fatalf("test needs the redrawn card at its laid-out place, got %vpt", m.E)
	}
	s.Step(now.Add(springFrame))
	if m := elementOps(t, p, "card")[0].Transform(); math.Abs(m.E-37.5) > 1e-9 {
		t.Fatalf("after the Redraw the card is at %vpt, want its sprung 37.5", m.E)
	}
	if s.Stats().Rebinds != 1 {
		t.Fatalf("rebinds = %d, want 1", s.Stats().Rebinds)
	}

	// Reference: the same page and data, with the pose set without any Redraw
	// in between. The two pictures must match.
	ref := newSpringPage(t)
	ref.SetData(map[string]string{"Label": "Card!"})
	if err := ref.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	rs := ownframe.NewSprings(ref, ownframe.SpringConfig{})
	rs.MoveTo("card", 50, 0)
	runSprings(t, rs, time.Unix(1, 0))
	if !bytes.Equal(p.Probe().PNG(), ref.Probe().PNG()) {
		t.Fatal("the redrawn page differs from the reference at the same pose")
	}
}

func TestSpringsRetargetKeepsVelocity(t *testing.T) {
	p := newSpringPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	s.Target("card", ownframe.SpringX, 200)
	now := time.Unix(1, 0)
	for range 10 {
		now = now.Add(springFrame)
		s.Step(now)
	}
	value, velocity := s.Value("card", ownframe.SpringX), s.Velocity("card", ownframe.SpringX)
	if velocity == 0 || value == 0 {
		t.Fatal("test needs a spring in flight")
	}
	s.Target("card", ownframe.SpringX, -100)
	if s.Value("card", ownframe.SpringX) != value || s.Velocity("card", ownframe.SpringX) != velocity {
		t.Fatal("retarget reset position or velocity")
	}
}

func TestSpringsReducedMotionIsImmediate(t *testing.T) {
	p := newSpringPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	s.SetReducedMotion(true)
	if !s.ReducedMotion() {
		t.Fatal("ReducedMotion not reported")
	}
	p.Testing().NextFrameAt()
	s.MoveTo("card", 60, 0)
	if m := elementOps(t, p, "card")[0].Transform(); math.Abs(m.E-45) > 1e-9 {
		t.Fatalf("reduced motion left the card at %vpt, want 45", m.E)
	}
	if s.Active() {
		t.Fatal("reduced motion left a spring active")
	}
	if at := p.Testing().NextFrameAt(); !at.IsZero() {
		t.Fatal("reduced motion asked for animation frames")
	}
}

func TestSpringsPauseResumeAndCancel(t *testing.T) {
	p := newSpringPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	s.Target("card", ownframe.SpringX, 200)
	now := time.Unix(1, 0)
	for range 6 {
		now = now.Add(springFrame)
		s.Step(now)
	}
	value := s.Value("card", ownframe.SpringX)

	s.SetPaused(true)
	if !s.Paused() || s.Active() {
		t.Fatal("pause not reported")
	}
	s.Step(now.Add(time.Minute))
	if s.Value("card", ownframe.SpringX) != value {
		t.Fatal("a paused spring moved")
	}
	s.SetPaused(false)
	now = now.Add(time.Minute)
	s.Step(now.Add(springFrame))
	s.Step(now.Add(2 * springFrame))
	if v := s.Value("card", ownframe.SpringX); v <= value || v > value+60 {
		t.Fatalf("value %v after resume from %v, want one frame or two of travel", v, value)
	}

	s.Cancel("card")
	frozen := s.Value("card", ownframe.SpringX)
	if s.Tracked() != 0 || frozen != 0 {
		t.Fatalf("a canceled element is still tracked (%d) or reports %v", s.Tracked(), frozen)
	}
}

func TestSpringsOnSettled(t *testing.T) {
	p := newSpringPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	var settled []string
	s.OnSettled(func(id string) { settled = append(settled, id) })
	s.MoveTo("knob", 30, 0)
	runSprings(t, s, time.Unix(1, 0))
	if len(settled) != 1 || settled[0] != "knob" {
		t.Fatalf("settled = %v, want [knob]", settled)
	}
}

func TestSpringsUnknownAndNilAreSafe(t *testing.T) {
	p := newSpringPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	if s.Target("missing", ownframe.SpringX, 5) || s.MoveTo("missing", 1, 1) || s.Configure("missing", ownframe.SpringConfig{}) {
		t.Fatal("an unknown element reported success")
	}
	if s.Target("card", ownframe.SpringProperty(200), 5) {
		t.Fatal("an unknown property reported success")
	}
	for name, sp := range map[string]*ownframe.Springs{"nil page": ownframe.NewSprings(nil, ownframe.SpringConfig{}), "nil springs": nil} {
		if sp.Target("card", ownframe.SpringX, 5) || sp.Active() || sp.Tracked() != 0 || sp.Paused() || sp.ReducedMotion() {
			t.Fatalf("%s: reported activity", name)
		}
		sp.Step(time.Now())
		sp.Cancel("card")
		sp.SetPaused(true)
		sp.SetReducedMotion(true)
		sp.OnSettled(nil)
		if sp.Value("card", ownframe.SpringScale) != 1 || sp.Velocity("card", ownframe.SpringX) != 0 {
			t.Fatalf("%s: wrong rest values", name)
		}
		if sp.Stats() != (ownframe.SpringStats{}) {
			t.Fatalf("%s: stats not zero", name)
		}
		sp.Close()
	}
}

func TestSpringsStepWithThePageTickWithoutRegisteringOne(t *testing.T) {
	p := newSpringPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	if p.Probe().Ticking() {
		t.Fatal("springs must not register a frame callback: that would keep the window polling")
	}
	s.MoveTo("card", 60, 0)
	ctx := context.Background()
	if err := p.Testing().Tick(ctx); err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
	if err := p.Testing().Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if v := s.Value("card", ownframe.SpringX); v <= 0 || v >= 60 {
		t.Fatalf("value = %v after two page ticks, want it moving toward 60", v)
	}
	if at := p.Testing().NextFrameAt(); at.IsZero() {
		t.Fatal("a moving spring asked for no frame")
	}

	// The app's own tick still works beside the springs.
	var calls int
	p.SetTick(func(context.Context) error { calls++; return nil })
	if err := p.Testing().Tick(ctx); err != nil || calls != 1 {
		t.Fatalf("app tick err=%v calls=%d", err, calls)
	}

	// Close detaches the springs from the tick.
	s.Close()
	s.Close()
	value := s.Value("card", ownframe.SpringX)
	time.Sleep(20 * time.Millisecond)
	if err := p.Testing().Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if s.Value("card", ownframe.SpringX) != value {
		t.Fatal("closed springs kept stepping")
	}
}

func TestSpringFromDurationReachesPublicAPI(t *testing.T) {
	cfg := ownframe.SpringFromDuration(300*time.Millisecond, 0)
	if cfg.Stiffness <= 0 || cfg.Damping <= 0 || cfg.Mass != 1 {
		t.Fatalf("config = %+v", cfg)
	}
	p := newSpringPage(t)
	s := ownframe.NewSprings(p, cfg)
	s.Target("card", ownframe.SpringY, 40)
	runSprings(t, s, time.Unix(1, 0))
	if got := s.Value("card", ownframe.SpringY); got != 40 {
		t.Fatalf("value = %v, want 40", got)
	}
}

func TestSpringsJumpStartsInAnOffsetPose(t *testing.T) {
	p := newSpringPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	if !s.Jump("card", ownframe.SpringX, -200) || !s.Jump("card", ownframe.SpringOpacity, 0) {
		t.Fatal("Jump did not find the card")
	}
	if s.Active() {
		t.Fatal("a jump must not animate")
	}
	if m := elementOps(t, p, "card")[0].Transform(); math.Abs(m.E+150) > 1e-9 {
		t.Fatalf("card at %vpt, want -150", m.E)
	}
	s.MoveTo("card", 0, 0)
	s.FadeTo("card", 1)
	runSprings(t, s, time.Unix(1, 0))
	if m := elementOps(t, p, "card")[0].Transform(); m.E != 0 {
		t.Fatalf("card did not slide home, at %vpt", m.E)
	}
	var nilSprings *ownframe.Springs
	if nilSprings.Jump("card", ownframe.SpringX, 1) {
		t.Fatal("nil springs reported success")
	}
}

func TestSpringsRotateToTurnsTheElementAndComesHome(t *testing.T) {
	p := newSpringPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	if !s.RotateTo("card", 90) {
		t.Fatal("RotateTo did not find the card")
	}
	runSprings(t, s, time.Unix(1, 0))
	if got := s.Value("card", ownframe.SpringRotate); math.Abs(got-90) > 0.1 {
		t.Fatalf("rotation rests at %v, want 90", got)
	}
	if m := elementOps(t, p, "card")[0].Transform(); math.Abs(m.B-1) > 1e-6 || math.Abs(m.C+1) > 1e-6 {
		t.Fatalf("card transform %+v, want a quarter turn", m)
	}
	s.RotateTo("card", 0)
	runSprings(t, s, time.Unix(100, 0))
	if m := elementOps(t, p, "card")[0].Transform(); m.A != 1 || m.B != 0 || m.E != 0 {
		t.Fatalf("card did not turn home: %+v", m)
	}
	var nilSprings *ownframe.Springs
	if nilSprings.RotateTo("card", 1) {
		t.Fatal("nil springs reported success")
	}
}
