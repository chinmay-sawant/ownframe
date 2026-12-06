package main

import (
	"fmt"
	"regexp"
	"strings"
)

// The page is a header, a tab bar, and one section. The title bar, the header with
// the catalog counts and the tab bar are fixed. Only the open section scrolls
// under them. A tab button carries
// data-action="tab-<id>"; the window loads the page routed to that action, and
// that page holds only the open tab's section. The other sections are not in
// the document, so nothing of them is laid out or painted.
//
// The markup lives in tmpl/*.html and is compiled by cmd/ownframegen into
// page_gen.go, so building a page writes the static HTML straight into one
// strings.Builder with no formatting and no reflection. After editing a
// template, run: go generate ./examples/blinkless-all

//go:generate go run ../../cmd/ownframegen -in tmpl -out page_gen.go -pkg main

const actionPrefix = "tab-"

// idAttr matches the id and data-action attributes the hidden copy drops.
var idAttr = regexp.MustCompile(` (id|data-action)="[^"]*"`)

// pinned is the block that stays at the top of the window while the open
// section scrolls: the dark title bar, the catalog text with the counts, and the
// tab bar. The window paints position:fixed boxes pinned to the viewport and
// does not move position:sticky ones, so the block is fixed. A hidden copy
// without ids or actions stays in the flow and holds the space the fixed block
// covers, so the section starts below it. The block is capped at 40% of the
// window height and scrolls inside that cap, so a short window never has it
// cover the whole page.
func (a *App) pinned(open Tab) string {
	block := a.selected(open) + a.header()

	return NewPinnedView().
		WithBlock(block).
		WithGap(idAttr.ReplaceAllString(block, "")).
		WithTabBar(a.tabBar(open.ID)).
		RenderString()
}

// header describes the catalog counts and the family idea.
func (a *App) header() string {
	cat := a.cat
	total := cat.Total()
	impl := cat.Count(StatusImplemented)

	var names []string

	handTabs, handProps := 0, 0

	for _, t := range a.tabs {
		names = append(names, t.Names()...)

		if !strings.HasPrefix(t.ID, "all-") && t.Count() > 0 {
			handTabs++
			handProps += t.Count()
		}
	}

	tally := map[string]int{}
	for _, n := range names {
		tally[a.rowStatus(n)]++
	}

	const percentScale = 100

	pct := 0.0
	if total > 0 {
		pct = percentScale * float64(impl) / float64(total)
	}

	return NewHeaderView().
		WithTotal(total).
		WithImplemented(impl).
		WithPercent(fmt.Sprintf("%.1f", pct)).
		WithCovered(len(names)).
		WithTabCount(len(a.tabs)).
		WithHandProps(handProps).
		WithHandTabs(handTabs).
		WithTallyImplemented(tally[StatusImplemented]).
		WithTallyExported(tally[StatusExported]).
		WithTallyPartial(tally[StatusPartial]).
		WithTallyUnsupported(tally[StatusUnsupported]).
		WithTallyExperimental(tally[StatusExperimentalLearning]).
		RenderString()
}

// selected is the slim bar above the header: the page title on the left and
// the open tab on the right.
func (a *App) selected(open Tab) string {
	return NewSelectedView().WithOpenTitle(open.Title).WithOpenCount(open.Count()).RenderString()
}

// tabBar draws the buttons. The open tab is dark. Each label shows its count.
func (a *App) tabBar(open string) string {
	view := NewTabbarView()
	prevTag := ""

	for _, t := range a.tabs {
		item := TabbarViewTab{
			HasGroup: t.Tag != "" && t.Tag != prevTag,
			Class:    "tab",
			ID:       t.ID,
			Title:    t.Title,
			Count:    t.Count(),
			HasTag:   t.Tag != "",
			TagText:  t.Tag,
		}
		item.GroupText = t.Tag
		prevTag = t.Tag

		if t.ID == open {
			item.Class += " on"
		}

		view.AddTab(item)
	}

	return view.RenderString()
}

// section wraps the open tab's body with its title and one row per example.
func (a *App) section(t Tab) string {
	if t.Prepare != nil {
		t.Prepare()
	}

	head := ""
	if t.Head != nil {
		head = t.Head()
	}

	view := NewSectionView().
		WithID(t.ID).
		WithTitle(t.Title).
		WithHasTag(t.Tag != "").
		WithTagText(t.Tag).
		WithCount(t.Count()).
		WithExamples(len(t.Props)).
		WithHead(head)

	for _, p := range t.Props {
		row := SectionViewRow{
			Name:        p.Name,
			Status:      a.rowStatus(p.Name),
			Note:        p.Note,
			Description: p.Description,
			Validate:    p.validateText(),
			HasDemo:     p.Demo != nil,
		}
		row.StatusClass = strings.ReplaceAll(row.Status, " ", "-")

		if len(p.Covers) > 0 {
			row.Covers = " also covers " + strings.Join(p.Covers, ", ")
		}

		if p.Demo != nil {
			row.Demo = p.Demo()
		}

		view.AddRow(row)
	}

	return view.RenderString()
}

func (a *App) findTab(id string) (Tab, bool) {
	for _, t := range a.tabs {
		if t.ID == id {
			return t, true
		}
	}

	return Tab{}, false
}

// Page returns the whole document with tab id open, falling back to the first
// tab when id is unknown.
func (a *App) Page(id string) string {
	open, ok := a.findTab(id)
	if !ok && len(a.tabs) > 0 {
		open = a.tabs[0]
	}

	if open.Prepare != nil {
		open.Prepare()
	}

	return NewPageView().WithPinned(a.pinned(open)).WithSection(a.section(open)).RenderString()
}
