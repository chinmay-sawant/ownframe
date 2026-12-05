package main

import (
	"fmt"
	"html"
	"regexp"
	"strings"
)

// The page is a header, a tab bar, and one section. The title bar, the header with
// the catalog counts and the tab bar are fixed. Only the open section scrolls
// under them. A tab button carries
// data-action="tab-<id>"; the window loads the page routed to that action, and
// that page holds only the open tab's section. The other sections are not in
// the document, so nothing of them is laid out or painted.

const actionPrefix = "tab-"

// pageStyle is shared by every tab page.
const pageStyle = `
body{margin:0;padding:16px 262px 16px 16px;background:#f6f4ee;color:#1f2937;font-family:sans-serif;font-size:14px}
.top{position:fixed;top:0;left:16px;right:262px;z-index:10;background:#f6f4ee;padding:8px 0 0 0;box-sizing:border-box;max-height:40vh;overflow:auto}
.topgap{position:static;visibility:hidden;opacity:0;margin:-16px 0 8px 0;overflow:hidden}
.top .head{padding:6px 12px;margin-bottom:8px}
.top .head p{margin:2px 0;font-size:12px;line-height:1.3}
.top .nums{gap:6px;margin:6px 0 0 0}
.top .num{padding:3px 8px;font-size:12px}
.top .num b{font-size:13px}
.sel{display:flex;justify-content:space-between;align-items:center;margin:0 0 8px 0;padding:6px 12px;background:#1f2937;color:#fff;border-radius:8px}
.sel-title{font-size:16px;font-weight:bold}
.sel-cur{font-size:14px}
.head{background:#fff;border:1px solid #d6d1c4;border-radius:8px;padding:12px 16px;margin-bottom:12px}
.head h1{margin:0 0 6px 0;font-size:20px}
.head p{margin:4px 0;line-height:1.4}
.nums{display:flex;flex-wrap:wrap;gap:8px;margin:8px 0}
.num{background:#f1efe7;border-radius:6px;padding:6px 10px}
.num b{font-size:16px}
.tabs{display:flex;flex-direction:column;gap:4px;padding:8px 8px 8px 0;box-sizing:border-box}
.tabs-group{margin:8px 0 2px 0;padding:4px 8px;font-size:11px;font-weight:bold;color:#1e40af;background:#dbeafe;border-radius:4px}
.side{position:fixed;top:0;bottom:0;right:16px;width:230px;height:100vh;overflow:hidden;z-index:11;background:#f6f4ee;box-sizing:border-box}
.sidebar{position:absolute;right:0;width:4px;height:30%;background:#9ca3af;border-radius:2px}
.side .tab{padding:6px 10px;font-size:12px}
.tab{padding:8px 12px;border:1px solid #c9c3b3;border-radius:6px;background:#ebe7da;cursor:pointer}
.tab.on{background:#1f2937;color:#fff;border-color:#1f2937}
.tab-tag{display:inline-block;margin-left:6px;padding:0 5px;border-radius:8px;font-size:10px;background:#dbeafe;color:#1e40af}
.tab.on .tab-tag{background:#3b82f6;color:#fff}
.sec{background:#fff;border:1px solid #d6d1c4;border-radius:8px;padding:12px 16px}
.sec h2{margin:0 0 4px 0;font-size:17px}
.sec .sub{color:#6b7280;margin:0 0 10px 0}
.row{margin:0 0 14px 0;padding:0 0 12px 0;border-bottom:1px solid #eee9db}
.rowhead{display:flex;flex-wrap:wrap;gap:10px;align-items:flex-start}
.row .name{flex:0 0 auto;max-width:100%;min-width:230px;font-family:monospace;font-size:13px;overflow-wrap:anywhere}
.row .note{color:#4b5563;flex:1 1 240px;min-width:0;line-height:1.35}
.row .wide{flex:0 0 100%;width:100%;box-sizing:border-box}
.demo{margin:8px 0 0 0;padding:10px 12px;background:#faf8f2;border:1px solid #e6e1d2;border-radius:6px}
.st{display:inline-block;padding:1px 7px;border-radius:10px;font-size:12px;margin-left:6px}
.st.implemented{background:#bbf7d0}.st.exported{background:#dbeafe;color:#1e40af}.st.partial{background:#fde68a}.st.unsupported{background:#fecaca}.st.experimental-learning{background:#e9d5ff;color:#6b21a8}
`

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
	gap := idAttr.ReplaceAllString(block, "")

	return `<div id="top" class="top">` + block + `</div><div class="top topgap">` + gap + `</div>` +
		`<div id="side" class="side"><div id="side-in" style="position:relative;top:0px">` + a.tabBar(open.ID) + `</div>` +
		`<div id="side-bar" class="sidebar" style="top:0px"></div></div>`
}

// idAttr matches the id and data-action attributes the hidden copy drops.
var idAttr = regexp.MustCompile(` (id|data-action)="[^"]*"`)

// Header describes the catalog counts and the family idea.
func (a *App) header() string {
	cat := a.cat
	total := cat.Total()
	impl := cat.Count(StatusImplemented)

	var names []string
	handTabs, handProps := 0, 0
	for _, t := range a.tabs {
		names = append(names, t.Names()...)
		if !strings.HasPrefix(t.ID, "all-") {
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

	var b strings.Builder

	b.WriteString(`<div class="head">`)
	fmt.Fprintf(&b, `<p>The catalog lists %d CSS properties. %d are implemented (%.1f%%). `+
		`This window covers %d of them on %d tabs: %d properties on %d hand-built tabs, and the rest on generated tabs. `+
		`%d implemented, %d exported, %d partial, %d unsupported, %d experimental learning.</p>`,
		total, impl, pct, len(names), len(a.tabs), handProps, handTabs,
		tally[StatusImplemented], tally[StatusExported], tally[StatusPartial], tally[StatusUnsupported], tally[StatusExperimentalLearning])
	b.WriteString(`<p>A family is a group of properties that one example covers. ` +
		`Two example boxes can stand for eight properties, so the tab count is the number of ` +
		`properties, not the number of boxes. Each row says which ones it also covers.</p>`)
	b.WriteString(`</div>`)

	return b.String()
}

// selected is the slim bar above the header: the page title on the left and
// the open tab on the right.
func (a *App) selected(open Tab) string {
	return `<div id="selected" class="sel"><span class="sel-title">blinkless: all CSS properties</span>` +
		`<span class="sel-cur">Selected: ` + html.EscapeString(open.Title) + fmt.Sprintf(` (%d)`, open.Count()) + `</span></div>`
}

// tabBar draws the buttons. The open tab is dark. Each label shows its count.
func (a *App) tabBar(open string) string {
	var b strings.Builder

	b.WriteString(`<div class="tabs">`)

	prevTag := ""
	for _, t := range a.tabs {
		if t.Tag != "" && t.Tag != prevTag {
			fmt.Fprintf(&b, `<div class="tabs-group">%s (new)</div>`, html.EscapeString(t.Tag))
		}
		prevTag = t.Tag

		class := "tab"
		if t.ID == open {
			class += " on"
		}

		tag := ""
		if t.Tag != "" {
			tag = `<span class="tab-tag">` + html.EscapeString(t.Tag) + `</span>`
		}

		fmt.Fprintf(&b, `<div id="tab-btn-%s" class="%s" data-action="%s%s">%s (%d)%s</div>`,
			t.ID, class, actionPrefix, t.ID, html.EscapeString(t.Title), t.Count(), tag)
	}

	b.WriteString(`</div>`)

	return b.String()
}

// section wraps the open tab's body with its title and one row per example.
func (a *App) section(t Tab) string {
	if t.Prepare != nil {
		t.Prepare()
	}

	var b strings.Builder

	tag := ""
	if t.Tag != "" {
		tag = `<span class="tab-tag">` + html.EscapeString(t.Tag) + `</span>`
	}

	fmt.Fprintf(&b, `<div class="sec" id="sec-%s"><h2>%s%s</h2><p class="sub">%d properties, %d examples</p>`,
		t.ID, html.EscapeString(t.Title), tag, t.Count(), len(t.Props))

	if t.Head != nil {
		b.WriteString(t.Head())
	}

	for _, p := range t.Props {
		st := a.rowStatus(p.Name)
		covers := ""

		if len(p.Covers) > 0 {
			covers = " also covers " + html.EscapeString(strings.Join(p.Covers, ", "))
		}

		fmt.Fprintf(&b, `<div class="row" id="row-%s"><div class="rowhead"><div class="name">%s<span class="st %s">%s</span></div>`+
			`<div class="note">%s%s</div>`+
			`<div class="note wide"><b>Description:</b> %s</div><div class="note wide"><b>Validate:</b> %s</div></div>`,
			html.EscapeString(p.Name), html.EscapeString(p.Name), strings.ReplaceAll(st, " ", "-"), html.EscapeString(st),
			html.EscapeString(p.Note), covers, html.EscapeString(p.Description), html.EscapeString(p.validateText()))

		if p.Demo != nil {
			b.WriteString(`<div class="demo" id="demo-` + html.EscapeString(p.Name) + `">` + p.Demo() + `</div>`)
		}

		b.WriteString(`</div>`)
	}
	b.WriteString(`</div>`)

	return b.String()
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

	return `<!DOCTYPE html><html><head><style>` + pageStyle + `</style></head><body id="page-body">` +
		a.pinned(open) + a.section(open) + `</body></html>`
}
