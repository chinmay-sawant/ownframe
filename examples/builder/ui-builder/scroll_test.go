package main

import (
	"context"
	"math"
	"testing"

	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe/pagetest"
)

func scrollCenterTargetIntoView(t *testing.T, ctx context.Context, a *builderApp, find func() (ownframe.Box, bool)) {
	t.Helper()
	a.updateCenterScrollMetrics()

	box, ok := find()
	if !ok {
		t.Fatal("missing interaction target")
	}
	if !box.HasOverflowClip {
		return
	}

	clipTop := box.OverflowClip[1]
	clipBottom := clipTop + box.OverflowClip[3]
	delta := 0.0
	switch {
	case box.Y < clipTop:
		delta = box.Y - clipTop
	case box.Y+box.H > clipBottom:
		delta = box.Y + box.H - clipBottom
	default:
		return
	}

	offset := a.center.Offset()
	if delta > 0 {
		offset += int(math.Ceil(delta))
	} else {
		offset += int(math.Floor(delta))
	}
	a.center.ScrollTo(offset)
	a.scrollDirty = true
	if err := a.refresh(ctx); err != nil {
		t.Fatal(err)
	}
	a.updateCenterScrollMetrics()
	a.centerMeasurePending = false

	box, ok = find()
	if !ok {
		t.Fatal("interaction target disappeared after scrolling")
	}
	if box.Y < clipTop || box.Y+box.H > clipBottom {
		t.Fatalf("target remains outside its center viewport after scrolling: box=%+v clip=%v", box, box.OverflowClip)
	}
}

func scrollCenterIDIntoView(t *testing.T, ctx context.Context, a *builderApp, id string) {
	t.Helper()
	scrollCenterTargetIntoView(t, ctx, a, func() (ownframe.Box, bool) {
		return pagetest.BoxByID(a.page, id)
	})
}

func scrollCenterIDWithRoomBelow(t *testing.T, ctx context.Context, a *builderApp, id string, roomBelow float64) {
	t.Helper()
	scrollCenterIDIntoView(t, ctx, a, id)
	for range 64 {
		box, ok := pagetest.BoxByID(a.page, id)
		if !ok {
			t.Fatalf("missing interaction target %q", id)
		}
		if !box.HasOverflowClip || box.Y+roomBelow <= box.OverflowClip[1]+box.OverflowClip[3] {
			return
		}

		viewport := a.centerViewport()
		before := a.center.Offset()
		handled, err := a.handleWheel(ctx, viewport.X+viewport.W/2, viewport.Y+viewport.H/2, 0, -6)
		if err != nil {
			t.Fatal(err)
		}
		if !handled || a.center.Offset() <= before {
			t.Fatalf("center scroll did not make room below %q", id)
		}
		if err := a.refreshOnResize(ctx); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatalf("could not make %.0fpx of room below %q", roomBelow, id)
}

func scrollCenterActionIntoView(t *testing.T, ctx context.Context, a *builderApp, action string) {
	t.Helper()
	scrollCenterTargetIntoView(t, ctx, a, func() (ownframe.Box, bool) {
		return pagetest.BoxByAction(a.page, action)
	})
}

func scrollCenterUntilActionRenders(t *testing.T, ctx context.Context, a *builderApp, action string) {
	t.Helper()
	for range 256 {
		if _, ok := pagetest.BoxByAction(a.page, action); ok {
			return
		}
		if a.center.Offset() >= a.center.Metrics().MaxOffset() {
			break
		}

		viewport := a.centerViewport()
		before := a.center.Offset()
		handled, err := a.handleWheel(ctx, viewport.X+viewport.W/2, viewport.Y+viewport.H/2, 0, -4)
		if err != nil {
			t.Fatal(err)
		}
		if !handled || a.center.Offset() <= before {
			t.Fatalf("center scroll did not advance while searching for action %q", action)
		}
		if err := a.refreshOnResize(ctx); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatalf("action %q was not rendered while scrolling the center viewport", action)
}

func TestCatalogScrollRangeSurvivesWheelAndNativeDrag(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a, err := newBuilderApp()
	if err != nil {
		t.Fatal(err)
	}
	a.page.SetSize(900, 610)
	if err := a.page.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	if err := a.refreshOnResize(ctx); err != nil {
		t.Fatal(err)
	}
	initial := a.center.Metrics()
	if initial.MaxOffset() == 0 {
		t.Fatal("compact catalog should overflow")
	}
	viewport := a.centerViewport()
	for range 3 {
		if _, err := a.handleWheel(ctx, viewport.X+viewport.W/2, viewport.Y+20, 0, -1); err != nil {
			t.Fatal(err)
		}
		if err := a.refreshOnResize(ctx); err != nil {
			t.Fatal(err)
		}
		if a.center.Metrics().Content != initial.Content {
			t.Fatalf("scroll changed intrinsic content height: before=%+v after=%+v", initial, a.center.Metrics())
		}
	}
	before := a.center.Offset()
	thumb, ok := pagetest.BoxByID(a.page, builderScrollThumbID)
	if !ok {
		t.Fatal("missing reusable thumb")
	}
	x, y := thumb.X+thumb.W/2, thumb.Y+thumb.H/2
	claimed, err := a.page.Testing().BeginDrag(ctx, x, y)
	if err != nil || !claimed {
		t.Fatalf("begin drag: claimed=%v err=%v", claimed, err)
	}
	if err := a.page.Testing().MoveDrag(ctx, x, y+40); err != nil {
		t.Fatal(err)
	}
	if err := a.page.Testing().EndDrag(ctx); err != nil {
		t.Fatal(err)
	}
	if a.center.Offset() <= before {
		t.Fatal("native drag did not advance catalog")
	}
	a.tab = "dialog"
	a.dialog.open = true
	before = a.center.Offset()
	if _, err := a.handleWheel(ctx, x, y, 0, -1); err != nil {
		t.Fatal(err)
	}
	if a.center.Offset() != before {
		t.Fatal("modal allowed background scrolling")
	}
}
