package window

import (
	"context"
	"testing"
	"time"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/host"
	"github.com/chinmay-sawant/ownframe/internal/page"
)

func TestSmoothScrollBehaviorAnimatesScrollRequest(t *testing.T) {
	t.Parallel()

	app := &requestScreen{
		fakeScreen: &fakeScreen{
			width: 200, height: 200,
			boxes: []layout.Box{
				{Tag: "html", Declared: map[string]string{"scroll-behavior": "smooth"}, X: 0, Y: 0, W: 200, H: 800},
			},
		},
		req: host.Scroll{Y: 400, Absolute: true},
		has: true,
	}
	s := &shell{app: app, ctx: context.Background(), screenW: 200, screenH: 200}

	s.applyScrollRequest()

	if !s.smoothScroll.active {
		t.Fatal("scroll-behavior:smooth should activate smoothScroll")
	}
	if s.scrollY != 0 {
		t.Fatalf("scrollY jumped immediately to %d, want 0 before stepping", s.scrollY)
	}

	// Halfway through the animation should be strictly between 0 and 400.
	mid := s.smoothScroll.startAt.Add(smoothScrollDuration / 2)
	s.stepSmoothScroll(mid)
	if s.scrollY <= 0 || s.scrollY >= 400 {
		t.Fatalf("midpoint scrollY = %d, want strictly between 0 and 400", s.scrollY)
	}

	// At/after duration should land on 400 and stop.
	end := s.smoothScroll.startAt.Add(smoothScrollDuration + time.Millisecond)
	s.stepSmoothScroll(end)
	if s.scrollY != 400 {
		t.Fatalf("final scrollY = %d, want 400", s.scrollY)
	}
	if s.smoothScroll.active {
		t.Fatal("smoothScroll should be inactive after landing")
	}
}

func TestScrollSnapMandatoryWithPaddingAndMargin(t *testing.T) {
	t.Parallel()

	boxes := []layout.Box{
		{
			Tag: "html",
			Declared: map[string]string{
				"scroll-snap-type":   "y mandatory",
				"scroll-padding-top": "20px",
			},
			X: 0, Y: 0, W: 200, H: 1200,
		},
		{
			Tag: "div",
			Declared: map[string]string{
				"scroll-snap-align":         "start",
				"scroll-margin-block-start": "10px",
			},
			X: 0, Y: 300, W: 200, H: 200,
		},
		{
			Tag:      "div",
			Declared: map[string]string{"scroll-snap-align": "start"},
			X:        0, Y: 600, W: 200, H: 200,
		},
	}

	// First box snap point = 300 - margin(10) - padTop(20) = 270.
	_, gotY := resolveScrollSnap(boxes, 0, 0, 0, 220, 200, 200, 200, 1200)
	if gotY != 270 {
		t.Fatalf("mandatory snap Y = %d, want 270", gotY)
	}
}

func TestScrollSnapProximityThreshold(t *testing.T) {
	t.Parallel()

	boxes := []layout.Box{
		{Tag: "html", Declared: map[string]string{"scroll-snap-type": "y proximity"}, X: 0, Y: 0, W: 200, H: 1200},
		{Tag: "div", Declared: map[string]string{"scroll-snap-align": "start"}, X: 0, Y: 400, W: 200, H: 200},
	}

	// Within threshold (400 - 370 = 30 <= 48) -> snaps to 400.
	_, closeY := resolveScrollSnap(boxes, 0, 0, 0, 370, 200, 200, 200, 1200)
	if closeY != 400 {
		t.Fatalf("proximity close snap Y = %d, want 400", closeY)
	}

	// Far from snap point (400 - 200 = 200 > 48) -> stays at 200.
	_, farY := resolveScrollSnap(boxes, 0, 0, 0, 200, 200, 200, 200, 1200)
	if farY != 200 {
		t.Fatalf("proximity far snap Y = %d, want 200", farY)
	}
}

func TestScrollSnapStopAlwaysPreventsSkipping(t *testing.T) {
	t.Parallel()

	boxes := []layout.Box{
		{Tag: "html", Declared: map[string]string{"scroll-snap-type": "y mandatory"}, X: 0, Y: 0, W: 200, H: 1200},
		{Tag: "div", Declared: map[string]string{"scroll-snap-align": "start", "scroll-snap-stop": "always"}, X: 0, Y: 300, W: 200, H: 200},
		{Tag: "div", Declared: map[string]string{"scroll-snap-align": "start"}, X: 0, Y: 700, W: 200, H: 200},
	}

	// Jumping from 0 straight to 700 must stop at the intervening always point (300).
	_, gotY := resolveScrollSnap(boxes, 0, 0, 0, 700, 200, 200, 200, 1200)
	if gotY != 300 {
		t.Fatalf("scroll-snap-stop:always Y = %d, want 300", gotY)
	}
}

func TestScrollSnapDoesNotTrapUserOnCurrentPoint(t *testing.T) {
	t.Parallel()

	mk := func(snapType string) []layout.Box {
		return []layout.Box{
			{Tag: "html", Declared: map[string]string{"scroll-snap-type": snapType}, X: 0, Y: 0, W: 200, H: 1200},
			{Tag: "div", Declared: map[string]string{"scroll-snap-align": "start"}, X: 0, Y: 400, W: 200, H: 200},
			{Tag: "div", Declared: map[string]string{"scroll-snap-align": "start"}, X: 0, Y: 700, W: 200, H: 200},
		}
	}

	// Sitting on Card 1 (400) and wheeling down 40px -> proximity must NOT
	// snap backward to 400.
	_, proxY := resolveScrollSnap(mk("y proximity"), 0, 400, 0, 440, 200, 800, 200, 1600)
	if proxY != 440 {
		t.Fatalf("proximity trapped on current snap point: got %d, want 440", proxY)
	}

	// Sitting on Card 1 (400) and wheeling down 40px -> mandatory advances
	// forward to Card 2 (700) instead of snapping backward to 400.
	_, mandY := resolveScrollSnap(mk("y mandatory"), 0, 400, 0, 440, 200, 800, 200, 1600)
	if mandY != 700 {
		t.Fatalf("mandatory trapped on current snap point: got %d, want 700", mandY)
	}
}

func TestOverscrollBlocksChainOnContainedChild(t *testing.T) {
	t.Parallel()

	boxes := []layout.Box{
		{Tag: "html", X: 0, Y: 0, W: 400, H: 1000},
		{
			Tag: "div",
			Declared: map[string]string{
				"overscroll-behavior": "contain none",
			},
			X: 20, Y: 20, W: 150, H: 150,
		},
	}

	// Inside the box: both X (contain) and Y (none) block chaining.
	if !overscrollBlocksChain(boxes, 50, 50, 0, -1) {
		t.Error("expected Y wheel inside overscroll-behavior:none box to block chaining")
	}
	if !overscrollBlocksChain(boxes, 50, 50, 1, 0) {
		t.Error("expected X wheel inside overscroll-behavior:contain box to block chaining")
	}

	// Outside the box: chaining is allowed.
	if overscrollBlocksChain(boxes, 300, 300, 0, -1) {
		t.Error("expected wheel outside contained box to allow chaining")
	}
}

func TestClickScrollToWithSmoothBehaviorOnRealPage(t *testing.T) {
	ctx := context.Background()
	p, err := page.New(page.Config{
		HTML: `<!doctype html><html><head><style>body{margin:0;scroll-behavior:smooth}</style></head><body>` +
			`<div id="demo-wrap"><div data-action="jump" style="height:40px">Jump</div></div>` +
			`<div style="height:1200px">spacer</div>` +
			`<div id="target" style="height:60px">Target</div></body></html>`,
		Width:  400,
		Height: 300,
	})
	if err != nil {
		t.Fatal(err)
	}
	p.AddHandlers(page.Handlers{
		Click: func(_ context.Context, b page.Box) error {
			if b.Action == "jump" {
				for _, bx := range p.Boxes() {
					if bx.ID == "target" {
						p.ScrollTo(0, int(bx.Y)-50)
					}
				}
			}
			return nil
		},
	})
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}

	s := &shell{
		app:     p,
		ctx:     ctx,
		display: p.Display(),
		seq:     p.Generation(),
		screenW: 400,
		screenH: 300,
	}

	if err := s.pressAt(20, 20); err != nil {
		t.Fatal(err)
	}
	if err := s.releaseAt(); err != nil {
		t.Fatal(err)
	}

	s.applyScrollRequest()
	if !s.smoothScroll.active {
		t.Fatalf("expected smoothScroll to activate after clicking jump (scrollY=%d, boxes=%d)", s.scrollY, len(s.boxes()))
	}

	s.stepSmoothScroll(s.smoothScroll.startAt.Add(smoothScrollDuration + time.Millisecond))
	if s.scrollY <= 0 {
		t.Fatalf("expected scrollY > 0 after smooth scroll finished, got %d", s.scrollY)
	}
}
