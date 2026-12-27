package window

import (
	"context"
	"os"
	"slices"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/page"
)

// Copying the display on every frame allocated hundreds of MB a second.
func TestStickyDisplayReusedUntilScroll(t *testing.T) {
	t.Setenv("AT_SPI_BUS_ADDRESS", "disabled")
	fixture, err := os.ReadFile("testdata/sticky.html")
	if err != nil {
		t.Fatal(err)
	}
	p, err := page.New(page.Config{Width: 200, Height: 100, HTML: string(fixture)})
	if err != nil {
		t.Fatal(err)
	}
	p.SetData("red")
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}
	s := newShell(context.Background(), p)
	defer s.cancel()
	defer s.closeA11y()
	s.display, s.screenW, s.screenH, s.scrollY = p.Display(), 200, 100, 100

	first := s.stickyDisplay()
	if first == s.display {
		t.Fatal("fixture did not stick")
	}
	if s.stickyDisplay() != first {
		t.Fatal("unchanged frame copied the display again")
	}
	s.scrollY = 120
	stuck := slices.IndexFunc(first.Boxes, func(b layout.Box) bool { return b.Sticky != nil })
	ops, y := &first.Ops[0], first.Boxes[stuck].Y
	moved := s.stickyDisplay()
	if moved != first || &moved.Ops[0] != ops {
		t.Fatal("scroll copied the display into new buffers")
	}
	if got := moved.Boxes[stuck].Y; got != y+20 {
		t.Fatalf("stuck element at %v after scrolling 20px from %v", got, y)
	}
}

// When no sticky element is displaced at the current scroll offset,
// stickyDisplay returns s.display so drawContent can use the normal replay
// surface instead of surfaceSticky.
func TestStickyDisplayUndisplacedAndEvict(t *testing.T) {
	t.Setenv("AT_SPI_BUS_ADDRESS", "disabled")
	fixture, err := os.ReadFile("testdata/sticky.html")
	if err != nil {
		t.Fatal(err)
	}
	p, err := page.New(page.Config{Width: 200, Height: 100, HTML: string(fixture)})
	if err != nil {
		t.Fatal(err)
	}
	p.SetData("red")
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}
	s := newShell(context.Background(), p)
	defer s.cancel()
	defer s.closeA11y()
	s.display, s.viewportSticky, s.screenW, s.screenH, s.scrollY = p.Display(), true, 200, 100, 0

	if got := s.stickyDisplay(); got != s.display {
		t.Fatal("undisplaced sticky page should return source display")
	}
	if s.stickyBuf != nil {
		t.Fatal("undisplaced sticky page should not allocate stickyBuf")
	}

	s.scrollY = 100
	stuck := s.stickyDisplay()
	if stuck == s.display || s.stickyBuf != stuck {
		t.Fatal("displaced sticky page should populate stickyBuf")
	}

	s.evictStickyBuf()
	if s.stickyBuf != nil || s.sticky != nil {
		t.Fatal("evictStickyBuf did not clear sticky cache")
	}
}

func TestStickyOverlaySafeUsesViewportAndKeepsBaseCached(t *testing.T) {
	t.Setenv("AT_SPI_BUS_ADDRESS", "disabled")
	const html = `<style>
body{margin:0}
#bar{position:fixed;top:0;left:0;width:200px;height:20px;background:#111;z-index:10}
#before{height:40px;background:#eee}
#region{height:800px}
#head{position:sticky;top:20px;height:30px;background:red;z-index:2}
#body{height:1200px;background:blue}
</style><div id="bar"></div><div id="before"></div><div id="region"><div id="head"></div><div id="body"></div></div>`

	p, err := page.New(page.Config{Width: 200, Height: 120, HTML: html})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}
	s := newShell(context.Background(), p)
	defer s.cancel()
	defer s.closeA11y()
	defer s.disposeSurfaces()

	s.screenW, s.screenH = 200, 120
	s.setDisplay(p.Display())
	dst := partialBuf(200, 120)

	s.drawContent(dst)
	if s.surface != surfaceViewport {
		t.Fatalf("surface = %v, want surfaceViewport", s.surface)
	}
	if !s.stickyComp.eligible || s.stickyComp.base == nil || s.stickyComp.overlay == nil {
		t.Fatal("safe sticky display did not enable stickyBase + stickyOverlay")
	}
	if s.stickyBuf != nil {
		t.Fatal("safe sticky display unexpectedly allocated stickyBuf")
	}
	base := s.stickyComp.base
	if !s.renderer.PlanCached(base) {
		t.Fatal("stickyBase plan was not cached in renderer")
	}
	if !displayHasFixed(base) {
		t.Fatal("stickyBase dropped fixed chrome ops")
	}
	if displayHasFixed(s.stickyComp.overlay) {
		t.Fatal("stickyOverlay must not contain fixed chrome ops")
	}
	if !s.fixedCache.valid || s.fixedCache.empty {
		t.Fatal("fixed chrome was not cached for compositing above sticky overlay")
	}

	// Scroll within the overscan band: stickyBase stays cached, surface stays
	// surfaceViewport, and static viewportExposed repaint is skipped (0 paints).
	for _, scrollY := range []int{25, 60, 100} {
		s.scrollY = scrollY
		s.drawContent(dst)
		if s.surface != surfaceViewport {
			t.Fatalf("at scrollY=%d surface = %v, want surfaceViewport", scrollY, s.surface)
		}
		if s.stickyComp.base != base {
			t.Fatalf("at scrollY=%d stickyBase was rebuilt", scrollY)
		}
		if !s.renderer.PlanCached(base) {
			t.Fatalf("at scrollY=%d stickyBase was evicted from renderer plan cache", scrollY)
		}
		if s.stickyBuf != nil {
			t.Fatalf("at scrollY=%d stickyBuf was unexpectedly allocated", scrollY)
		}
		if s.partial.paints != 0 {
			t.Fatalf("at scrollY=%d partial.paints = %d, want 0 inside overscan on static page", scrollY, s.partial.paints)
		}
	}

	// At scrollY=100, #head (normal y=40, top=20) should be displaced by +80px.
	var translated bool
	for i := range s.stickyComp.overlay.Ops {
		op := &s.stickyComp.overlay.Ops[i]
		if op.XformSet && op.XformValue().F > 0 {
			translated = true
			break
		}
	}
	if !translated {
		t.Fatal("stickyOverlay ops were not translated after scrolling")
	}

	// Disposing surfaces evicts stickyBase from the renderer.
	s.disposeSurfaces()
	if s.stickyComp.base != nil || s.stickyComp.overlay != nil {
		t.Fatal("disposeSurfaces did not clear stickyComp")
	}
	if s.renderer.PlanCached(base) {
		t.Fatal("disposeSurfaces leaked stickyBase plan in renderer")
	}
}

func TestStickyOverlayUnsafeOverlapFallsBackToSurfaceSticky(t *testing.T) {
	t.Setenv("AT_SPI_BUS_ADDRESS", "disabled")
	fixture, err := os.ReadFile("testdata/sticky.html")
	if err != nil {
		t.Fatal(err)
	}
	p, err := page.New(page.Config{Width: 200, Height: 100, HTML: string(fixture)})
	if err != nil {
		t.Fatal(err)
	}
	p.SetData("red")
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}
	s := newShell(context.Background(), p)
	defer s.cancel()
	defer s.closeA11y()
	defer s.disposeSurfaces()

	s.screenW, s.screenH, s.scrollY = 200, 100, 100
	s.setDisplay(p.Display())
	dst := partialBuf(200, 100)

	s.drawContent(dst)
	if s.stickyComp.eligible {
		t.Fatal("overlapping z-index:3 #cover should disqualify sticky overlay")
	}
	if s.surface != surfaceSticky {
		t.Fatalf("surface = %v, want surfaceSticky fallback", s.surface)
	}
	if s.stickyBuf == nil {
		t.Fatal("surfaceSticky fallback did not populate stickyBuf")
	}
}

func TestStickyOverlayUnsafeGroupFallsBackToSurfaceSticky(t *testing.T) {
	t.Setenv("AT_SPI_BUS_ADDRESS", "disabled")
	const html = `<style>
body{margin:0}
#region{height:600px}
#head{position:sticky;top:0;height:40px;background:red;mix-blend-mode:multiply}
#body{height:1000px;background:blue}
</style><div id="region"><div id="head"></div><div id="body"></div></div>`

	p, err := page.New(page.Config{Width: 200, Height: 100, HTML: html})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}
	s := newShell(context.Background(), p)
	defer s.cancel()
	defer s.closeA11y()
	defer s.disposeSurfaces()

	s.screenW, s.screenH, s.scrollY = 200, 100, 80
	s.setDisplay(p.Display())
	dst := partialBuf(200, 100)

	s.drawContent(dst)
	if s.stickyComp.eligible {
		t.Fatal("blended sticky element should disqualify sticky overlay")
	}
	if s.surface != surfaceSticky {
		t.Fatalf("surface = %v, want surfaceSticky fallback", s.surface)
	}
}

func TestViewportOverscanScrollSkipsExposedRepaintWhenStatic(t *testing.T) {
	app := &dirtyScreen{fakeScreen: &fakeScreen{width: 100, height: 100}, gen: 1}
	app.display = partialDisplay(100, 2000)
	s := newDirtyShell(app)
	defer s.disposeSurfaces()

	taker := &viewportTaker{}
	dst := partialBuf(100, 100)

	// Initial paint populates viewport buffer + overscan.
	s.drawViewport(dst, app.display, taker)
	s.partial.paints = 0

	// Static scroll inside the overscan band should do 0 strip repaints.
	s.scrollY = 40
	s.drawViewport(dst, app.display, taker)
	if s.partial.paints != 0 {
		t.Fatalf("static overscan scroll did %d repaints, want 0", s.partial.paints)
	}

	// With ticking active, overscan scroll refreshes newly exposed strips.
	app.ticking = true
	s.scrollY = 70
	s.drawViewport(dst, app.display, taker)
	if s.partial.paints == 0 {
		t.Fatal("ticking overscan scroll did not repaint exposed strips")
	}
}
