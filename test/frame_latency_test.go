package test_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
	"github.com/hajimehoshi/ebiten/v2"
)

// TestFrameLatency runs in its own process because Ebiten permits one RunGame.
// OWNFRAME_LATENCY=all go test ./test -run '^TestFrameLatency$' -count=1 -v
// Add OWNFRAME_LATENCY_1080P=1 to require a single 1920x1080 monitor at 100% scaling.
// Use a comma-separated subset of scenario names in place of all for pprof.
func TestFrameLatency(t *testing.T) {
	filter := os.Getenv("OWNFRAME_LATENCY")
	if filter == "" {
		t.Skip("set OWNFRAME_LATENCY in a graphics session")
	}
	width, height := 800, 600
	var target *ebiten.MonitorType
	if os.Getenv("OWNFRAME_LATENCY_1080P") == "1" {
		width, height = 1920, 1080

		for _, m := range ebiten.AppendMonitors(nil) {
			if w, h := m.Size(); w == width && h == height && m.DeviceScaleFactor() == 1 {
				if target != nil {
					t.Fatal("multiple matching monitors")
				}
				target = m
			}
		}
		if target == nil {
			t.Fatal("no 1920x1080 monitor at 100% scaling")
		}
		ebiten.SetMonitor(target)
		ebiten.SetWindowDecorated(false)
		ebiten.SetWindowPosition(0, 0)
	}
	ctx := context.Background()
	p, err := ownframe.New(ownframe.Config{HTML: listPage, Width: width, Height: height, RetainState: true})
	if err != nil {
		t.Fatal(err)
	}
	rows := listRows(windowRows)
	p.SetData(rows)
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	if d := p.Probe().Display(); d == nil || len(d.Ops) < len(rows) {
		t.Fatal("missing list display")
	}
	scenarios := latencyScenarios(t, p, rows)
	var selected []windowScenario
	for _, s := range scenarios {
		if filter == "all" || strings.Contains(","+filter+",", ","+s.name+",") {
			selected = append(selected, s)
		}
	}
	if len(selected) == 0 {
		t.Fatalf("no scenarios for %q", filter)
	}
	ebiten.SetWindowSize(width, height)
	ebiten.SetWindowTitle("OwnFrame frame latency")
	game := &windowBench{Game: ownframe.NewGame(ctx, p), page: p, scenarios: selected, samples: make([]windowSample, len(selected))}
	if target != nil {
		game.verifyMonitor = target
	}
	ebiten.SetTPS(ebiten.SyncWithFPS)
	if err := ebiten.RunGame(game); err != nil {
		t.Fatal(err)
	}
	if w, h := p.Size(); w != width || h != height {
		t.Fatalf("page size %dx%d, want %dx%d", w, h, width, height)
	}
	t.Logf("page %dx%d", width, height)
	t.Log("scenario intervals op50 update50 draw50 frame50 frame95 frame99 over240 over120 over100 fps (ms, counts, Hz)")
	for i, s := range game.samples {
		name := selected[i].name
		if len(s.frame) == 0 {
			t.Errorf("%s had no frame intervals", name)
			continue
		}
		var over240, over120, over100 int
		var total time.Duration
		for _, v := range s.frame {
			total += v
			if v > time.Second/100 {
				over100++
			}
			if v > time.Second/240 {
				over240++
			}
			if v > time.Second/120 {
				over120++
			}
		}
		ms := func(a []time.Duration, q int) float64 { return float64(percentile(a, q)) / float64(time.Millisecond) }
		t.Logf("%s %d %.2f %.2f %.2f %.2f %.2f %.2f %d %d %d %.1f", name, len(s.frame), ms(s.op, 50), ms(s.update, 50), ms(s.draw, 50), ms(s.frame, 50), ms(s.frame, 95), ms(s.frame, 99), over240, over120, over100, float64(len(s.frame))/total.Seconds())
	}
}

func latencyScenarios(t *testing.T, p *ownframe.Page, rows []listRow) []windowScenario {
	t.Helper()
	ctx := context.Background()
	texts := [2]string{"Changed text A", "Changed text B"}
	patch := func(id string) func(int) error {
		return func(i int) error { return p.PatchElement(ctx, id, ownframe.ElementEdit{Text: &texts[i%2]}) }
	}
	data := func(count int) func(int) error {
		return func(i int) error {
			for j := 0; j < count; j++ {
				rows[j+2].Text = texts[i%2]
			}
			p.SetData(rows)
			return p.RedrawIfChanged(ctx)
		}
	}
	var ys [2]float64
	for i, id := range []string{"r2", "r3"} {
		box, ok := p.BoxByID(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		ys[i] = box.Y + box.H/2
	}
	hover := func(i int) error { return p.Edit().Hover(ctx, 400, ys[i%2]) }
	typeKey := func(i int) error {
		if i == 0 {
			if err := p.Form().Focus(ctx, "q"); err != nil {
				return err
			}
		}
		if i%2 == 0 {
			return p.Edit().Type(ctx, "a")
		}
		return p.Edit().Backspace(ctx)
	}
	// Oscillate within the document. Check the last request after the host
	// has consumed it so a clamped or ignored scroll cannot look fast.
	pan := func(delta int, extra func(int) error) func(int) error {
		last := 0
		return func(i int) error {
			if _, y := p.Scroll().ScrollOffset(); i > 0 && y != last {
				return fmt.Errorf("scroll reached %d, want %d", y, last)
			}
			phase := (i + 1) % 48
			last = min(phase, 48-phase) * delta
			p.ScrollTo(0, last)
			if extra != nil {
				return extra(i)
			}
			return nil
		}
	}
	return []windowScenario{
		{"awake", func(int) error { return nil }},
		{"unchanged", data(0)},
		{"patchVisible", patch("t2")},
		{"patchDistant", patch("t900")},
		{"updateOne", data(1)},
		{"updateTen", data(10)},
		{"hoverRows", hover},
		{"pan4", pan(4, nil)},
		{"pan40", pan(40, nil)},
		{"pan256", pan(256, nil)},
		{"panCheck", pan(40, func(int) error { return p.RedrawIfChanged(ctx) })},
		{"panPatch", pan(40, patch("t16"))},
		{"panData", pan(40, data(1))},
		{"key", func(i int) error {
			if i == 0 {
				p.ScrollTo(0, 0)
			}
			return typeKey(i)
		}},
	}
}
