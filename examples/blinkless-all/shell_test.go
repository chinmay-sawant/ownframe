package main

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/chinmay-sawant/ownframe"
)

// handCounts is how many properties each hand-built tab covers. They sum to
// 150. The generated tabs (ids starting "all-") cover the rest of the
// implemented properties.
var handCounts = map[string]int{
	"nav": 20, "shapes": 18, "motion": 6, "frag": 7, "read": 5, "svg": 5,
	"scroll": 34, "svg-paint": 20, "speech": 19, "rhythm": 5, "rhythm-grid": 4, "sizing": 4, "mathml": 3,
}

func newTestApp(t *testing.T) *App {
	t.Helper()

	app, err := NewApp(catalogPath())
	if err != nil {
		t.Fatal(err)
	}

	return app
}

func TestTabCounts(t *testing.T) {
	app := newTestApp(t)

	hand, total := 0, 0

	for _, tab := range app.tabs {
		total += tab.Count()

		if want, ok := handCounts[tab.ID]; ok {
			hand++

			if got := tab.Count(); got != want {
				t.Errorf("tab %s covers %d properties, want %d", tab.ID, got, want)
			}

			continue
		}

		// The media tabs hold a working player, not CSS properties.
		if tab.Count() == 0 && (tab.ID == audioTabID || tab.ID == "video") {
			continue
		}

		if !strings.HasPrefix(tab.ID, "all-") {
			t.Fatalf("unexpected tab %q", tab.ID)
		}
	}

	if hand != len(handCounts) {
		t.Fatalf("%d hand-built tabs, want %d", hand, len(handCounts))
	}

	if want := app.cat.Count(StatusImplemented); total != want {
		t.Fatalf("tabs cover %d properties, the catalog lists %d implemented", total, want)
	}
}

// TestNoPropertyTwice checks a property is on exactly one tab, once.
func TestNoPropertyTwice(t *testing.T) {
	app := newTestApp(t)
	seen := map[string]string{}

	for _, tab := range app.tabs {
		for _, name := range tab.Names() {
			if prev, dup := seen[name]; dup {
				t.Errorf("%s is on tab %s and on tab %s", name, prev, tab.ID)
			}

			seen[name] = tab.ID
		}
	}
}

// TestOnlyOpenTabIsInThePage proves toggling hides the rest: the page for one
// tab holds that tab's section and none of the other five.
func TestOnlyOpenTabIsInThePage(t *testing.T) {
	app := newTestApp(t)

	for _, open := range app.tabs {
		doc := app.Page(open.ID)

		for _, other := range app.tabs {
			has := strings.Contains(doc, fmt.Sprintf(`id="sec-%s"`, other.ID))
			if has != (other.ID == open.ID) {
				t.Errorf("page for %s: section %s present = %v", open.ID, other.ID, has)
			}

			// Every page still has all six buttons, each with its count.
			label := fmt.Sprintf("%s (%d)", other.Title, other.Count())
			if !strings.Contains(doc, label) {
				t.Errorf("page for %s lacks the tab label %q", open.ID, label)
			}
		}
	}
}

func TestHeaderCounts(t *testing.T) {
	app := newTestApp(t)
	head := app.header()

	for _, want := range []string{
		fmt.Sprintf("lists %d CSS properties", app.cat.Total()),
		fmt.Sprintf("%d are implemented", app.cat.Count(StatusImplemented)),
		"150 properties on 13 hand-built tabs",
		"A family is a group of properties that one example covers",
	} {
		if !strings.Contains(head, want) {
			t.Errorf("header lacks %q", want)
		}
	}

	sel := app.selected(app.tabs[0])
	if !strings.Contains(sel, "blinkless: all CSS properties") {
		t.Errorf("selected bar lacks updated title: %s", sel)
	}
}

func TestNewTabsAtBottomOfList(t *testing.T) {
	app := newTestApp(t)
	// The v0.1.14 tabs come first, then the two media tabs, which carry no tag.
	wantTail := []string{"scroll", "svg-paint", "speech", "rhythm", "rhythm-grid", "sizing", "mathml", "audio", "video"}
	tagged := len(wantTail) - 2

	if len(app.tabs) < len(wantTail) {
		t.Fatalf("only %d tabs, want at least %d", len(app.tabs), len(wantTail))
	}

	tail := app.tabs[len(app.tabs)-len(wantTail):]
	for i, want := range wantTail {
		if tail[i].ID != want {
			t.Errorf("tail tab %d = %q, want %q", i, tail[i].ID, want)
		}

		wantTag := "v0.1.14"
		if i >= tagged {
			wantTag = ""
		}

		if tail[i].Tag != wantTag {
			t.Errorf("tail tab %q Tag = %q, want %q", tail[i].ID, tail[i].Tag, wantTag)
		}
	}

	doc := app.Page(app.FirstTab())
	if !strings.Contains(doc, "v0.1.14 (new)") {
		t.Errorf("tab bar lacks v0.1.14 (new) group label")
	}
}

func TestScrollTabButtonsUpdateState(t *testing.T) {
	app := newTestApp(t)
	ctx := context.Background()

	page, err := app.NewPage(ctx, "scroll", 1200, 1400)
	if err != nil {
		t.Fatal(err)
	}

	clickID := func(id string) {
		t.Helper()
		for _, b := range page.Boxes() {
			if b.ID == id {
				if clickErr := page.Click(ctx, b.X+b.W/2, b.Y+b.H/2); clickErr != nil {
					t.Fatalf("click %s: %v", id, clickErr)
				}
				return
			}
		}
		t.Fatalf("button %q not found in boxes", id)
	}

	clickID("btn-scroll-sb-color-amber")
	if app.scrollDemo.scrollbarColor != "#b45309 #fef3c7" {
		t.Fatalf("scrollbarColor = %q, want amber", app.scrollDemo.scrollbarColor)
	}
	bodyColor := ""
	for _, b := range page.Probe().Display().Boxes {
		if b.Tag == "body" {
			bodyColor = b.Declared["scrollbar-color"]
		}
	}
	if bodyColor != "#b45309 #fef3c7" {
		t.Fatalf("body scrollbar-color after amber click = %q, want %q", bodyColor, "#b45309 #fef3c7")
	}

	// Check scroll-jump-snap button click + TakeScroll
	foundJump := false
	for _, b := range page.Boxes() {
		if b.Action == "scroll-jump-snap" {
			foundJump = true
			if clickErr := page.Click(ctx, b.X+b.W/2, b.Y+b.H/2); clickErr != nil {
				t.Fatalf("click scroll-jump-snap: %v", clickErr)
			}
			break
		}
	}
	if !foundJump {
		t.Fatal("scroll-jump-snap button not found")
	}
	foundSnap1 := false
	for _, b := range page.Boxes() {
		if b.ID == "sc-snap-1" {
			foundSnap1 = true
			t.Logf("sc-snap-1 box: Y=%v H=%v", b.Y, b.H)
		}
	}
	if !foundSnap1 {
		t.Fatal("sc-snap-1 box not found")
	}

	clickID("btn-scroll-sb-width-thin")
	if app.scrollDemo.scrollbarWidth != "thin" {
		t.Fatalf("scrollbarWidth = %q, want thin", app.scrollDemo.scrollbarWidth)
	}

	clickID("btn-scroll-sb-gutter-both")
	if app.scrollDemo.scrollbarGutter != "stable both-edges" {
		t.Fatalf("scrollbarGutter = %q, want stable both-edges", app.scrollDemo.scrollbarGutter)
	}

	clickID("btn-scroll-beh-auto")
	if app.scrollDemo.scrollBehavior != "auto" {
		t.Fatalf("scrollBehavior = %q, want auto", app.scrollDemo.scrollBehavior)
	}

	clickID("btn-scroll-snap-mand")
	if app.scrollDemo.snapType != "y mandatory" {
		t.Fatalf("snapType = %q, want y mandatory", app.scrollDemo.snapType)
	}

	// Verify id-less jump/banner buttons inside id-bearing .demo wrappers fire.
	foundJump = false
	for _, b := range page.Boxes() {
		if b.Action == "scroll-jump-snap" {
			foundJump = true
			t.Logf("scroll-jump-snap box: ID=%q Tag=%q X=%v Y=%v W=%v H=%v", b.ID, b.Tag, b.X, b.Y, b.W, b.H)
		}
	}
	if !foundJump {
		t.Fatal("scroll-jump-snap missing")
	}
	for _, b := range page.Boxes() {
		if b.Action == "scroll-oa-toggle-banner" {
			if clickErr := page.Click(ctx, b.X+b.W/2, b.Y+b.H/2); clickErr != nil {
				t.Fatalf("click scroll-oa-toggle-banner: %v", clickErr)
			}
			break
		}
	}
	if !app.scrollDemo.anchorBanner {
		t.Fatal("clicking id-less scroll-oa-toggle-banner inside .demo did not toggle anchorBanner")
	}
}

// TestEveryTabRenders lays each tab out through the engine and draws it.
func TestEveryTabRenders(t *testing.T) {
	app := newTestApp(t)

	for _, tab := range app.tabs {
		t.Run(tab.ID, func(t *testing.T) {
			t.Parallel()

			page, err := app.NewPage(context.Background(), tab.ID, 1000, 800)
			if err != nil {
				t.Fatalf("tab %s: %v", tab.ID, err)
			}

			if len(page.Probe().PNG()) == 0 {
				t.Errorf("tab %s drew an empty picture", tab.ID)
			}
		})
	}
}

// TestEveryRowHasItsShowcaseRightBelow checks the layout the user asked for:
// each example's showcase sits directly under its own row, before the next
// row starts, instead of one block after all the rows.
func TestEveryRowHasItsShowcaseRightBelow(t *testing.T) {
	app := newTestApp(t)

	for _, tab := range app.tabs {
		doc := app.Page(tab.ID)
		last := -1

		for _, p := range tab.Props {
			if p.Demo == nil {
				t.Errorf("tab %s: %s has no Demo", tab.ID, p.Name)

				continue
			}

			row := strings.Index(doc, fmt.Sprintf(`id="row-%s"`, p.Name))
			demo := strings.Index(doc, fmt.Sprintf(`id="demo-%s"`, p.Name))

			if row < 0 || demo < row || row < last {
				t.Errorf("tab %s: %s row at %d, demo at %d, previous row at %d", tab.ID, p.Name, row, demo, last)
			}

			if strings.TrimSpace(p.Demo()) == "" {
				t.Errorf("tab %s: %s has an empty showcase", tab.ID, p.Name)
			}

			last = row
		}
	}
}

// TestClickingATabLoadsThatTab clicks each tab button the way the window does
// and checks the page now holds that tab's section and none of the others.
func TestClickingATabLoadsThatTab(t *testing.T) {
	app := newTestApp(t)
	ctx := context.Background()

	for _, target := range app.tabs {
		t.Run(target.ID, func(t *testing.T) {
			t.Parallel()

			page, err := app.NewPage(ctx, app.FirstTab(), 1000, 800)
			if err != nil {
				t.Fatal(err)
			}

			// A button below the fold of the pinned tab list is clipped out of
			// view and takes no click, as in a browser. Wheel the list until the
			// button is inside it, the way a person reaches a far tab.
			scrollTabIntoView(t, ctx, page, "tab-btn-"+target.ID)

			var x, y float64

			found := false

			for _, b := range page.Probe().Display().Boxes {
				if b.ID == "tab-btn-"+target.ID {
					x, y, found = b.X+b.W/2, b.Y+b.H/2, true
				}
			}

			if !found {
				t.Fatalf("no button for tab %s", target.ID)
			}

			if err = page.Click(ctx, x, y); err != nil {
				t.Fatalf("click %s: %v", target.ID, err)
			}

			doc := page.HTML()
			for _, other := range app.tabs {
				has := strings.Contains(doc, fmt.Sprintf(`id="sec-%s"`, other.ID))
				if has != (other.ID == target.ID) {
					t.Errorf("after clicking %s: section %s present = %v", target.ID, other.ID, has)
				}
			}

			if len(page.Probe().PNG()) == 0 { //nolint:contextcheck // Probe().PNG() takes no context
				t.Errorf("after clicking %s: empty picture", target.ID)
			}
		})
	}
}

func TestUnknownTabHandling(t *testing.T) {
	app := newTestApp(t)
	ctx := context.Background()

	if _, err := app.NewPage(ctx, "no-such-tab", 1000, 800); err == nil {
		t.Fatal("NewPage with unknown tab succeeded, want error")
	}

	doc := app.Page("no-such-tab")
	if !strings.Contains(doc, fmt.Sprintf(`id="sec-%s"`, app.FirstTab())) {
		t.Errorf("Page with unknown tab did not fall back to first tab %q", app.FirstTab())
	}
}

func TestHeaderEmptyCatalogNoNaN(t *testing.T) {
	t.Parallel()

	app := &App{cat: &Catalog{status: map[string]string{}}}
	head := app.header()
	if strings.Contains(head, "NaN") {
		t.Fatalf("empty catalog header contains NaN: %s", head)
	}
	if !strings.Contains(head, "(0.0%)") {
		t.Fatalf("empty catalog header missing (0.0%%): %s", head)
	}
}

func TestGenTabsComputeLazily(t *testing.T) {
	computed := 0
	rows := []genProp{{Name: "color", Accepted: "<color>", Sample: "#c0392b", Group: "fx"}}
	set := newGenSet(rows)
	tab := Tab{
		ID:      "all-test",
		Title:   "Test",
		Prepare: func() { set.once.Do(func() { computed++; set.compute() }) },
	}

	if computed != 0 || set.res != nil {
		t.Fatalf("genSet computed eagerly before tab render: computed=%d res=%v", computed, set.res)
	}

	tab.Prepare()
	tab.Prepare()

	if computed != 1 || len(set.res) != 1 {
		t.Fatalf("genSet did not compute once lazily: computed=%d res=%v", computed, set.res)
	}
}

// scrollTabIntoView wheels the pinned side list until the box with id lies
// wholly inside it, failing if it never does.
func scrollTabIntoView(t *testing.T, ctx context.Context, page *ownframe.Page, id string) {
	t.Helper()

	boxOf := func(want string) (ownframe.Box, bool) {
		for _, b := range page.Boxes() {
			if b.ID == want {
				return b, true
			}
		}

		return ownframe.Box{}, false
	}

	const maxWheels = 400

	for range maxWheels {
		side, ok := boxOf("side")
		btn, found := boxOf(id)

		if !ok || !found {
			t.Fatalf("missing side list or button %s", id)
		}

		if btn.Y >= side.Y && btn.Y+btn.H <= side.Y+side.H {
			return
		}

		if _, err := sideWheel(page)(ctx, side.X+side.W/2, side.Y+side.H/2, 0, -1); err != nil {
			t.Fatal(err)
		}
	}

	t.Fatalf("could not scroll %s into view", id)
}

func TestScrollPaddingPresetsReloadBodyInset(t *testing.T) {
	app := newTestApp(t)
	ctx := context.Background()

	page, err := app.NewPage(ctx, "scroll", 1200, 3000)
	if err != nil {
		t.Fatal(err)
	}

	click := func(id string) {
		t.Helper()
		for _, b := range page.Boxes() {
			if b.ID == id {
				if clickErr := page.Click(ctx, b.X+b.W/2, b.Y+b.H/2); clickErr != nil {
					t.Fatalf("click %s: %v", id, clickErr)
				}
				return
			}
		}
		t.Fatalf("button %q not found", id)
	}
	bodyPad := func() string {
		for _, b := range page.Probe().Display().Boxes {
			if b.Tag == "body" {
				return b.Declared["scroll-padding-top"]
			}
		}
		return ""
	}
	guideTop := func() float64 {
		for _, b := range page.Boxes() {
			if b.ID == "sc-pad-guide" {
				return b.Y
			}
		}
		t.Fatal("sc-pad-guide missing")
		return 0
	}

	if got := bodyPad(); got != "120px" {
		t.Fatalf("initial body scroll-padding-top = %q, want 120px", got)
	}
	click("btn-scroll-pad-60")
	if got := bodyPad(); got != "60px" {
		t.Fatalf("after 60px preset body scroll-padding-top = %q, want 60px", got)
	}
	if got := guideTop(); got != 60 {
		t.Fatalf("guide line top = %v, want 60 (pinned at the inset)", got)
	}
	click("btn-scroll-padsnap-mand")
	if app.scrollDemo.snapType != "y mandatory" {
		t.Fatalf("snapType = %q, want y mandatory", app.scrollDemo.snapType)
	}
}
