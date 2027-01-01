//go:build !js && !android && !ios

package window

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe/internal/page"
	"github.com/hajimehoshi/ebiten/v2"
)

// TestPacedScrolling measures the desktop limiter, which NewGame bypasses.
// OWNFRAME_PACED_1080P=1 go test ./internal/window -run '^TestPacedScrolling$' -count=1 -v
func TestPacedScrolling(t *testing.T) {
	if os.Getenv("OWNFRAME_PACED_1080P") != "1" {
		t.Skip("requires a dedicated 1080p display")
	}
	var target *ebiten.MonitorType
	for _, m := range ebiten.AppendMonitors(nil) {
		if w, h := m.Size(); w == 1920 && h == 1080 && m.DeviceScaleFactor() == 1 {
			if target != nil {
				t.Fatal("multiple matching monitors")
			}
			target = m
		}
	}
	if target == nil {
		t.Fatal("missing 1080p monitor at 100% scale")
	}
	ebiten.SetMonitor(target)
	ebiten.SetWindowDecorated(false)
	ebiten.SetWindowPosition(0, 0)
	ebiten.SetWindowSize(1920, 1080)
	ebiten.SetWindowTitle("OwnFrame paced scrolling")
	ebiten.SetScreenClearedEveryFrame(false)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p, err := page.New(page.Config{HTML: strings.Repeat("<p>Scrolling sample</p>", 1000), Width: 1920, Height: 1080})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	sh := newShell(ctx, p)
	defer sh.cancel()
	defer sh.renderer.Close()
	game, stop := paceWindow(ctx, sh, Options{MaxFPS: 120, NoIdlePace: true})
	defer stop()
	pace, ok := game.(*paceGame)
	if !ok {
		t.Fatalf("expected desktop pacing wrapper, got %T", game)
	}
	g := &pacedScrollGame{paceGame: pace, page: p, target: target}
	if err := ebiten.RunGame(g); err != nil {
		t.Fatal(err)
	}
	if len(g.samples) < 2 || g.maxY < 100 {
		t.Fatal("missing scrolling frames")
	}
	var total time.Duration
	late := 0
	for _, v := range g.samples {
		total += v
		if v > 10*time.Millisecond {
			late++
		}
	}
	slices.Sort(g.samples)
	t.Logf("120 Hz cap, %d intervals, %.1f FPS, p95 %v, %.1f%% over 10 ms", len(g.samples), float64(len(g.samples))/total.Seconds(), g.samples[(len(g.samples)-1)*95/100], float64(late)*100/float64(len(g.samples)))
}

type pacedScrollGame struct {
	*paceGame
	page            *page.Page
	target          *ebiten.MonitorType
	start, previous time.Time
	samples         []time.Duration
	steps, maxY     int
}

func (g *pacedScrollGame) Update() error {
	if g.start.IsZero() {
		g.start = time.Now()
	}
	if time.Since(g.start) > 7*time.Second {
		return ebiten.Termination
	}
	if g.steps%60 == 0 && ebiten.Monitor() != g.target {
		return fmt.Errorf("wrong monitor")
	}
	_, y := g.page.ScrollOffset()
	g.maxY = max(g.maxY, y)
	phase := g.steps % 160
	g.page.ScrollTo(0, min(phase, 160-phase)*40)
	g.steps++
	return g.paceGame.Update()
}
func (g *pacedScrollGame) Draw(screen *ebiten.Image) {
	g.paceGame.Draw(screen)
	now := g.lastPresent
	if now.Sub(g.start) > time.Second && !g.previous.IsZero() {
		g.samples = append(g.samples, now.Sub(g.previous))
	}
	g.previous = now
}
