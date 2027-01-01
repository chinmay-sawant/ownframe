package test_test

import (
	"context"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	windowPhase  = 1300 * time.Millisecond
	windowWarmup = 300 * time.Millisecond
	windowRows   = 1000
)

type windowScenario struct {
	name string
	step func(i int) error // nil leaves the page still
}

type windowSample struct{ op, update, draw, frame []time.Duration }

// windowBench drives the real window game, one scenario after another, and
// times each operation, each Draw call and the gap between frames.
type windowBench struct {
	ebiten.Game
	page          *ownframe.Page
	scenarios     []windowScenario
	samples       []windowSample
	current       int
	steps         int
	started       time.Time
	lastDraw      time.Time
	verifyMonitor *ebiten.MonitorType
}

func (w *windowBench) measuring() bool { return time.Since(w.started) > windowWarmup }

func (w *windowBench) Update() error {
	if w.started.IsZero() {
		w.started = time.Now()
	}
	if time.Since(w.started) > windowPhase {
		w.current, w.steps, w.started, w.lastDraw = w.current+1, 0, time.Now(), time.Time{}
	}
	if w.current >= len(w.scenarios) {
		return ebiten.Termination
	}
	if w.verifyMonitor != nil && w.steps == 0 && ebiten.Monitor() != w.verifyMonitor {
		return fmt.Errorf("benchmark moved off the requested monitor")
	}
	w.page.WantFrameIn(0) // keep the loop from parking between operations
	if step := w.scenarios[w.current].step; step != nil {
		begin := time.Now()
		if err := step(w.steps); err != nil {
			return err
		}
		if w.measuring() {
			w.samples[w.current].op = append(w.samples[w.current].op, time.Since(begin))
		}
		w.steps++
	}
	begin := time.Now()
	err := w.Game.Update()
	if w.measuring() {
		s := &w.samples[w.current]
		s.update = append(s.update, time.Since(begin))
	}
	return err
}

func (w *windowBench) Draw(screen *ebiten.Image) {
	begin := time.Now()
	w.Game.Draw(screen)
	if w.current >= len(w.scenarios) || !w.measuring() {
		return
	}
	s := &w.samples[w.current]
	s.draw = append(s.draw, time.Since(begin))
	if !w.lastDraw.IsZero() {
		s.frame = append(s.frame, begin.Sub(w.lastDraw))
	}
	w.lastDraw = begin
}

func percentile(d []time.Duration, p int) time.Duration {
	if len(d) == 0 {
		return 0
	}
	slices.Sort(d)
	return d[(len(d)-1)*p/100].Round(10 * time.Microsecond)
}

// mean averages out a coarse system clock, which percentiles cannot.
func mean(d []time.Duration) time.Duration {
	if len(d) == 0 {
		return 0
	}
	var total time.Duration
	for _, v := range d {
		total += v
	}
	return (total / time.Duration(len(d))).Round(10 * time.Microsecond)
}

// TestWindowBench opens a real window for about ten seconds. Run it alone:
//
//	OWNFRAME_WINDOW_BENCH=1 go test ./test -run '^TestWindowBench$' -v -count=1
func TestWindowBench(t *testing.T) {
	if os.Getenv("OWNFRAME_WINDOW_BENCH") != "1" {
		t.Skip("set OWNFRAME_WINDOW_BENCH=1 in a graphics session")
	}
	ctx := context.Background()
	p, err := ownframe.New(ownframe.Config{HTML: listPage, Width: 800, Height: 600, RetainState: true})
	if err != nil {
		t.Fatal(err)
	}
	rows := listRows(windowRows)
	p.SetData(rows)
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}

	texts := [2]string{"Changed text A", "Changed text B"}
	var ys [2]float64
	for i, id := range []string{"r2", "r3"} {
		box, ok := p.BoxByID(id)
		if !ok {
			t.Fatalf("no box for %s", id)
		}
		ys[i] = box.Y + box.H/2
	}
	scenarios := []windowScenario{
		{name: "idle"},
		{name: "scroll", step: func(i int) error {
			p.ScrollTo(0, (i*40)%8000)
			return p.RedrawIfChanged(ctx)
		}},
		{name: "hover", step: func(i int) error { return p.Edit().Hover(ctx, 400, ys[i%2]) }},
		{name: "patch element", step: func(i int) error {
			return p.PatchElement(ctx, "t2", ownframe.ElementEdit{Text: &texts[i%2]})
		}},
		{name: "data update", step: func(i int) error {
			rows[2].Text = texts[i%2]
			p.SetData(rows)
			return p.Redraw(ctx)
		}},
		{name: "typing", step: func(i int) error {
			if i == 0 {
				p.ScrollTo(0, 0)
				if err := p.Form().Focus(ctx, "q"); err != nil {
					return err
				}
			}
			if i%2 == 0 {
				return p.Edit().Type(ctx, "a")
			}
			return p.Edit().Backspace(ctx)
		}},
		{name: "resize", step: func(i int) error {
			if i%10 == 0 {
				ebiten.SetWindowSize(700+100*(i/10%2), 600)
			}
			return nil
		}},
	}

	ebiten.SetWindowSize(800, 600)
	ebiten.SetWindowTitle("ownframe window benchmark")
	bench := &windowBench{
		Game:      ownframe.NewGame(ctx, p),
		page:      p,
		scenarios: scenarios,
		samples:   make([]windowSample, len(scenarios)),
	}
	ebiten.SetTPS(ebiten.SyncWithFPS)
	if err := ebiten.RunGame(bench); err != nil {
		t.Fatal(err)
	}

	report := fmt.Sprintf("\n%-14s %6s %9s %9s %9s %9s %9s %9s %9s %9s %9s\n", "scenario", "frames",
		"op mean", "op p50", "op p95", "draw mean", "draw p50", "draw p95", "frm mean", "frm p50", "frm p95")
	for i, s := range bench.samples {
		report += fmt.Sprintf("%-14s %6d %9v %9v %9v %9v %9v %9v %9v %9v %9v\n", scenarios[i].name, len(s.draw),
			mean(s.op), percentile(s.op, 50), percentile(s.op, 95),
			mean(s.draw), percentile(s.draw, 50), percentile(s.draw, 95),
			mean(s.frame), percentile(s.frame, 50), percentile(s.frame, 95))
		if len(s.draw) == 0 {
			t.Errorf("%s drew no frames", scenarios[i].name)
		}
	}
	t.Log(report)
}
