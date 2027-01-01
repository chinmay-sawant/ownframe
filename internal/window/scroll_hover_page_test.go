//go:build !js && !android && !ios

package window

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe/internal/page"
	"github.com/hajimehoshi/ebiten/v2"
)

const hoverRowH = 40

// newHoverRowsPage is a 300x200 page of 60 rows that restyle on hover.
func newHoverRowsPage(t *testing.T) *page.Page {
	t.Helper()
	var rows strings.Builder
	for i := range 60 {
		fmt.Fprintf(&rows, `<div class="r" id="r%d">Row %d</div>`, i, i)
	}
	p, err := page.New(page.Config{Width: 300, Height: 200,
		HTML: `<html><head><style>body{margin:0}.r{height:40px}.r:hover{background:#00f}</style></head><body>` + rows.String() + `</body></html>`})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestScrollUnderStillPointerDefersHover scrolls one row per frame under a
// resting pointer. The rows restyle on hover, so resolving every one lays the
// page out on every frame. The row the scroll stops on must still get it.
func TestScrollUnderStillPointerDefersHover(t *testing.T) {
	const steps = 20
	p := newHoverRowsPage(t)
	s := newShell(context.Background(), p)
	defer s.cancel()
	update := func() {
		t.Helper()
		if err := s.Update(); err != nil {
			t.Fatal(err)
		}
	}
	update()
	s.frameCommit()
	update()
	if got := p.HoverID(); got != "r0" {
		t.Fatalf("hover before the scroll = %q, want r0", got)
	}

	before := p.Generation()
	start := time.Now()
	for i := 1; i <= steps; i++ {
		p.ScrollTo(0, i*hoverRowH)
		update()
	}
	// A slow host may pause longer than the settle time between two steps.
	spent := time.Since(start)
	if got := p.Generation() - before; got > 1+uint64(spent/(50*time.Millisecond)) {
		t.Errorf("%d scrolled frames in %v redrew the page %d times", steps, spent, got)
	}

	want := fmt.Sprintf("r%d", steps)
	for deadline := time.Now().Add(2 * time.Second); p.HoverID() != want; {
		if time.Now().After(deadline) {
			t.Fatalf("hover after the scroll = %q, want %s", p.HoverID(), want)
		}
		time.Sleep(5 * time.Millisecond)
		update()
	}
}

// TestWindowScrollHoverWakesParkedLoop scrolls a parked window once and then
// sends it nothing. Only the pacer's own deadline can deliver the hover. It
// needs the pointer over the window, where Xvfb starts it on a small screen, so
// the graphics gate does not list it.
func TestWindowScrollHoverWakesParkedLoop(t *testing.T) {
	if os.Getenv("OWNFRAME_FRAME_GPU_TEST") != "1" {
		t.Skip("run make graphics-check for a graphics session")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p := newHoverRowsPage(t)
	sh := newShell(ctx, p)
	defer sh.cancel()
	defer sh.renderer.Close()
	game, stop := paceWindow(ctx, sh, Options{})
	defer stop()
	pace, ok := game.(*paceGame)
	if !ok {
		t.Fatalf("missing pacer: %T", game)
	}
	g := &scrollHoverGame{paceGame: pace, page: p, watchdog: &idleSessionGame{}}
	go g.watchdog.watchdog(ctx)
	ebiten.SetWindowSize(300, 200)
	ebiten.SetScreenClearedEveryFrame(false)
	if err := ebiten.RunGame(g); err != nil {
		t.Fatal(err)
	}
}

type scrollHoverGame struct {
	*paceGame
	page     *page.Page
	watchdog *idleSessionGame
	from     string
	scrolled bool
}

func (g *scrollHoverGame) Update() error {
	if g.watchdog.expired.Load() {
		return fmt.Errorf("hover stayed on %q (from %q, scrolled %v, parked %v)", g.page.HoverID(), g.from, g.scrolled, g.idle)
	}
	if g.scrolled && g.page.HoverID() != g.from {
		return ebiten.Termination
	}
	return g.paceGame.Update()
}

func (g *scrollHoverGame) Draw(screen *ebiten.Image) {
	g.paceGame.Draw(screen)
	if !g.scrolled && g.idle && g.page.HoverID() != "" {
		g.from, g.scrolled = g.page.HoverID(), true
		g.page.ScrollTo(0, 5*hoverRowH)
		g.page.WantFrameIn(0)
	}
}
