package ownframe_test

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

// A column holds a panel and a marker under it, and a padded, bordered box (a
// border box of 124 x 64 around a CSS size of 100 x 40) sits beside a marker in
// a row.
const springHeightHTML = `<html><body style="margin:0">
<div style="display:flex;flex-direction:column;width:200px;height:300px">
<div id="panel" style="width:100px;height:60px;background:#2563eb"></div>
<div id="below" style="width:100px;height:30px;background:#dc2626"></div>
</div>
<div style="position:relative;display:flex;align-items:flex-start;width:500px;height:200px">
<div id="pad" style="width:100px;height:40px;padding:10px;border:2px solid #000;background:#16a34a"></div>
<div id="side" style="width:40px;height:30px;background:#ea580c"></div>
</div>
</body></html>`

func newHeightPage(t *testing.T) *ownframe.Page {
	t.Helper()
	p, err := ownframe.New(ownframe.Config{HTML: springHeightHTML, Width: 700, Height: 700})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}

	return p
}

func boxOf(t *testing.T, p *ownframe.Page, id string) ownframe.Box {
	t.Helper()
	b, ok := p.BoxByID(id)
	if !ok {
		t.Fatalf("no box %q", id)
	}

	return b
}

func near(a, b float64) bool { return math.Abs(a-b) <= 0.1 }

func fastSprings(p *ownframe.Page) *ownframe.Springs {
	return ownframe.NewSprings(p, ownframe.SpringFromDuration(120*time.Millisecond, 0))
}

func TestSpringHeightGrowsTheElementAndReflowsSiblings(t *testing.T) {
	p := newHeightPage(t)
	s := fastSprings(p)
	if !s.HeightTo("panel", 70) {
		t.Fatal("HeightTo did not find the panel")
	}
	tickUntilIdle(t, p, s)
	if h := boxOf(t, p, "panel").H; !near(h, 130) {
		t.Fatalf("panel is %v tall, want 130", h)
	}
	if y := boxOf(t, p, "below").Y; !near(y, 130) {
		t.Fatalf("the marker sits at y=%v, want 130: it did not reflow", y)
	}
	if st := s.Stats(); st.Relayouts == 0 {
		t.Fatalf("no relayout was counted: %+v", st)
	}
	if err := s.Err(); err != nil {
		t.Fatalf("the engine refused the height: %v", err)
	}

	s.HeightTo("panel", 0)
	tickUntilIdle(t, p, s)
	if h, y := boxOf(t, p, "panel").H, boxOf(t, p, "below").Y; !near(h, 60) || !near(y, 60) {
		t.Fatalf("after returning panel is %v tall and the marker at %v, want 60 and 60", h, y)
	}
	if s.Tracked() != 0 {
		t.Fatalf("tracked = %d, want the panel released at its rest height", s.Tracked())
	}
}

func TestSpringHeightNeverGoesNegative(t *testing.T) {
	p := newHeightPage(t)
	s := fastSprings(p)
	s.HeightTo("panel", -500)
	tickUntilIdle(t, p, s)
	if h := boxOf(t, p, "panel").H; h < 0 || h > 0.5 {
		t.Fatalf("panel is %v tall, want 0", h)
	}
}

// The override sets the CSS size, which a content-box element draws inside its
// padding and border. A spring that read the 124 x 64 border box as a CSS size
// would grow the element by its padding the moment it started, even at a delta
// of zero. The delta is on the border box.
func TestSpringLayoutDeltasAreMeasuredOnTheBorderBox(t *testing.T) {
	for _, tc := range []struct {
		name   string
		target func(*ownframe.Springs) bool
		w, h   float64
	}{
		{"width 0", func(s *ownframe.Springs) bool { return s.WidthTo("pad", 0) }, 124, 64},
		{"height 0", func(s *ownframe.Springs) bool { return s.HeightTo("pad", 0) }, 124, 64},
		{"width +50", func(s *ownframe.Springs) bool { return s.WidthTo("pad", 50) }, 174, 64},
		{"height +50", func(s *ownframe.Springs) bool { return s.HeightTo("pad", 50) }, 124, 114},
	} {
		p := newHeightPage(t)
		s := fastSprings(p)
		if !tc.target(s) {
			t.Fatalf("%s: target refused", tc.name)
		}
		tickUntilIdle(t, p, s)
		if b := boxOf(t, p, "pad"); !near(b.W, tc.w) || !near(b.H, tc.h) {
			t.Errorf("%s: box is %v x %v, want %v x %v", tc.name, b.W, b.H, tc.w, tc.h)
		}
		if side := boxOf(t, p, "side"); !near(side.X, tc.w) {
			t.Errorf("%s: the marker sits at x=%v, want %v", tc.name, side.X, tc.w)
		}
	}
}

// The engine keeps no override between calls, so a height spring that moved
// after the width settled must carry the width, not drop it.
func TestSpringWidthAndHeightShareOneRelayoutAndKeepEachOther(t *testing.T) {
	p := newHeightPage(t)
	s := fastSprings(p)
	s.WidthTo("pad", 60)
	tickUntilIdle(t, p, s)
	s.HeightTo("pad", 30)
	tickUntilIdle(t, p, s)
	if b := boxOf(t, p, "pad"); !near(b.W, 184) || !near(b.H, 94) {
		t.Fatalf("pad is %v x %v after a width then a height, want 184 x 94", b.W, b.H)
	}

	p = newHeightPage(t)
	s = fastSprings(p)
	s.WidthTo("pad", 60)
	s.HeightTo("pad", 30)
	tickUntilIdle(t, p, s)
	if b := boxOf(t, p, "pad"); !near(b.W, 184) || !near(b.H, 94) {
		t.Fatalf("pad is %v x %v with both together, want 184 x 94", b.W, b.H)
	}
	// Every frame that moves either spring costs one relayout for the element,
	// not one per property. Two relayouts a frame would show as about twice the
	// steps. Frames below the size epsilon cost none, so relayouts stay under
	// steps. Counting against this run's own steps keeps the check off the wall
	// clock, where two timed runs differ by a few frames.
	st := s.Stats()
	if st.Relayouts > st.Steps {
		t.Fatalf("width and height together took %d relayouts in %d steps: they did not share", st.Relayouts, st.Steps)
	}
}

func TestSpringHeightKeepsAnotherElementsPoseOnce(t *testing.T) {
	p := newHeightPage(t)
	s := fastSprings(p)
	s.MoveTo("below", 40, 0)
	s.HeightTo("panel", 40)
	tickUntilIdle(t, p, s)
	// 40 CSS pixels is 30 points; applying the carried pose again would show 60.
	if m := elementOps(t, p, "below")[0].Transform(); math.Abs(m.E-30) > 1e-6 {
		t.Fatalf("the marker is at %vpt after a sibling's relayout, want 30", m.E)
	}
}

func TestSpringHeightSurvivesARedraw(t *testing.T) {
	p := newHeightPage(t)
	s := fastSprings(p)
	s.HeightTo("panel", 40)
	tickUntilIdle(t, p, s)
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if err := p.Testing().Tick(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	tickUntilIdle(t, p, s)
	if h := boxOf(t, p, "panel").H; !near(h, 100) {
		t.Fatalf("panel is %v tall after a redraw, want the sprung 100", h)
	}
	s.HeightTo("panel", 0)
	tickUntilIdle(t, p, s)
	if h := boxOf(t, p, "panel").H; !near(h, 60) {
		t.Fatalf("panel is %v tall after returning, want 60", h)
	}
}

func TestSpringHeightInsideAnAbsoluteBoxIsReportedNotRetried(t *testing.T) {
	const html = `<html><body style="margin:0"><div style="position:absolute;left:10px;top:10px"><div id="bar" style="width:100px;height:30px;background:#2563eb"></div></div></body></html>`
	p, err := ownframe.New(ownframe.Config{HTML: html, Width: 320, Height: 220})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}
	s := fastSprings(p)
	if !s.HeightTo("bar", 50) {
		t.Fatal("HeightTo did not find the bar")
	}
	tickUntilIdle(t, p, s)
	if s.Err() == nil {
		t.Fatal("the refused relayout was not reported")
	}
	if err := p.Testing().Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s.Active() {
		t.Fatal("springs kept asking for frames after the engine refused the height")
	}
}

// The first relayout of a padded element measures its padding and border and
// corrects the size before any frame is drawn, so the box never shows the size
// a spring that ignored padding would have given it.
func TestSpringLayoutNeverPaintsTheUncorrectedSize(t *testing.T) {
	p := newHeightPage(t)
	s := fastSprings(p)
	s.WidthTo("pad", 0)
	s.HeightTo("pad", 0)
	for i := 0; s.Active() || i < 4; i++ {
		if i > 600 {
			t.Fatal("springs never settled")
		}
		time.Sleep(5 * time.Millisecond)
		if err := p.Testing().Tick(context.Background()); err != nil {
			t.Fatal(err)
		}
		if b := boxOf(t, p, "pad"); !near(b.W, 124) || !near(b.H, 64) {
			t.Fatalf("tick %d: the box is %v x %v, want 124 x 64 on every frame", i, b.W, b.H)
		}
	}
}
