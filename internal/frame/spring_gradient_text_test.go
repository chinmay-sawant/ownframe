package frame

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe/internal/page"
	"github.com/chinmay-sawant/ownframe/internal/render"
)

// gradientTextHTML has a headline painted with a gradient (fill-image) and a
// line painted with a flat color, so the display carries both kinds of run.
const gradientTextHTML = `<body style="margin:0;background:#fff">` +
	`<h1 id="title" style="margin:0;font-size:28px;color:#102030;` +
	`fill-image:linear-gradient(90deg,#ef4444,#2563eb)">Gradient headline</h1>` +
	`<p id="plain" style="margin:0;font-size:16px;color:#336699">Flat line</p></body>`

func gradientDisplay(t *testing.T) *page.Display {
	t.Helper()

	d, err := render.DisplayList(context.Background(), gradientTextHTML, 400, 200)
	if err != nil {
		t.Fatal(err)
	}

	return d
}

func newGradientHost(t *testing.T) *springHost { return &springHost{d: gradientDisplay(t), gen: 1} }

// inkOps returns the text ops of the box id, split by whether the run paints a
// gradient.
func inkOps(t *testing.T, d *page.Display, id string) (gradient, flat []*page.DisplayOp) {
	t.Helper()

	for _, box := range d.Boxes {
		if box.ID != id {
			continue
		}

		for _, opID := range box.OperationIDs {
			for j := range d.Ops {
				op := &d.Ops[j]
				if op.ID != opID || op.Kind != page.DisplayOpText || op.Text == "" {
					continue
				}

				if _, ok := op.TextFillImage(); ok {
					gradient = append(gradient, op)
				} else {
					flat = append(flat, op)
				}
			}
		}
	}

	return gradient, flat
}

func fillTint(op *page.DisplayOp) [4]float64 {
	r, g, b, mix := op.TextFillTint()

	return [4]float64{r, g, b, mix}
}

func TestSpringSetGradientTextMixesAndReturnsToDeclaredPaint(t *testing.T) {
	h := newGradientHost(t)
	s := newTestSet(h)

	runs, _ := inkOps(t, h.d, "title")
	if len(runs) == 0 {
		t.Fatal("the headline has no gradient text run")
	}

	if !s.ColorTo("title", SpringColor, 0, 1, 0) {
		t.Fatal("ColorTo refused gradient text")
	}

	now := stepFrames(s, time.Unix(100, 0), 6)
	mid := fillTint(runs[0])

	if mid[3] <= 0 || mid[3] >= 1 {
		t.Fatalf("mid-flight mix = %v, want it strictly between 0 and 1", mid[3])
	}

	if mid[0] != 0 || mid[1] != 1 || mid[2] != 0 {
		t.Fatalf("tint color = %v, want green", mid[:3])
	}

	now = settle(t, s, now)

	if got := fillTint(runs[0]); got != [4]float64{0, 1, 0, 1} {
		t.Fatalf("parked tint = %v, want full green", got)
	}

	if !s.Target("title", SpringColor, 0) {
		t.Fatal("returning to the declared paint failed")
	}

	settle(t, s, now)

	for _, op := range runs {
		if got := fillTint(op); got[3] != 0 {
			t.Fatalf("tint after returning = %v, want the declared gradient (mix 0)", got)
		}
	}

	if s.Tracked() != 0 {
		t.Fatalf("a spring back at the declared paint should be released, tracked=%d", s.Tracked())
	}
}

func TestSpringSetGradientTextLeavesFlatRunsAlone(t *testing.T) {
	h := newGradientHost(t)
	s := newTestSet(h)

	_, flat := inkOps(t, h.d, "plain")
	if len(flat) == 0 {
		t.Fatal("the plain line has no flat text run")
	}

	declared := rgb(flat[0])

	if !s.ColorTo("plain", SpringColor, 0, 1, 0) {
		t.Fatal("ColorTo refused flat text")
	}

	settle(t, s, time.Unix(100, 0))

	if got := rgb(flat[0]); !nearColor(got, [3]float64{0, 1, 0}) {
		t.Fatalf("flat ink = %v, want the tint", got)
	}

	if got := fillTint(flat[0]); got[3] != 0 {
		t.Fatalf("a flat run got a fill tint %v", got)
	}

	s.Target("plain", SpringColor, 0)
	settle(t, s, time.Unix(200, 0))

	if got := rgb(flat[0]); !nearColor(got, declared) {
		t.Fatalf("flat ink after returning = %v, want %v", got, declared)
	}
}

// The gradient run keeps its declared flat color as the base too, so it returns
// to it exactly.
func TestSpringSetGradientTextKeepsFlatFallbackBase(t *testing.T) {
	h := newGradientHost(t)
	s := newTestSet(h)

	runs, _ := inkOps(t, h.d, "title")
	declared := rgb(runs[0])

	s.ColorTo("title", SpringColor, 0, 1, 0)
	now := settle(t, s, time.Unix(100, 0))
	s.Target("title", SpringColor, 0)
	settle(t, s, now)

	if got := rgb(runs[0]); !nearColor(got, declared) {
		t.Fatalf("fallback color = %v, want the declared %v", got, declared)
	}
}

// A redraw hands back fresh ops with no tint; the next step lays the mix back.
func TestSpringSetGradientTextSurvivesRedraw(t *testing.T) {
	h := newGradientHost(t)
	s := newTestSet(h)
	s.ColorTo("title", SpringColor, 0, 1, 0)
	now := settle(t, s, time.Unix(100, 0))

	h.redraw(gradientDisplay(t))

	runs, _ := inkOps(t, h.d, "title")
	if got := fillTint(runs[0]); got[3] != 0 {
		t.Fatalf("a fresh display already carries tint %v", got)
	}

	stepFrames(s, now, 1)

	if got := fillTint(runs[0]); got != [4]float64{0, 1, 0, 1} {
		t.Fatalf("tint after a redraw = %v, want the mix back", got)
	}

	s.Target("title", SpringColor, 0)
	settle(t, s, now)

	if got := fillTint(runs[0]); got[3] != 0 {
		t.Fatalf("tint after returning = %v, want it cleared", got)
	}
}

// A relayout that hands back unchanged ops keeps the written color and the
// tint on them. Rebinding twice must still send the mix home.
func TestSpringSetGradientTextRebindTwiceReturnsHome(t *testing.T) {
	h := newGradientHost(t)
	s := newTestSet(h)
	s.ColorTo("title", SpringColor, 0, 1, 0)
	now := stepFrames(s, time.Unix(100, 0), 8)

	declared := gradientDisplay(t)
	next := gradientDisplay(t)
	copy(next.Ops, h.d.Ops)
	h.redraw(next)
	s.sync()
	s.rebind(true)
	s.rebind(true)

	s.Target("title", SpringColor, 0)
	settle(t, s, now)

	runs, _ := inkOps(t, h.d, "title")
	if got := fillTint(runs[0]); got[3] != 0 {
		t.Fatalf("tint after two rebinds and a return = %v, want it cleared", got)
	}

	want, _ := inkOps(t, declared, "title")
	if got := rgb(runs[0]); !nearColor(got, rgb(want[0])) {
		t.Fatalf("fallback color drifted to %v, want %v", got, rgb(want[0]))
	}
}

func TestSpringSetGradientTextOvershootStaysInRange(t *testing.T) {
	h := newGradientHost(t)
	s := newSpringSetBouncy(h)
	s.ColorTo("title", SpringColor, 0, 1, 0)

	runs, _ := inkOps(t, h.d, "title")
	now := time.Unix(100, 0)

	for i := range 120 {
		now = stepFrames(s, now, 1)

		for _, v := range fillTint(runs[0]) {
			if v < 0 || v > 1 || math.IsNaN(v) {
				t.Fatalf("frame %d: tint component %v left 0..1", i, v)
			}
		}
	}
}

func TestSpringSetGradientTextReducedMotionSnaps(t *testing.T) {
	h := newGradientHost(t)
	s := newTestSet(h)
	s.SetReducedMotion(true)
	s.ColorTo("title", SpringColor, 0, 1, 0)

	runs, _ := inkOps(t, h.d, "title")
	if got := fillTint(runs[0]); got != [4]float64{0, 1, 0, 1} {
		t.Fatalf("tint = %v, want it snapped to full green", got)
	}
}

// Retargeting to another color while the mix is away from 0 moves the tint
// color through a blend, not at once, like the flat families.
func TestSpringSetGradientTextRetintBlends(t *testing.T) {
	h := newGradientHost(t)
	s := newTestSet(h)
	s.ColorTo("title", SpringColor, 0, 1, 0)
	now := settle(t, s, time.Unix(100, 0))

	runs, _ := inkOps(t, h.d, "title")
	before := fillTint(runs[0])

	s.ColorTo("title", SpringColor, 1, 0, 0)

	stepFrames(s, now, 3)

	after := fillTint(runs[0])
	if after[3] != before[3] {
		t.Fatalf("mix moved on a retint: %v to %v", before[3], after[3])
	}

	if after[0] <= 0 || after[0] >= 1 || after[1] <= 0 || after[1] >= 1 {
		t.Fatalf("tint three frames into the retint = %v, want a blend of green and red", after[:3])
	}

	settle(t, s, now)

	if got := fillTint(runs[0]); got != [4]float64{1, 0, 0, 1} {
		t.Fatalf("tint after the retint = %v, want full red", got)
	}
}

func TestSpringSetGradientTextMarksDamage(t *testing.T) {
	h := newGradientHost(t)
	s := newTestSet(h)
	s.ColorTo("title", SpringColor, 0, 1, 0)
	stepFrames(s, time.Unix(100, 0), 1)

	if h.marks == 0 || h.last.Empty() {
		t.Fatalf("a gradient text mix marked no damage (marks=%d, last=%v)", h.marks, h.last)
	}
}

func TestSpringSetGradientTextStepAllocatesNothing(t *testing.T) {
	h := newGradientHost(t)
	s := newTestSet(h)
	s.ColorTo("title", SpringColor, 0, 1, 0)
	now := stepFrames(s, time.Unix(100, 0), 2)

	allocs := testing.AllocsPerRun(20, func() {
		now = now.Add(testFrame)
		s.Step(now)
	})
	if allocs != 0 {
		t.Fatalf("a gradient text mix step allocated %v times, want 0", allocs)
	}
}
