package main

import (
	"context"
	"math"
	"strings"
	"testing"
)

// TestSideWheelScrollsTabList wheels over the pinned tab list in a short
// window and checks the last tab button comes into the visible list.
func TestSideWheelScrollsTabList(t *testing.T) {
	app, err := NewApp(catalogPath())
	if err != nil {
		t.Fatal(err)
	}

	for _, tab := range app.tabs {
		t.Run(tab.ID, func(t *testing.T) {
			t.Parallel()
			sideWheelCheck(t, app, tab.ID)
		})
	}
}

func sideWheelCheck(t *testing.T, app *App, id string) {
	t.Helper()

	ctx := context.Background()

	page, err := app.NewPage(ctx, id, 1000, 500)
	if err != nil {
		t.Fatal(err)
	}

	find := func(id string) (x, y, w, h float64) {
		for _, b := range page.Boxes() {
			if b.ID == id {
				return b.X, b.Y, b.W, b.H
			}
		}
		t.Fatalf("no box %q", id)

		return
	}

	sx, sy, sw, sh := find("side")
	_, _, _, ih := find("side-in")
	t.Logf("side %v,%v %vx%v inner h %v", sx, sy, sw, sh, ih)

	if ih <= sh {
		t.Skip("tab list fits")
	}

	last := "tab-btn-" + app.tabs[len(app.tabs)-1].ID
	_, ly, _, lh := find(last)

	if ly+lh <= sy+sh {
		t.Fatalf("last tab already visible")
	}

	for i := 0; i < 200; i++ {
		if _, err = sideWheel(page)(ctx, sx+sw/2, sy+sh/2, 0, -1); err != nil {
			t.Fatal(err)
		}
	}

	_, ly, _, lh = find(last)
	_, sy, _, sh = find("side")

	if ly+lh > sy+sh+0.5 {
		t.Errorf("last tab bottom %v below list bottom %v", ly+lh, sy+sh)
	}
}

// TestSideScrollPreservedOnTabClick verifies that scrolling the right-side tab
// list and clicking a tab (such as "Text and fonts 1/7") keeps the sidebar
// scrolled to that selection instead of jumping back to the top.
func TestSideScrollPreservedOnTabClick(t *testing.T) {
	app, err := NewApp(catalogPath())
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	page, err := app.NewPage(ctx, app.FirstTab(), 1000, 500)
	if err != nil {
		t.Fatal(err)
	}

	const targetID = "all-text-1"
	btnID := "tab-btn-" + targetID

	scrollTabIntoView(t, ctx, page, btnID)

	sideBefore, inBefore := sideScrollBoxes(page)
	if sideBefore == nil || inBefore == nil {
		t.Fatal("missing side or side-in box before click")
	}

	offBefore := sideBefore.Y - inBefore.Y
	if offBefore <= 0 {
		t.Fatalf("expected sidebar to be scrolled before click, got offset %v", offBefore)
	}

	var cx, cy float64
	found := false
	for _, b := range page.Probe().Display().Boxes {
		if b.ID == btnID {
			cx, cy, found = b.X+b.W/2, b.Y+b.H/2, true
		}
	}
	if !found {
		t.Fatalf("missing button %s", btnID)
	}

	if err = page.Click(ctx, cx, cy); err != nil {
		t.Fatalf("click %s: %v", targetID, err)
	}

	doc := page.HTML()
	if !strings.Contains(doc, `id="sec-`+targetID+`"`) {
		t.Fatalf("after click: page did not load section %s", targetID)
	}

	if !strings.Contains(doc, `id="`+btnID+`" class="tab on"`) {
		t.Fatalf("after click: button %s is not highlighted", btnID)
	}

	sideAfter, inAfter := sideScrollBoxes(page)
	if sideAfter == nil || inAfter == nil {
		t.Fatal("missing side or side-in box after click")
	}

	offAfter := sideAfter.Y - inAfter.Y
	if math.Abs(offAfter-offBefore) > 1 {
		t.Errorf("sidebar scroll offset changed on tab click: before=%v after=%v", offBefore, offAfter)
	}

	var btnAfterY, btnAfterH float64
	found = false
	for _, b := range page.Boxes() {
		if b.ID == btnID {
			btnAfterY, btnAfterH, found = b.Y, b.H, true
		}
	}
	if !found {
		t.Fatalf("missing button %s after click", btnID)
	}

	if btnAfterY < sideAfter.Y-0.5 || btnAfterY+btnAfterH > sideAfter.Y+sideAfter.H+0.5 {
		t.Errorf("highlighted tab %s [%v,%v] fell outside sidebar [%v,%v]",
			btnID, btnAfterY, btnAfterY+btnAfterH, sideAfter.Y, sideAfter.Y+sideAfter.H)
	}
}

func TestSideWheelBackToTopHasNoClipping(t *testing.T) {
	app, err := NewApp(catalogPath())
	if err != nil {
		t.Fatal(err)
	}

	const winW, winH = 1917, 993

	ctx := context.Background()
	page, err := app.NewPage(ctx, "all-paint-4", winW, winH)
	if err != nil {
		t.Fatal(err)
	}

	boxOf := func(id string) (x, y, w, h float64) {
		for _, b := range page.Boxes() {
			if b.ID == id {
				return b.X, b.Y, b.W, b.H
			}
		}
		t.Fatalf("missing box %q", id)

		return 0, 0, 0, 0
	}

	_, sy, _, sh := boxOf("side")
	if math.Abs(sy) > 0.5 || math.Abs(sh-winH) > 0.5 {
		t.Errorf("sidebar should span 100%% of viewport height [0, %d], got [%v, %v]", winH, sy, sy+sh)
	}

	_, initNavY, _, _ := boxOf("tab-btn-nav")
	if initNavY < sy {
		t.Errorf("initial first tab clipped above sidebar: nav.Y=%v side.Y=%v", initNavY, sy)
	}

	side, _ := sideScrollBoxes(page)
	if _, err = sideWheel(page)(ctx, side.X+side.W/2, side.Y+side.H/2, 0, -1); err != nil {
		t.Fatal(err)
	}
	if _, err = sideWheel(page)(ctx, side.X+side.W/2, side.Y+side.H/2, 0, 1); err != nil {
		t.Fatal(err)
	}

	_, afterInY, _, _ := boxOf("side-in")
	_, afterNavY, _, _ := boxOf("tab-btn-nav")
	if math.Abs(afterInY-sy) > 0.5 {
		t.Errorf("scrolling back to top left side-in at y=%v, want %v", afterInY, sy)
	}
	if math.Abs(afterNavY-initNavY) > 0.5 {
		t.Errorf("scrolling back to top left first tab at y=%v, want %v", afterNavY, initNavY)
	}
}
