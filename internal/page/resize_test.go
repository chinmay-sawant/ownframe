package page

import (
	"context"
	"math"
	"testing"

	"github.com/chinmay-sawant/ownframe/internal/host"
)

const resizeHTML = `<style>#a:hover{background:#eee}</style>
<div id="a" style="display:block;resize:both;overflow:auto;width:200px;height:60px;background:#ddd">box</div>
<div id="b" style="display:block;width:100px;height:30px">plain</div>`

func TestResizeDragPersistsAcrossRedraws(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	p := editPage(t, resizeHTML)

	a, _ := p.BoxByID("a")
	if a.Declared["resize"] == "" {
		t.Skip("the pinned blinkless does not export Box.Declared[\"resize\"] yet; run with the local blinkless workspace")
	}

	if a.Declared["resize"] != "both" {
		t.Fatalf("resize declared as %q, want both", a.Declared["resize"])
	}

	before := len(p.draw.Display.Ops)
	if !p.resize.have || before == 0 {
		t.Fatal("grip not painted")
	}

	gx, gy := a.X+a.W-4, a.Y+a.H-4
	if err := p.Hover(ctx, gx, gy); err != nil {
		t.Fatal(err)
	}
	if got := p.CursorShape(); got != host.ShapeResizeNWSE {
		t.Fatalf("cursor over grip = %v", got)
	}

	if ok, err := p.BeginDrag(ctx, gx, gy); err != nil || !ok {
		t.Fatalf("BeginDrag = %v, %v", ok, err)
	}
	if err := p.MoveDrag(ctx, gx+50, gy+20); err != nil {
		t.Fatal(err)
	}
	if err := p.EndDrag(ctx); err != nil {
		t.Fatal(err)
	}

	a, _ = p.BoxByID("a")
	if math.Abs(a.W-250) > 0.5 || math.Abs(a.H-80) > 0.5 {
		t.Fatalf("size after drag = %vx%v, want 250x80", a.W, a.H)
	}

	// A hover change redraws (the sheet has :hover); the size must stay.
	if err := p.Hover(ctx, a.X+5, a.Y+5); err != nil {
		t.Fatal(err)
	}
	if err := p.Hover(ctx, 5, 5000); err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}

	a, _ = p.BoxByID("a")
	if math.Abs(a.W-250) > 0.5 || math.Abs(a.H-80) > 0.5 {
		t.Fatalf("size after redraw = %vx%v, want 250x80", a.W, a.H)
	}

	if !p.resize.have || len(p.draw.Display.Ops) < before {
		t.Fatalf("grip lost after redraw: have=%v ops=%d before=%d", p.resize.have, len(p.draw.Display.Ops), before)
	}

	// Minimum clamp.
	gx, gy = a.X+a.W-4, a.Y+a.H-4
	if ok, _ := p.BeginDrag(ctx, gx, gy); !ok {
		t.Fatal("second drag not claimed")
	}
	_ = p.MoveDrag(ctx, gx-1000, gy-1000)
	_ = p.EndDrag(ctx)

	if a, _ = p.BoxByID("a"); math.Abs(a.W-resizeMin) > 0.5 || math.Abs(a.H-resizeMin) > 0.5 {
		t.Fatalf("clamped size = %vx%v", a.W, a.H)
	}

	// A plain box has no grip.
	b, _ := p.BoxByID("b")
	if ok, _ := p.BeginDrag(ctx, b.X+b.W-4, b.Y+b.H-4); ok {
		t.Fatal("plain box claimed a drag")
	}
}
