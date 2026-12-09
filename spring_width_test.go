package ownframe_test

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

const springWidthHTML = `<html><body style="margin:0;background:#fff">
<div style="display:flex;width:400px;height:30px">
<div id="bar" style="width:100px;height:30px;background:#2563eb"></div>
<div id="next" style="width:40px;height:30px;background:#dc2626"></div>
</div>
<div id="card" style="position:absolute;left:10px;top:100px;width:60px;height:30px;background:#16a34a">{{.Label}}</div>
</body></html>`

func newWidthPage(t *testing.T) *ownframe.Page {
	t.Helper()
	p, err := ownframe.New(ownframe.Config{HTML: springWidthHTML, Width: 320, Height: 220})
	if err != nil {
		t.Fatal(err)
	}
	p.SetData(map[string]string{"Label": "one"})
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}

	return p
}

// tickUntilIdle drives real page ticks until the springs stop asking for work.
func tickUntilIdle(t *testing.T, p *ownframe.Page, s *ownframe.Springs) {
	t.Helper()
	for i := 0; s.Active(); i++ {
		if i > 600 {
			t.Fatal("springs never settled")
		}
		time.Sleep(5 * time.Millisecond)
		if err := p.Testing().Tick(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
}

func boxX(t *testing.T, p *ownframe.Page, id string) (x, w float64) {
	t.Helper()
	b, ok := p.BoxByID(id)
	if !ok {
		t.Fatalf("no box %q", id)
	}

	return b.X, b.W
}

func TestSpringWidthGrowsTheElementAndReflowsSiblings(t *testing.T) {
	p := newWidthPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringFromDuration(120*time.Millisecond, 0))
	if !s.WidthTo("bar", 80) {
		t.Fatal("WidthTo did not find the bar")
	}
	tickUntilIdle(t, p, s)
	if _, w := boxX(t, p, "bar"); math.Abs(w-180) > 0.1 {
		t.Fatalf("bar is %v wide, want 180", w)
	}
	if x, _ := boxX(t, p, "next"); math.Abs(x-180) > 0.1 {
		t.Fatalf("the sibling sits at %v, want 180: it did not reflow", x)
	}
	if st := s.Stats(); st.Relayouts == 0 {
		t.Fatalf("no relayout was counted: %+v", st)
	}

	s.WidthTo("bar", 0)
	tickUntilIdle(t, p, s)
	if _, w := boxX(t, p, "bar"); math.Abs(w-100) > 0.1 {
		t.Fatalf("bar is %v wide after returning, want 100", w)
	}
	if x, _ := boxX(t, p, "next"); math.Abs(x-100) > 0.1 {
		t.Fatalf("the sibling sits at %v after returning, want 100", x)
	}
	if s.Tracked() != 0 {
		t.Fatalf("tracked = %d, want the bar released at its rest width", s.Tracked())
	}
}

func TestSpringWidthKeepsAnotherElementsPoseOnce(t *testing.T) {
	p := newWidthPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringFromDuration(120*time.Millisecond, 0))
	s.MoveTo("card", 40, 0)
	s.WidthTo("bar", 80)
	tickUntilIdle(t, p, s)
	// 40 CSS pixels is 30 points. A relayout that carried the pose and then had
	// it applied again would show 60.
	if m := elementOps(t, p, "card")[0].Transform(); math.Abs(m.E-30) > 1e-6 {
		t.Fatalf("card is at %vpt after a sibling's relayout, want 30", m.E)
	}
}

func TestSpringWidthSurvivesARedraw(t *testing.T) {
	p := newWidthPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringFromDuration(120*time.Millisecond, 0))
	s.WidthTo("bar", 80)
	tickUntilIdle(t, p, s)

	p.SetData(map[string]string{"Label": "two"}) // a new source lays the bar out at 100 again
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}
	// The window ticks after a redraw, and the springs notice the new display on
	// that tick even though nothing was moving.
	for range 3 {
		if err := p.Testing().Tick(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	tickUntilIdle(t, p, s)
	if _, w := boxX(t, p, "bar"); math.Abs(w-180) > 0.1 {
		t.Fatalf("bar is %v wide after a redraw, want the sprung 180", w)
	}
	// The delta is still measured from the declared width, not from 180.
	s.WidthTo("bar", 0)
	tickUntilIdle(t, p, s)
	if _, w := boxX(t, p, "bar"); math.Abs(w-100) > 0.1 {
		t.Fatalf("bar is %v wide after returning, want 100", w)
	}
}

func TestSpringWidthNeverGoesNegative(t *testing.T) {
	p := newWidthPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringFromDuration(120*time.Millisecond, 0))
	s.WidthTo("bar", -500)
	tickUntilIdle(t, p, s)
	if _, w := boxX(t, p, "bar"); w < 0 || w > 0.5 {
		t.Fatalf("bar is %v wide, want 0", w)
	}
}

func TestSpringWidthPaintChannelsStayRelayoutFree(t *testing.T) {
	p := newWidthPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringFromDuration(120*time.Millisecond, 0))
	s.MoveTo("card", 40, 0)
	tickUntilIdle(t, p, s)
	if st := s.Stats(); st.Relayouts != 0 {
		t.Fatalf("a paint spring caused %d relayouts", st.Relayouts)
	}
}
