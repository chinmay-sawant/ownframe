package render_test

import (
	"context"
	"strings"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/render"
)

// TestDisplayIsReachableFromGoGpui is the guard for the display-list export.
// The operations live behind the engine's internal/ rule, so the published
// module cannot hand them over. This test fails to build if that export goes
// away or if the replace directive in go.mod is dropped.
func TestDisplayIsReachableFromGoGpui(t *testing.T) {
	t.Parallel()

	display, err := render.DisplayList(
		context.Background(),
		`<h1 style="color:#036">Sign in</h1><p id="hi" data-action="go">Hello</p>`,
		320,
		200,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(display.Ops) == 0 {
		t.Fatal("no ops")
	}

	if len(display.Order) != len(display.Ops) {
		t.Fatalf("order covers %d of %d ops", len(display.Order), len(display.Ops))
	}

	if display.Width <= 0 || display.Height <= 0 {
		t.Fatalf("canvas %dx%d", display.Width, display.Height)
	}
}

func TestDisplayListStateForwardsRetainStateAndCullWindow(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	src := `<body style="margin:0"><div id="top" style="height:20px;background:#111"></div>` +
		`<div id="far" style="margin-top:500px;height:20px;background:#222"></div></body>`

	cache, err := render.NewCache(ctx, src, 200, 100, render.State{RetainState: true})
	if err != nil {
		t.Fatal(err)
	}

	full, err := render.DisplayListState(ctx, src, 200, 100, render.State{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := render.RelayoutElement(ctx, cache.Styled(), full, "top", layout.Options{}); err == nil ||
		!strings.Contains(err.Error(), "no retained layout state") {
		t.Fatalf("expected no-retained-state error for RetainState:false, got %v", err)
	}

	retained, err := render.DisplayListState(ctx, src, 200, 100, render.State{RetainState: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := render.RelayoutElement(ctx, cache.Styled(), retained, "top", layout.Options{}); err != nil &&
		strings.Contains(err.Error(), "no retained layout state") {
		t.Fatalf("DisplayListState(RetainState:true) did not forward RetainState: %v", err)
	}

	culled, err := render.DisplayListState(ctx, src, 200, 100, render.State{
		CullWindow: &layout.CullWindow{TopPx: 0, BottomPx: 60},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(culled.Ops) >= len(full.Ops) {
		t.Fatalf("culled ops = %d, full = %d; expected CullWindow to reduce ops", len(culled.Ops), len(full.Ops))
	}
}
