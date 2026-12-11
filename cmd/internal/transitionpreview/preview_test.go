package transitionpreview

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe/cmd/internal/previewwindow"
	"github.com/chinmay-sawant/ownframe/internal/motion"
)

func paint(ops []*ownframe.DisplayOp) []motion.Paint {
	out := make([]motion.Paint, len(ops))
	for i, op := range ops {
		out[i] = motion.Read(op)
	}
	return out
}

func TestEachStartButtonPlaysItsOwnTransition(t *testing.T) {
	fixtureDir := filepath.Join("..", "..", "..", "testdata", "transition")
	s := spec()
	for _, item := range s.Targets {
		t.Run(item.Key, func(t *testing.T) {
			ctx := context.Background()
			page, data, demo, err := previewwindow.InitMotionPage(ctx, fixtureDir, s)
			if err != nil {
				t.Fatal(err)
			}
			box, ok := previewwindow.FindBox(page.Boxes(), item.ID)
			if !ok {
				t.Fatalf("missing transition target %q", item.ID)
			}
			indices := motion.OperationIndices(page.Probe().Display(), box)
			if len(indices) == 0 {
				t.Fatal("target has no display operations before the transition")
			}
			button, ok := previewwindow.FindBox(page.Boxes(), item.Button)
			if !ok {
				t.Fatalf("missing Start button %q", item.Button)
			}
			if err := page.Click(ctx, button.X+button.W/2, button.Y+button.H/2); err != nil {
				t.Fatal(err)
			}
			if err := demo.Tick(ctx); err != nil {
				t.Fatal(err)
			}
			sample := demo.Sample(item.Key)
			if sample == nil || sample.Player == nil || !data.Started[item.Key] {
				t.Fatal("Start did not bind a transition renderer")
			}
			ops := motion.Resolve(page.Probe().Display(), indices)
			if len(ops) != len(indices) {
				t.Fatalf("resolved %d of %d captured operations", len(ops), len(indices))
			}
			before := paint(ops)
			box, ok = previewwindow.FindBox(page.Boxes(), item.ID)
			if !ok || len(box.Transitions) == 0 {
				t.Fatal("redrawn target has no transition metadata")
			}
			record := box.Transitions[0]
			now := sample.Start.Add(time.Duration(record.DelayMS+record.DurationMS/2) * time.Millisecond)
			active := sample.Player.Step(now)
			changed := false
			for i, op := range ops {
				changed = changed || motion.Read(op) != before[i]
			}
			if !active || !changed {
				t.Fatalf("%s did not sample an intermediate frame: active=%v before=%+v after=%+v", item.Key, active, before, paint(ops))
			}
		})
	}
}
