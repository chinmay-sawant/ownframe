package ownframe_test

import (
	"testing"

	"github.com/chinmay-sawant/ownframe"
)

const springSiblingsHTML = `<html><body style="margin:0"><div style="display:flex;width:600px;height:80px;align-items:flex-start">
<div id="a" style="width:100px;height:30px;background:#2563eb"></div>
<div id="b" style="width:100px;height:30px;background:#dc2626"></div>
<div id="c" style="width:40px;height:30px;background:#16a34a"></div></div></body></html>`

// The engine relays out one element per call and starts from the declared page,
// so two sprung siblings in one container cannot both hold their size. The set
// says so through Err and settles instead of relaying out forever. Which of the
// two the page put back depends on which was laid out last, so each is tried as
// the one that stays: whichever was put back must apply the same target again
// when it is alone.
func TestSpringLayoutOnTwoSiblingsReportsTheSharedContainer(t *testing.T) {
	for _, keep := range []struct {
		id, other string
		delta, w  float64
	}{
		{"a", "b", 60, 160},
		{"b", "a", 30, 130},
	} {
		t.Run(keep.id, func(t *testing.T) {
			p, err := ownframe.New(ownframe.Config{HTML: springSiblingsHTML, Width: 700, Height: 200})
			if err != nil {
				t.Fatal(err)
			}
			if err := p.Redraw(t.Context()); err != nil {
				t.Fatal(err)
			}
			s := fastSprings(p)
			s.WidthTo("a", 60)
			s.WidthTo("b", 30)
			tickUntilIdle(t, p, s)
			if s.Err() == nil {
				a, b := boxOf(t, p, "a"), boxOf(t, p, "b")
				t.Fatalf("two sprung siblings were not reported (a=%v wide, b=%v wide)", a.W, b.W)
			}
			if s.Active() {
				t.Fatal("springs kept asking for frames after the conflict")
			}
			// Alone, either one holds.
			s.Cancel(keep.other)
			if err := p.Redraw(t.Context()); err != nil {
				t.Fatal(err)
			}
			s.WidthTo(keep.id, keep.delta)
			if s.Err() != nil {
				t.Fatalf("a new target should clear the error, got %v", s.Err())
			}
			tickUntilIdle(t, p, s)
			if got := boxOf(t, p, keep.id); !near(got.W, keep.w) {
				t.Fatalf("%s alone is %v wide, want %v", keep.id, got.W, keep.w)
			}
		})
	}
}

// Elements in different containers do not interfere.
func TestSpringLayoutInSeparateContainersHoldsBoth(t *testing.T) {
	p := newHeightPage(t)
	s := fastSprings(p)
	s.HeightTo("panel", 40)
	s.WidthTo("pad", 50)
	tickUntilIdle(t, p, s)
	if err := s.Err(); err != nil {
		t.Fatalf("separate containers were reported as shared: %v", err)
	}
	if h := boxOf(t, p, "panel").H; !near(h, 100) {
		t.Fatalf("panel is %v tall, want 100", h)
	}
	if w := boxOf(t, p, "pad").W; !near(w, 174) {
		t.Fatalf("pad is %v wide, want 174", w)
	}
}
