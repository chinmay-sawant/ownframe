package page

import (
	"context"
	"testing"

	"github.com/chinmay-sawant/ownframe/internal/motion"
)

// The redraw that turns retained layout state on lays the page out at its
// declared state, which undoes what a hook wrote earlier in the tick. The hooks
// run again after it, so the frame that tick presents is not the declared page.
func TestTickHooksRunAgainAfterTheRetainedStateRedraw(t *testing.T) {
	p, err := New(Config{HTML: elementWidthHTML, Width: 320, Height: 220})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	var results []bool
	p.AddTickHook(func(ctx context.Context) {
		ok, err := p.SetElementOverrides(ctx, "bar", []motion.LayoutOverride{{Property: "width", Value: "180px"}})
		if err != nil {
			t.Error(err)
		}
		results = append(results, ok)
	})
	if err := p.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 || results[0] || !results[1] {
		t.Fatalf("hook results %v, want [false true]: it owes the redraw, then applies after it in the same tick", results)
	}
	if bar, _ := p.BoxByID("bar"); bar.W != 180 {
		t.Fatalf("bar is %v wide after the first tick, want 180: it started a frame late", bar.W)
	}

	// With the state on, a tick runs the hook once.
	results = nil
	if err := p.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("a later tick ran the hook %d times, want 1", len(results))
	}
}
