package ownframe_test

import (
	"context"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

// springSpacingHTML holds the elements the margin and padding tests drive: a
// content-box element with padding and a border (a 124 x 64 border box around a
// 100 x 40 CSS size), a border-box one that is 100 x 40 with padding inside, and
// a block centered by auto margins.
const springSpacingHTML = `<html><body style="margin:0">
<div style="display:flex;flex-direction:column;width:200px;height:200px">
<div id="panel" style="width:100px;height:60px;background:#2563eb"></div>
<div id="below" style="width:100px;height:30px;background:#dc2626"></div>
</div>
<div style="position:relative;display:flex;align-items:flex-start;width:500px;height:100px">
<div id="pad" style="width:100px;height:40px;padding:10px;border:2px solid #000;background:#16a34a"></div>
<div id="side" style="width:40px;height:30px;background:#ea580c"></div>
</div>
<div style="position:relative;display:flex;align-items:flex-start;width:500px;height:100px">
<div id="bb" style="box-sizing:border-box;width:100px;height:40px;padding:10px;background:#7c3aed"></div>
<div id="bbside" style="width:40px;height:30px;background:#ea580c"></div>
</div>
<div style="width:300px;height:40px">
<div id="centered" style="width:100px;height:30px;margin:0 auto;background:#0891b2"></div>
</div>
</body></html>`

func newSpacingPage(t *testing.T) *ownframe.Page {
	t.Helper()
	p, err := ownframe.New(ownframe.Config{HTML: springSpacingHTML, Width: 700, Height: 700})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}

	return p
}

// nearSides compares a margin or padding with want, top right bottom left.
func nearSides(got [4]float64, want [4]float64) bool {
	for i := range got {
		if !near(got[i], want[i]) {
			return false
		}
	}

	return true
}

func TestSpringMarginMovesTheElementAndReflowsSiblings(t *testing.T) {
	p := newSpacingPage(t)
	s := fastSprings(p)
	if !s.Target("panel", ownframe.SpringMarginTop, 20) {
		t.Fatal("the panel was not found")
	}
	if !s.Target("panel", ownframe.SpringMarginBottom, 15) {
		t.Fatal("the panel was not found")
	}
	tickUntilIdle(t, p, s)
	panel, below := boxOf(t, p, "panel"), boxOf(t, p, "below")
	if !nearSides(panel.Margin, [4]float64{20, 0, 15, 0}) {
		t.Fatalf("panel margin = %v, want [20 0 15 0]", panel.Margin)
	}
	if !near(panel.Y, 20) || !near(panel.H, 60) {
		t.Fatalf("panel sits at y=%v and is %v tall, want 20 and 60: a margin does not resize", panel.Y, panel.H)
	}
	if !near(below.Y, 95) {
		t.Fatalf("the marker sits at y=%v, want 95: it did not reflow", below.Y)
	}
	if err := s.Err(); err != nil {
		t.Fatalf("the engine refused the margin: %v", err)
	}
	if s.Stats().Relayouts == 0 {
		t.Fatalf("no relayout was counted: %+v", s.Stats())
	}

	s.MarginTo("panel", 0, 0, 0, 0)
	tickUntilIdle(t, p, s)
	if panel, below = boxOf(t, p, "panel"), boxOf(t, p, "below"); !near(panel.Y, 0) || !near(below.Y, 60) {
		t.Fatalf("after returning panel is at %v and the marker at %v, want 0 and 60", panel.Y, below.Y)
	}
	if s.Tracked() != 0 {
		t.Fatalf("tracked = %d, want the panel released at its rest margin", s.Tracked())
	}
}

// A margin can be negative, which pulls the next sibling back over the element.
func TestSpringMarginMayGoNegative(t *testing.T) {
	p := newSpacingPage(t)
	s := fastSprings(p)
	s.Target("panel", ownframe.SpringMarginBottom, -25)
	tickUntilIdle(t, p, s)
	if m := boxOf(t, p, "panel").Margin; !nearSides(m, [4]float64{0, 0, -25, 0}) {
		t.Fatalf("panel margin = %v, want [0 0 -25 0]", m)
	}
	if y := boxOf(t, p, "below").Y; !near(y, 35) {
		t.Fatalf("the marker sits at y=%v, want 35: the negative margin did not pull it up", y)
	}
	if err := s.Err(); err != nil {
		t.Fatalf("the engine refused a negative margin: %v", err)
	}
}

// A margin spring builds on the declared margin, not on zero.
func TestSpringMarginIsMeasuredFromTheDeclaredMargin(t *testing.T) {
	const html = `<html><body style="margin:0"><div style="display:flex;flex-direction:column;width:300px;height:200px">
<div id="card" style="width:100px;height:30px;margin:5px 7px 9px 11px;background:#2563eb"></div>
<div id="next" style="width:100px;height:30px;background:#dc2626"></div></div></body></html>`
	p, err := ownframe.New(ownframe.Config{HTML: html, Width: 320, Height: 220})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}
	if m := boxOf(t, p, "card").Margin; !nearSides(m, [4]float64{5, 7, 9, 11}) {
		t.Fatalf("declared margin reads %v, want [5 7 9 11]", m)
	}
	s := fastSprings(p)
	s.Target("card", ownframe.SpringMarginTop, 0)
	s.Target("card", ownframe.SpringMarginLeft, 4)
	tickUntilIdle(t, p, s)
	card := boxOf(t, p, "card")
	if !nearSides(card.Margin, [4]float64{5, 7, 9, 15}) || !near(card.X, 15) || !near(card.Y, 5) {
		t.Fatalf("card margin %v at (%v, %v), want [5 7 9 15] at (15, 5)", card.Margin, card.X, card.Y)
	}
	s.Target("card", ownframe.SpringMarginTop, 10)
	tickUntilIdle(t, p, s)
	if card = boxOf(t, p, "card"); !nearSides(card.Margin, [4]float64{15, 7, 9, 15}) || !near(card.Y, 15) {
		t.Fatalf("after retargeting card margin %v at y=%v, want [15 7 9 15] at 15", card.Margin, card.Y)
	}
}

// A top margin that collapses through its parent is drawn on the parent, and the
// engine reports it as 0 on the child. A spring on that side builds on 0, not on
// the declared length. documentation/springs.md lists it as a limit.
func TestSpringMarginReadsACollapsedTopMarginAsZero(t *testing.T) {
	const html = `<html><body style="margin:0"><div style="width:300px;height:200px">
<div id="card" style="width:100px;height:30px;margin-top:5px;background:#2563eb"></div></div></body></html>`
	p, err := ownframe.New(ownframe.Config{HTML: html, Width: 320, Height: 220})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}
	if m := boxOf(t, p, "card").Margin[0]; !near(m, 0) {
		t.Fatalf("a collapsed top margin reads %v, want 0", m)
	}
}

// An auto margin has no length to build on, so it reads as 0 and a spring on that
// side replaces the auto with a length.
func TestSpringMarginOnAnAutoMarginReplacesIt(t *testing.T) {
	p := newSpacingPage(t)
	if x := boxOf(t, p, "centered").X; !near(x, 100) {
		t.Fatalf("centered block sits at x=%v, want 100", x)
	}
	if m := boxOf(t, p, "centered").Margin; !nearSides(m, [4]float64{}) {
		t.Fatalf("an auto margin reads %v, want zeros", m)
	}
	s := fastSprings(p)
	s.Target("centered", ownframe.SpringMarginLeft, 8)
	tickUntilIdle(t, p, s)
	if x := boxOf(t, p, "centered").X; !near(x, 8) {
		t.Fatalf("centered block sits at x=%v, want 8: the auto margin was replaced", x)
	}
}

// A content-box element grows by its padding. The border box was 124 x 64.
func TestSpringPaddingGrowsAContentBoxElement(t *testing.T) {
	p := newSpacingPage(t)
	s := fastSprings(p)
	if !s.PaddingTo("pad", 5, 5, 5, 5) {
		t.Fatal("the element was not found")
	}
	tickUntilIdle(t, p, s)
	pad := boxOf(t, p, "pad")
	if !nearSides(pad.Padding, [4]float64{15, 15, 15, 15}) {
		t.Fatalf("padding = %v, want 15 on every side", pad.Padding)
	}
	if !near(pad.W, 134) || !near(pad.H, 74) {
		t.Fatalf("border box is %v x %v, want 134 x 74", pad.W, pad.H)
	}
	if x := boxOf(t, p, "side").X; !near(x, 134) {
		t.Fatalf("the marker sits at x=%v, want 134", x)
	}
	if err := s.Err(); err != nil {
		t.Fatalf("the engine refused the padding: %v", err)
	}
}

func TestSpringPaddingNeverGoesNegative(t *testing.T) {
	p := newSpacingPage(t)
	s := fastSprings(p)
	s.PaddingTo("pad", -500, -500, -500, -500)
	tickUntilIdle(t, p, s)
	pad := boxOf(t, p, "pad")
	if !nearSides(pad.Padding, [4]float64{}) {
		t.Fatalf("padding = %v, want zeros", pad.Padding)
	}
	if !near(pad.W, 104) || !near(pad.H, 44) {
		t.Fatalf("border box is %v x %v, want 104 x 44: the content and border remain", pad.W, pad.H)
	}
}

// A border-box element keeps its size and the content gives way.
func TestSpringPaddingKeepsABorderBoxElementsSize(t *testing.T) {
	p := newSpacingPage(t)
	s := fastSprings(p)
	s.PaddingTo("bb", 6, 6, 6, 6)
	tickUntilIdle(t, p, s)
	bb := boxOf(t, p, "bb")
	if !nearSides(bb.Padding, [4]float64{16, 16, 16, 16}) || !near(bb.W, 100) || !near(bb.H, 40) {
		t.Fatalf("bb padding %v, box %v x %v, want 16 on every side and 100 x 40", bb.Padding, bb.W, bb.H)
	}
}

// With a width and a height spring on the same axes, the padding moves inside
// the sprung border box. The border box must be the sprung size at every settled
// point, for a content-box and a border-box element, and the three springs share
// one relayout a frame.
func TestSpringPaddingUnderASizeSpringKeepsTheBorderBox(t *testing.T) {
	for _, tc := range []struct {
		id      string
		w, h    float64
		padding float64
	}{
		{"pad", 174, 94, 15},
		{"bb", 150, 70, 15},
	} {
		t.Run(tc.id, func(t *testing.T) {
			p := newSpacingPage(t)
			s := fastSprings(p)
			s.WidthTo(tc.id, 50)
			s.HeightTo(tc.id, 30)
			s.PaddingTo(tc.id, 5, 5, 5, 5)
			tickUntilIdle(t, p, s)
			box := boxOf(t, p, tc.id)
			if !near(box.W, tc.w) || !near(box.H, tc.h) {
				t.Fatalf("%s is %v x %v, want %v x %v", tc.id, box.W, box.H, tc.w, tc.h)
			}
			if !nearSides(box.Padding, [4]float64{tc.padding, tc.padding, tc.padding, tc.padding}) {
				t.Fatalf("%s padding = %v, want %v on every side", tc.id, box.Padding, tc.padding)
			}
			// One relayout a frame, not one per property. Learning whether
			// padding moves the box can cost a frame or two once.
			const learning = 3
			if st := s.Stats(); st.Relayouts > st.Steps+learning {
				t.Fatalf("%d relayouts in %d steps: width, height and padding did not share", st.Relayouts, st.Steps)
			}

			s.WidthTo(tc.id, 0)
			s.HeightTo(tc.id, 0)
			s.PaddingTo(tc.id, 0, 0, 0, 0)
			tickUntilIdle(t, p, s)
			box = boxOf(t, p, tc.id)
			if !nearSides(box.Padding, [4]float64{10, 10, 10, 10}) {
				t.Fatalf("%s padding = %v after returning, want 10", tc.id, box.Padding)
			}
			wantW, wantH := tc.w-50, tc.h-30
			if !near(box.W, wantW) || !near(box.H, wantH) {
				t.Fatalf("%s is %v x %v after returning, want %v x %v", tc.id, box.W, box.H, wantW, wantH)
			}
		})
	}
}

// Padding on one axis does not touch the other axis's sprung size.
func TestSpringPaddingOnOneSideKeepsTheSpringOnTheOtherAxis(t *testing.T) {
	p := newSpacingPage(t)
	s := fastSprings(p)
	s.WidthTo("pad", 40)
	s.Target("pad", ownframe.SpringPaddingTop, 12)
	s.Target("pad", ownframe.SpringPaddingBottom, 8)
	tickUntilIdle(t, p, s)
	pad := boxOf(t, p, "pad")
	if !near(pad.W, 164) || !near(pad.H, 84) {
		t.Fatalf("pad is %v x %v, want 164 x 84: a sprung width, and a height that grew by its padding", pad.W, pad.H)
	}
	if !nearSides(pad.Padding, [4]float64{22, 10, 18, 10}) {
		t.Fatalf("padding = %v, want [22 10 18 10]", pad.Padding)
	}
}

// Width, height, margin and padding of one element are one relayout a frame.
func TestSpringAllLayoutPropertiesShareOneRelayout(t *testing.T) {
	p := newSpacingPage(t)
	s := fastSprings(p)
	s.WidthTo("pad", 30)
	s.HeightTo("pad", 20)
	s.MarginTo("pad", 6, 6, 6, 6)
	s.PaddingTo("pad", 4, 4, 4, 4)
	tickUntilIdle(t, p, s)
	pad := boxOf(t, p, "pad")
	if !near(pad.W, 154) || !near(pad.H, 84) || !nearSides(pad.Margin, [4]float64{6, 6, 6, 6}) ||
		!nearSides(pad.Padding, [4]float64{14, 14, 14, 14}) {
		t.Fatalf("pad is %v x %v with margin %v and padding %v", pad.W, pad.H, pad.Margin, pad.Padding)
	}
	const learning = 3
	if st := s.Stats(); st.Relayouts > st.Steps+learning {
		t.Fatalf("%d relayouts in %d steps: four layout properties did not share", st.Relayouts, st.Steps)
	}
	if err := s.Err(); err != nil {
		t.Fatalf("the engine refused the request: %v", err)
	}
}

// The border box must hold its sprung size on every frame the padding moves, not
// only once everything settles, or the element would flicker wider or narrower
// while it animates. After the first frames have learned how padding moves the
// box, each frame costs one relayout.
func TestSpringPaddingUnderASizeSpringHoldsTheBorderBoxEveryFrame(t *testing.T) {
	for _, tc := range []struct {
		id    string
		baseW float64
	}{
		{"pad", 124},
		{"bb", 100},
	} {
		t.Run(tc.id, func(t *testing.T) {
			p := newSpacingPage(t)
			s := fastSprings(p)
			s.WidthTo(tc.id, 60)
			s.PaddingTo(tc.id, 12, 12, 12, 12)
			extra, frames := 0, 0
			for ; s.Active(); frames++ {
				if frames > 600 {
					t.Fatal("springs never settled")
				}
				time.Sleep(5 * time.Millisecond)
				before := s.Stats().Relayouts
				if err := p.Testing().Tick(context.Background()); err != nil {
					t.Fatal(err)
				}
				if used := s.Stats().Relayouts - before; used > 1 {
					extra += used - 1
				}
				if w, want := boxOf(t, p, tc.id).W, tc.baseW+s.Value(tc.id, ownframe.SpringWidth); !near(w, want) {
					t.Fatalf("frame %d: border box is %v wide, want the sprung %v", frames, w, want)
				}
			}
			const learning = 2
			if extra > learning {
				t.Fatalf("%d frames needed a second relayout, want at most %d for learning", extra, learning)
			}
		})
	}
}

// The engine keeps no override between calls: a margin spring that moved after
// a padding spring settled must carry the padding, not drop it.
func TestSpringMarginAndPaddingKeepEachOther(t *testing.T) {
	p := newSpacingPage(t)
	s := fastSprings(p)
	s.PaddingTo("pad", 5, 5, 5, 5)
	tickUntilIdle(t, p, s)
	s.Target("pad", ownframe.SpringMarginLeft, 9)
	tickUntilIdle(t, p, s)
	pad := boxOf(t, p, "pad")
	if !nearSides(pad.Padding, [4]float64{15, 15, 15, 15}) || !near(pad.Margin[3], 9) || !near(pad.W, 134) {
		t.Fatalf("pad padding %v margin %v width %v after padding then margin", pad.Padding, pad.Margin, pad.W)
	}
}

// Two elements in one container hold a margin each: the page relays both out in
// one pass, so neither is put back when the other moves.
func TestSpringMarginOnTwoSiblingsHoldsBoth(t *testing.T) {
	p := newSpacingPage(t)
	s := fastSprings(p)
	s.Target("pad", ownframe.SpringMarginTop, 6)
	s.Target("side", ownframe.SpringMarginTop, 9)
	tickUntilIdle(t, p, s)
	if err := s.Err(); err != nil {
		t.Fatalf("two sprung siblings reported an error: %v", err)
	}
	if got := boxOf(t, p, "pad").Margin[0]; !near(got, 6) {
		t.Fatalf("pad margin-top = %v, want 6", got)
	}
	if got := boxOf(t, p, "side").Margin[0]; !near(got, 9) {
		t.Fatalf("side margin-top = %v, want 9", got)
	}
}

// A paint spring on an element, with no layout channel, costs no relayout.
func TestSpringPaintChannelsCostNoRelayoutOnASpacedElement(t *testing.T) {
	p := newSpacingPage(t)
	s := fastSprings(p)
	s.MoveTo("pad", 10, 5)
	s.ScaleTo("pad", 1.1)
	tickUntilIdle(t, p, s)
	if r := s.Stats().Relayouts; r != 0 {
		t.Fatalf("relayouts = %d, want 0 for paint channels", r)
	}
}

func TestSpringMarginAndPaddingSurviveARedraw(t *testing.T) {
	p := newSpacingPage(t)
	s := fastSprings(p)
	s.Target("pad", ownframe.SpringMarginTop, 12)
	s.Target("pad", ownframe.SpringPaddingLeft, 6)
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
	pad := boxOf(t, p, "pad")
	if !near(pad.Margin[0], 12) || !near(pad.Padding[3], 16) {
		t.Fatalf("pad margin %v padding %v after a redraw, want the sprung 12 and 16", pad.Margin, pad.Padding)
	}
	s.Target("pad", ownframe.SpringMarginTop, 0)
	s.Target("pad", ownframe.SpringPaddingLeft, 0)
	tickUntilIdle(t, p, s)
	pad = boxOf(t, p, "pad")
	if !near(pad.Margin[0], 0) || !near(pad.Padding[3], 10) {
		t.Fatalf("pad margin %v padding %v after returning, want 0 and 10", pad.Margin, pad.Padding)
	}
}

// Reduced motion lands the spacing at once.
func TestSpringMarginAndPaddingJumpUnderReducedMotion(t *testing.T) {
	p := newSpacingPage(t)
	s := fastSprings(p)
	s.SetReducedMotion(true)
	s.MarginTo("panel", 11, 0, 0, 0)
	tickUntilIdle(t, p, s)
	if y := boxOf(t, p, "panel").Y; !near(y, 11) {
		t.Fatalf("panel sits at y=%v, want 11 at once", y)
	}
}
