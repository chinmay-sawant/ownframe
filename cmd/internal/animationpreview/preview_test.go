package animationpreview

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

func TestEachStartButtonPlaysItsOwnKeyframes(t *testing.T) {
	fixtureDir := filepath.Join("..", "..", "..", "testdata", "animation")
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
				t.Fatalf("missing animation target %q", item.ID)
			}
			indices := motion.OperationIndices(page.Probe().Display(), box)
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
				t.Fatal("Start did not bind an animation player")
			}
			ops := motion.Resolve(page.Probe().Display(), indices)
			if len(indices) == 0 || len(ops) != len(indices) {
				t.Fatalf("resolved %d of %d target operations", len(ops), len(indices))
			}
			before := paint(ops)
			box, ok = previewwindow.FindBox(page.Boxes(), item.ID)
			if !ok || len(box.Animations) == 0 {
				t.Fatal("redrawn target has no animation metadata")
			}
			record := box.Animations[0]
			active := sample.Player.Step(sample.Start.Add(time.Duration(record.DelayStartMS+record.DurationMS/2) * time.Millisecond))
			changed := false
			for i, op := range ops {
				changed = changed || motion.Read(op) != before[i]
			}
			if !active || !changed {
				t.Fatalf("%s did not sample its keyframes: active=%v before=%+v after=%+v", item.Key, active, before, paint(ops))
			}
		})
	}
}
