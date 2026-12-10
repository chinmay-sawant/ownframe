package ownframe_test

import (
	"testing"

	"github.com/chinmay-sawant/ownframe"
)

const springSiblingsHTML = `<html><body style="margin:0"><div style="display:flex;width:600px;height:80px;align-items:flex-start">
<div id="a" style="width:100px;height:30px;background:#2563eb"></div>
<div id="b" style="width:100px;height:30px;background:#dc2626"></div>
<div id="c" style="width:40px;height:30px;background:#16a34a"></div></div></body></html>`

func newSiblingsPage(t *testing.T) *ownframe.Page {
	t.Helper()
	p, err := ownframe.New(ownframe.Config{HTML: springSiblingsHTML, Width: 700, Height: 200})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(t.Context()); err != nil {
		t.Fatal(err)
	}

	return p
}

// Two sprung siblings in one container hold both sizes: the set sends every
// size through one engine relayout per frame, so neither is put back at its
// declared size. The third sibling reflows after both.
func TestSpringLayoutOnTwoSiblingsHoldsBoth(t *testing.T) {
	p := newSiblingsPage(t)
	s := fastSprings(p)
	s.WidthTo("a", 60)
	s.WidthTo("b", 30)
	tickUntilIdle(t, p, s)
	if err := s.Err(); err != nil {
		t.Fatalf("two sprung siblings were reported: %v", err)
	}
	a, b, c := boxOf(t, p, "a"), boxOf(t, p, "b"), boxOf(t, p, "c")
	if !near(a.W, 160) || !near(b.W, 130) {
		t.Fatalf("a=%v wide, b=%v wide, want 160 and 130", a.W, b.W)
	}
	if !near(b.X, a.X+a.W) || !near(c.X, b.X+b.W) {
		t.Fatalf("siblings did not reflow after both: a.X=%v b.X=%v c.X=%v", a.X, b.X, c.X)
	}
	// One relayout per frame, not one per element: counted by frames that moved
	// a size, so two moving siblings never cost more than one relayout each frame.
	if st := s.Stats(); st.Relayouts == 0 || st.Relayouts > st.Steps {
		t.Fatalf("relayouts = %d for %d steps, want at most one per step", st.Relayouts, st.Steps)
	}
	if s.Active() {
		t.Fatal("springs kept asking for frames after both settled")
	}
}

// A settled sibling keeps its size while the other one moves, and keeps it
// again when the other one is sent back: the engine keeps no override between
// calls, so the set carries every held size in every relayout.
func TestSpringLayoutSettledSiblingKeepsItsSizeWhileTheOtherMoves(t *testing.T) {
	p := newSiblingsPage(t)
	s := fastSprings(p)
	s.WidthTo("b", 30)
	tickUntilIdle(t, p, s)
	if w := boxOf(t, p, "b").W; !near(w, 130) {
		t.Fatalf("b alone is %v wide, want 130", w)
	}
	s.WidthTo("a", 60)
	tickUntilIdle(t, p, s)
	if a, b := boxOf(t, p, "a").W, boxOf(t, p, "b").W; !near(a, 160) || !near(b, 130) {
		t.Fatalf("a=%v wide, b=%v wide after a moved, want 160 and 130", a, b)
	}
	s.WidthTo("a", 0)
	tickUntilIdle(t, p, s)
	if a, b := boxOf(t, p, "a").W, boxOf(t, p, "b").W; !near(a, 100) || !near(b, 130) {
		t.Fatalf("a=%v wide, b=%v wide after a came back, want 100 and 130", a, b)
	}
	if err := s.Err(); err != nil {
		t.Fatal(err)
	}
}

// A width spring on one sibling and a height spring on another share the relayout.
func TestSpringLayoutWidthAndHeightOnDifferentSiblings(t *testing.T) {
	p := newSiblingsPage(t)
	s := fastSprings(p)
	s.WidthTo("a", 50)
	s.HeightTo("b", 20)
	tickUntilIdle(t, p, s)
	if err := s.Err(); err != nil {
		t.Fatal(err)
	}
	a, b := boxOf(t, p, "a"), boxOf(t, p, "b")
	if !near(a.W, 150) || !near(b.H, 50) || !near(a.H, 30) || !near(b.W, 100) {
		t.Fatalf("a=%vx%v b=%vx%v, want 150x30 and 100x50", a.W, a.H, b.W, b.H)
	}
}

// Elements in different containers hold both, as they did one relayout each.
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
