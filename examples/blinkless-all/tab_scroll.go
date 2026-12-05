package main

import (
	"context"
	"fmt"
	"html"
	"strconv"
	"strings"

	"github.com/chinmay-sawant/ownframe"
)

// scrollDemoState holds the live viewport settings controlled by the buttons
// on the Scroll and scrollbars tab. Changing a setting reloads the tab in
// place so the real window scrollbar, smooth scroll, and snap physics update
// immediately.
type scrollDemoState struct {
	scrollbarColor  string
	scrollbarWidth  string
	scrollbarGutter string
	scrollBehavior  string
	snapType        string
	paddingTop      int
	overflowAnchor  string
	anchorBanner    bool
	activeMarker    int
}

func defaultScrollDemoState() *scrollDemoState {
	return &scrollDemoState{
		scrollbarColor:  "#1e40af #dbeafe",
		scrollbarWidth:  "auto",
		scrollbarGutter: "stable",
		scrollBehavior:  "smooth",
		snapType:        "none",
		paddingTop:      scrollPaddingDefault,
		overflowAnchor:  "auto",
		activeMarker:    1,
	}
}

const scrollTabExtraCSS = `
.sc-bar{display:flex;flex-wrap:wrap;gap:6px;margin:0 0 8px 0;align-items:center}
.sc-btn{flex:0 0 auto;white-space:nowrap;padding:4px 9px;border:1px solid #94a3b8;border-radius:5px;background:#f8fafc;color:#1e293b;font-size:12px;cursor:pointer}
.sc-btn.on{background:#1e40af;color:#fff;border-color:#1e40af}
.sc-lbl{flex:0 0 auto;white-space:nowrap;font-size:12px;font-weight:bold;color:#334155;margin-right:2px}
.sc-grid{display:flex;flex-wrap:wrap;gap:10px;margin:0 0 6px 0}
.sc-box{flex:1 1 260px;padding:10px 12px;border-radius:6px;font-size:12px;line-height:1.4;box-sizing:border-box}
.sc-snap-wrap{display:flex;flex-direction:column;gap:12px;margin:6px 0}
.sc-card{padding:14px 16px;border-radius:8px;font-size:13px;line-height:1.4}
.sc-swatch{display:inline-block;width:14px;height:14px;border-radius:3px;border:1px solid #94a3b8;margin-right:4px}
`

func (st *scrollDemoState) bodyStyle() string {
	return fmt.Sprintf("scrollbar-color:%s;scrollbar-width:%s;scrollbar-gutter:%s;scroll-behavior:%s;scroll-snap-type:%s;scroll-padding-top:%dpx",
		st.scrollbarColor, st.scrollbarWidth, st.scrollbarGutter, st.scrollBehavior, st.snapType, st.paddingTop)
}

func (st *scrollDemoState) headCSS() string {
	var b strings.Builder
	b.WriteString(navHeadCSS)
	b.WriteString(`<style>`)
	b.WriteString(scrollTabExtraCSS)
	fmt.Fprintf(&b, `body{%s}`, st.bodyStyle())
	b.WriteString(`</style>`)

	return b.String()
}

// scrollTab is the "Scroll and scrollbars" tab: 34 properties across 8 live
// and readout demos.
func scrollTab(st *scrollDemoState) Tab {
	if st == nil {
		st = defaultScrollDemoState()
	}

	return Tab{ID: "scroll", Title: "Scroll and scrollbars", Props: []Prop{
		{Name: "scrollbar-color",
			Covers:   []string{"scrollbar-gutter", "scrollbar-width"},
			Note:     "Styles the live window scrollbar thumb/track colors (inherited), reserved gutter, and bar width.",
			Validate: "Click the presets below and watch the real window scrollbar on the right edge change color, width (auto/thin/none), and reserved gutter (stable / both-edges). Confirm scrollbar-color inherits to the nested child while width and gutter do not.",
			Demo:     demoScrollbarsLive(st)},
		{Name: "overscroll-behavior",
			Covers: []string{
				"overscroll-behavior-block", "overscroll-behavior-inline",
				"overscroll-behavior-x", "overscroll-behavior-y",
			},
			Note:     "Controls wheel-scroll chaining at boundaries; shorthand expands to x and y.",
			Validate: "Hover over the left green box and wheel — the page scrolls normally. Hover over the right amber box (overscroll-behavior: contain none) and wheel — the window blocks wheel chaining so the page stays still.",
			Demo:     demoOverscrollLive()},
		{Name: "scroll-behavior",
			Covers:   []string{"scroll-axis-lock", "scroll-initial-target"},
			Note:     "Controls smooth programmatic scrolling on the window, plus exported axis-lock and initial-target declarations.",
			Validate: "Toggle smooth vs auto and click 'Jump to Snap Cards'. With smooth active, the window glides over 220ms; with auto, it jumps immediately.",
			Demo:     demoScrollBehaviorLive(st)},
		{Name: "scroll-snap-type",
			Covers:   []string{"scroll-snap-align", "scroll-snap-stop"},
			Note:     "Snaps wheel and programmatic scrolling to target cards below; scroll-snap-stop: always prevents skipping past Card 2.",
			Validate: "Set snap mode to proximity or mandatory, then wheel near the cards or click 'Jump to Card 3'. Card 2 (scroll-snap-stop: always) catches a jump from above so you cannot skip past it.",
			Demo:     demoScrollSnapLive(st)},
		{Name: "scroll-margin-block",
			Covers: []string{
				"scroll-margin-block-start", "scroll-margin-block-end",
				"scroll-margin-inline", "scroll-margin-inline-start", "scroll-margin-inline-end",
			},
			Note:     "Sets logical scroll-snap outset margins around a snap target; shorthands expand to start and end.",
			Validate: "Click 'Snap to Margin Target' and check that the target stops 12px below the scrollport top (matching scroll-margin-block-start: 12px) and that all six logical longhands appear in the readout.",
			Demo:     demoScrollMarginLive()},
		{Name: "scroll-padding",
			Covers: []string{
				"scroll-padding-top", "scroll-padding-right", "scroll-padding-bottom", "scroll-padding-left",
				"scroll-padding-block", "scroll-padding-block-start", "scroll-padding-block-end",
				"scroll-padding-inline", "scroll-padding-inline-start", "scroll-padding-inline-end",
			},
			Note:     "Sets scrollport snap insets; this tab also applies scroll-padding-top: 120px on body so snapped cards clear the fixed header; presets change that value live.",
			Validate: "Turn snap on (y proximity or mandatory), pick a scroll-padding-top preset, then click Card 1/2/3. The red line marks the inset: the snapped card's top edge must stop on it. With snap none the padding has no effect. The readout still lists all 11 properties.",
			Demo:     demoScrollPaddingLive(st)},
		{Name: "overflow-anchor",
			Note:     "Controls scroll anchoring adjustment when content above the viewport changes.",
			Validate: "Toggle overflow-anchor: auto vs none and click 'Insert 80px banner above'. With auto, the page compensates scroll so the anchor card stays steady; with none, the banner pushes the card down.",
			Demo:     demoOverflowAnchorLive(st)},
		{Name: "scroll-marker-group",
			Covers:   []string{"scroll-target-group"},
			Note:     "Configures scroll marker and scroll target navigation groups for carousels and tabs.",
			Validate: "Click Marker 1, 2, or 3 in the marker strip to highlight the active marker and scroll to its target panel.",
			Demo:     demoScrollMarkerGroupLive(st)},
	}, Head: func() string { return st.headCSS() }}
}

func scJumpBtn(action, label string) string {
	return fmt.Sprintf(`<div class="sc-btn" data-action="%s">%s</div>`, action, html.EscapeString(label))
}

func scBtn(action, label string, on bool) string {
	cls := "sc-btn"
	if on {
		cls += " on"
	}

	return fmt.Sprintf(`<div id="btn-%s" class="%s" data-action="%s">%s</div>`, action, cls, action, html.EscapeString(label))
}

func demoScrollbarsLive(st *scrollDemoState) func() string {
	return func() string {
		var b strings.Builder
		b.WriteString(`<div class="sc-bar"><span class="sc-lbl">scrollbar-color:</span>`)
		b.WriteString(scBtn("scroll-sb-color-blue", "Blue (#1e40af / #dbeafe)", st.scrollbarColor == "#1e40af #dbeafe"))
		b.WriteString(scBtn("scroll-sb-color-amber", "Amber (#b45309 / #fef3c7)", st.scrollbarColor == "#b45309 #fef3c7"))
		b.WriteString(scBtn("scroll-sb-color-emerald", "Emerald (#047857 / #d1fae5)", st.scrollbarColor == "#047857 #d1fae5"))
		b.WriteString(scBtn("scroll-sb-color-auto", "auto", st.scrollbarColor == "auto"))
		b.WriteString(`</div>`)

		b.WriteString(`<div class="sc-bar"><span class="sc-lbl">scrollbar-width:</span>`)
		b.WriteString(scBtn("scroll-sb-width-auto", "auto", st.scrollbarWidth == "auto"))
		b.WriteString(scBtn("scroll-sb-width-thin", "thin (5px)", st.scrollbarWidth == "thin"))
		b.WriteString(scBtn("scroll-sb-width-none", "none (hidden)", st.scrollbarWidth == "none"))
		b.WriteString(`<span class="sc-lbl" style="margin-left:8px">scrollbar-gutter:</span>`)
		b.WriteString(scBtn("scroll-sb-gutter-auto", "auto", st.scrollbarGutter == "auto"))
		b.WriteString(scBtn("scroll-sb-gutter-stable", "stable", st.scrollbarGutter == "stable"))
		b.WriteString(scBtn("scroll-sb-gutter-both", "stable both-edges", st.scrollbarGutter == "stable both-edges"))
		b.WriteString(`</div>`)

		style := fmt.Sprintf("scrollbar-color:%s;scrollbar-gutter:%s;scrollbar-width:%s",
			st.scrollbarColor, st.scrollbarGutter, st.scrollbarWidth)
		b.WriteString(demoScrollInherit("sc-sb", style,
			[]string{"scrollbar-color", "scrollbar-gutter", "scrollbar-width"},
			[]string{"scrollbar-color", "scrollbar-gutter", "scrollbar-width"})())

		return b.String()
	}
}

func demoOverscrollLive() func() string {
	return func() string {
		snip := `<div class="sc-grid">` +
			`<div id="sc-ob-auto" class="sc-box" style="overscroll-behavior:auto;background:#ecfdf5;border:2px solid #10b981">` +
			`<b>Control: overscroll-behavior: auto</b><br>Hover here and use the mouse wheel — wheel deltas chain to the window so the page scrolls normally.</div>` +
			`<div id="sc-ob" class="sc-box" style="overscroll-behavior:contain none;overscroll-behavior-block:contain;overscroll-behavior-inline:contain;background:#fffbeb;border:2px solid #f59e0b">` +
			`<b>Live trap: overscroll-behavior: contain none</b><br>Hover here and use the mouse wheel — ownframe blocks wheel chaining so the page stays locked in place.</div>` +
			`</div>`

		return navShow(snip, func(m navModel) string {
			idx := m.ByID("sc-ob")
			if idx < 0 {
				return resLine("box sc-ob missing")
			}
			props := []string{"overscroll-behavior", "overscroll-behavior-x", "overscroll-behavior-y", "overscroll-behavior-block", "overscroll-behavior-inline"}
			parts := make([]string, 0, len(props))
			for _, p := range props {
				parts = append(parts, fmt.Sprintf("%s=%q", p, m.Items[idx].Declared[p]))
			}

			return resLine("live trap: %s", strings.Join(parts, ", "))
		})
	}
}

func demoScrollBehaviorLive(st *scrollDemoState) func() string {
	return func() string {
		var b strings.Builder
		b.WriteString(`<div class="sc-bar"><span class="sc-lbl">body scroll-behavior:</span>`)
		b.WriteString(scBtn("scroll-beh-smooth", "smooth (220ms ease-out)", st.scrollBehavior == "smooth"))
		b.WriteString(scBtn("scroll-beh-auto", "auto (instant)", st.scrollBehavior == "auto"))
		b.WriteString(`<span class="sc-lbl" style="margin-left:8px">Try it:</span>`)
		b.WriteString(scJumpBtn("scroll-jump-snap", "Jump to Snap Cards ↓"))
		b.WriteString(scJumpBtn("scroll-jump-top", "Back to Top ↑"))
		b.WriteString(`</div>`)

		style := fmt.Sprintf("scroll-behavior:%s;scroll-axis-lock:none;scroll-initial-target:nearest", st.scrollBehavior)
		b.WriteString(demoScrollMulti("sc-beh", style,
			[]string{"scroll-behavior", "scroll-axis-lock", "scroll-initial-target"})())

		return b.String()
	}
}

func demoScrollSnapLive(st *scrollDemoState) func() string {
	return func() string {
		var b strings.Builder
		b.WriteString(`<div class="sc-bar"><span class="sc-lbl">body scroll-snap-type:</span>`)
		b.WriteString(scBtn("scroll-snap-none", "none", st.snapType == "none"))
		b.WriteString(scBtn("scroll-snap-prox", "y proximity", st.snapType == "y proximity"))
		b.WriteString(scBtn("scroll-snap-mand", "y mandatory", st.snapType == "y mandatory"))
		b.WriteString(`<span class="sc-lbl" style="margin-left:8px">Jump:</span>`)
		b.WriteString(scJumpBtn("scroll-jump-card1", "Card 1"))
		b.WriteString(scJumpBtn("scroll-jump-card3", "Card 3 (caught by Card 2 always)"))
		b.WriteString(scJumpBtn("scroll-jump-top", "Top ↑"))
		b.WriteString(`</div>`)

		snip := `<div id="sc-sn" class="sc-snap-wrap" style="scroll-snap-type:` + html.EscapeString(st.snapType) + `;scroll-snap-align:start center;scroll-snap-stop:always">` +
			`<div id="sc-snap-1" class="sc-card" style="scroll-snap-align:start;background:#eff6ff;border:2px solid #3b82f6">` +
			`<b>Snap Card 1 — scroll-snap-align: start</b><br>Snaps its top edge cleanly below the fixed header (using body scroll-padding-top: 120px).</div>` +
			`<div id="sc-snap-2" class="sc-card" style="scroll-snap-align:start;scroll-snap-stop:always;background:#f5f3ff;border:2px solid #8b5cf6">` +
			`<b>Snap Card 2 — scroll-snap-align: start; scroll-snap-stop: always</b><br>Forced stop: jumping from Card 1 toward Card 3 stops here first.</div>` +
			`<div id="sc-snap-3" class="sc-card" style="scroll-snap-align:start;background:#f0fdfa;border:2px solid #14b8a6">` +
			`<b>Snap Card 3 — scroll-snap-align: start</b><br>Third snap stop in the sequence.</div>` +
			`</div>`

		b.WriteString(navShow(snip, func(m navModel) string {
			idx := m.ByID("sc-sn")
			if idx < 0 {
				return resLine("box sc-sn missing")
			}

			return resLine("snap: scroll-snap-type=%q, scroll-snap-align=%q, scroll-snap-stop=%q",
				m.Items[idx].Declared["scroll-snap-type"],
				m.Items[idx].Declared["scroll-snap-align"],
				m.Items[idx].Declared["scroll-snap-stop"])
		}))

		return b.String()
	}
}

func demoScrollMarginLive() func() string {
	return func() string {
		var b strings.Builder
		b.WriteString(`<div class="sc-bar">`)
		b.WriteString(scJumpBtn("scroll-jump-margin", "Snap to Margin Target ↓"))
		b.WriteString(scJumpBtn("scroll-jump-top", "Back to Top ↑"))
		b.WriteString(`</div>`)

		snip := `<div style="padding:12px 16px 24px 8px;background:#fefce8;border:1px dashed #eab308;border-radius:6px">` +
			`<div id="sc-mb" style="scroll-snap-align:start;scroll-margin-block:12px 24px;scroll-margin-inline:8px 16px;padding:10px 12px;background:#fff;border:2px solid #ca8a04;border-radius:6px;font-size:12px">` +
			`<b>Snap Target with scroll-margin-block: 12px 24px; scroll-margin-inline: 8px 16px</b><br>The dashed yellow band illustrates the logical outset margin applied during snap alignment.</div>` +
			`</div>`

		b.WriteString(navShow(snip, func(m navModel) string {
			idx := m.ByID("sc-mb")
			if idx < 0 {
				return resLine("box sc-mb missing")
			}
			props := []string{
				"scroll-margin-block", "scroll-margin-block-start", "scroll-margin-block-end",
				"scroll-margin-inline", "scroll-margin-inline-start", "scroll-margin-inline-end",
			}
			parts := make([]string, 0, len(props))
			for _, p := range props {
				parts = append(parts, fmt.Sprintf("%s=%q", p, m.Items[idx].Declared[p]))
			}

			return resLine("exported: %s", strings.Join(parts, ", "))
		}))

		return b.String()
	}
}

func demoScrollPaddingLive(st *scrollDemoState) func() string {
	return func() string {
		var b strings.Builder
		b.WriteString(`<div class="sc-bar"><span class="sc-lbl">body scroll-padding-top:</span>`)
		for _, px := range scrollPaddingPresets() {
			b.WriteString(scBtn(fmt.Sprintf("scroll-pad-%d", px), fmt.Sprintf("%dpx", px), st.paddingTop == px))
		}
		b.WriteString(`</div><div class="sc-bar"><span class="sc-lbl">snap:</span>`)
		b.WriteString(scBtn("scroll-padsnap-none", "none", st.snapType == "none"))
		b.WriteString(scBtn("scroll-padsnap-prox", "y proximity", st.snapType == "y proximity"))
		b.WriteString(scBtn("scroll-padsnap-mand", "y mandatory", st.snapType == "y mandatory"))
		b.WriteString(`<span class="sc-lbl" style="margin-left:8px">Jump:</span>`)
		b.WriteString(scJumpBtn("scroll-jump-card1", "Card 1"))
		b.WriteString(scJumpBtn("scroll-jump-card2", "Card 2"))
		b.WriteString(scJumpBtn("scroll-jump-card3", "Card 3"))
		b.WriteString(scJumpBtn("scroll-jump-top", "Top ↑"))
		b.WriteString(`</div>`)
		if st.snapType == "none" {
			b.WriteString(`<div class="sc-box" style="background:#fef2f2;border:1px solid #ef4444;margin:0 0 6px 0"><b>Snap is none:</b> scroll-padding only shifts snap positions, so choose y proximity or y mandatory to see it.</div>`)
		}
		// Fixed guide line at the inset: a snapped card's top edge lands here.
		fmt.Fprintf(&b, `<div id="sc-pad-guide" style="position:fixed;top:%dpx;left:16px;right:262px;height:0;border-top:2px dashed #dc2626;z-index:12"></div>`+
			`<div id="sc-pad-tag" style="position:fixed;top:%dpx;left:16px;z-index:12;padding:1px 6px;background:#dc2626;color:#fff;font-size:11px;border-radius:0 0 4px 0">scroll-padding-top: %dpx</div>`,
			st.paddingTop, st.paddingTop, st.paddingTop)

		snip := `<div id="sc-sp" style="scroll-padding:8px 12px 16px 20px;scroll-padding-block:6px 10px;scroll-padding-inline:4px 8px;padding:8px 12px 16px 20px;background:#e0f2fe;border:2px solid #0284c7;border-radius:6px;font-size:12px">` +
			`<div style="padding:8px 10px;background:#fff;border:1px dashed #0284c7;border-radius:4px">` +
			`<b>Scrollport snap inset (scroll-padding: 8px 12px 16px 20px; block: 6px 10px; inline: 4px 8px)</b><br>` +
			`Body <code>scroll-padding-top</code> is ` + fmt.Sprint(st.paddingTop) + `px. Use the Card buttons to jump to the snap cards in the scroll-snap-type demo.</div></div>`

		b.WriteString(navShow(snip, func(m navModel) string {
			idx := m.ByID("sc-sp")
			if idx < 0 {
				return resLine("box sc-sp missing")
			}
			props := []string{
				"scroll-padding", "scroll-padding-top", "scroll-padding-right", "scroll-padding-bottom", "scroll-padding-left",
				"scroll-padding-block", "scroll-padding-block-start", "scroll-padding-block-end",
				"scroll-padding-inline", "scroll-padding-inline-start", "scroll-padding-inline-end",
			}
			parts := make([]string, 0, len(props))
			for _, p := range props {
				parts = append(parts, fmt.Sprintf("%s=%q", p, m.Items[idx].Declared[p]))
			}

			return resLine("exported: %s", strings.Join(parts, ", "))
		}))

		return b.String()
	}
}

func scrollPaddingPresets() []int { return []int{0, 60, 120, 200} }

func demoOverflowAnchorLive(st *scrollDemoState) func() string {
	return func() string {
		var b strings.Builder
		b.WriteString(`<div class="sc-bar"><span class="sc-lbl">overflow-anchor:</span>`)
		b.WriteString(scBtn("scroll-oa-auto", "auto (compensate scroll)", st.overflowAnchor == "auto"))
		b.WriteString(scBtn("scroll-oa-none", "none (no anchor)", st.overflowAnchor == "none"))
		bannerLabel := "Insert 80px banner above"
		if st.anchorBanner {
			bannerLabel = "Remove 80px banner"
		}
		b.WriteString(scJumpBtn("scroll-oa-toggle-banner", bannerLabel))
		b.WriteString(`</div>`)

		banner := ""
		if st.anchorBanner {
			banner = `<div style="height:80px;margin:0 0 8px 0;padding:10px 12px;background:#fef3c7;border:1px dashed #d97706;border-radius:6px;font-size:12px;box-sizing:border-box">` +
				`<b>Inserted 80px dynamic banner</b><br>With overflow-anchor: auto, the viewport scrolled by +80px to keep the anchor card steady.</div>`
		}

		snip := banner + fmt.Sprintf(`<div id="sc-oa" style="overflow-anchor:%s;padding:10px 12px;background:#eef2f7;border:2px solid #64748b;border-radius:6px;font-size:12px">`+
			`<b>Anchor card (overflow-anchor: %s)</b><br>Watch whether this card stays steady or shifts when the banner above toggles.</div>`,
			html.EscapeString(st.overflowAnchor), html.EscapeString(st.overflowAnchor))

		b.WriteString(navShow(snip, func(m navModel) string {
			idx := m.ByID("sc-oa")
			if idx < 0 {
				return resLine("box sc-oa missing")
			}

			return resLine("exported: overflow-anchor=%q (banner=%v)", m.Items[idx].Declared["overflow-anchor"], st.anchorBanner)
		}))

		return b.String()
	}
}

func demoScrollMarkerGroupLive(st *scrollDemoState) func() string {
	return func() string {
		var b strings.Builder
		b.WriteString(`<div class="sc-bar"><span class="sc-lbl">Markers:</span>`)
		b.WriteString(scBtn("scroll-mg-1", "01 Overview", st.activeMarker == 1))
		b.WriteString(scBtn("scroll-mg-2", "02 Details", st.activeMarker == scrollMarkerDetails))
		b.WriteString(scBtn("scroll-mg-3", "03 Summary", st.activeMarker == scrollMarkerSummary))
		b.WriteString(`</div>`)

		cardStyle := func(n int) string {
			if st.activeMarker == n {
				return "background:#dbeafe;border:2px solid #2563eb"
			}
			return "background:#f8fafc;border:1px solid #cbd5e1"
		}

		snip := `<div id="sc-mg" class="sc-snap-wrap" style="scroll-marker-group:before tabs;scroll-target-group:auto">` +
			`<div id="sc-mg-1" class="sc-card" style="` + cardStyle(1) + `"><b>01 Overview</b> — First target panel linked to Marker 1.</div>` +
			`<div id="sc-mg-2" class="sc-card" style="` + cardStyle(scrollMarkerDetails) + `"><b>02 Details</b> — Second target panel linked to Marker 2.</div>` +
			`<div id="sc-mg-3" class="sc-card" style="` + cardStyle(scrollMarkerSummary) + `"><b>03 Summary</b> — Third target panel linked to Marker 3.</div>` +
			`</div>`

		b.WriteString(navShow(snip, func(m navModel) string {
			idx := m.ByID("sc-mg")
			if idx < 0 {
				return resLine("box sc-mg missing")
			}

			return resLine("exported: scroll-marker-group=%q, scroll-target-group=%q (active=%d)",
				m.Items[idx].Declared["scroll-marker-group"],
				m.Items[idx].Declared["scroll-target-group"],
				st.activeMarker)
		}))

		return b.String()
	}
}

// handleScrollAction handles interactive buttons on the Scroll and scrollbars
// tab: viewport scrollbar presets, smooth/auto toggle, snap mode toggle, and
// programmatic ScrollTo jumps. Returns handled=true if action belonged to the
// scroll tab.
func (a *App) handleScrollAction(ctx context.Context, page *ownframe.Page, action string) (bool, error) {
	if !strings.HasPrefix(action, "scroll-") || a.scrollDemo == nil {
		return false, nil
	}

	st := a.scrollDemo
	reload := false

	switch action {
	case "scroll-sb-color-blue":
		st.scrollbarColor = "#1e40af #dbeafe"
		reload = true
	case "scroll-sb-color-amber":
		st.scrollbarColor = "#b45309 #fef3c7"
		reload = true
	case "scroll-sb-color-emerald":
		st.scrollbarColor = "#047857 #d1fae5"
		reload = true
	case "scroll-sb-color-auto":
		st.scrollbarColor = "auto"
		reload = true
	case "scroll-sb-width-auto":
		st.scrollbarWidth = "auto"
		reload = true
	case "scroll-sb-width-thin":
		st.scrollbarWidth = "thin"
		reload = true
	case "scroll-sb-width-none":
		st.scrollbarWidth = "none"
		reload = true
	case "scroll-sb-gutter-auto":
		st.scrollbarGutter = "auto"
		reload = true
	case "scroll-sb-gutter-stable":
		st.scrollbarGutter = "stable"
		reload = true
	case "scroll-sb-gutter-both":
		st.scrollbarGutter = "stable both-edges"
		reload = true
	case "scroll-beh-smooth":
		st.scrollBehavior = "smooth"
		reload = true
	case "scroll-beh-auto":
		st.scrollBehavior = "auto"
		reload = true
	case "scroll-snap-none", "scroll-padsnap-none":
		st.snapType = "none"
		reload = true
	case "scroll-snap-prox", "scroll-padsnap-prox":
		st.snapType = "y proximity"
		reload = true
	case "scroll-snap-mand", "scroll-padsnap-mand":
		st.snapType = "y mandatory"
		reload = true
	case "scroll-oa-auto":
		st.overflowAnchor = "auto"
		reload = true
	case "scroll-oa-none":
		st.overflowAnchor = "none"
		reload = true
	case "scroll-oa-toggle-banner":
		st.anchorBanner = !st.anchorBanner
		if err := page.Load(ctx, preserveSideScroll(page, a.Page("scroll")), ownframe.LoadOptions{ReplaceCurrent: true}); err != nil {
			return true, err
		}
		if st.overflowAnchor == "auto" {
			const bannerDelta = 88
			if st.anchorBanner {
				page.ScrollBy(0, bannerDelta)
			} else {
				page.ScrollBy(0, -bannerDelta)
			}
		}
		return true, nil
	case "scroll-mg-1":
		st.activeMarker = 1
		if err := page.Load(ctx, preserveSideScroll(page, a.Page("scroll")), ownframe.LoadOptions{ReplaceCurrent: true}); err != nil {
			return true, err
		}
		scrollPageToBox(page, "sc-mg-1", st.paddingTop)
		return true, nil
	case "scroll-mg-2":
		st.activeMarker = 2
		if err := page.Load(ctx, preserveSideScroll(page, a.Page("scroll")), ownframe.LoadOptions{ReplaceCurrent: true}); err != nil {
			return true, err
		}
		scrollPageToBox(page, "sc-mg-2", st.paddingTop)
		return true, nil
	case "scroll-mg-3":
		st.activeMarker = 3
		if err := page.Load(ctx, preserveSideScroll(page, a.Page("scroll")), ownframe.LoadOptions{ReplaceCurrent: true}); err != nil {
			return true, err
		}
		scrollPageToBox(page, "sc-mg-3", st.paddingTop)
		return true, nil
	case "scroll-pad-0", "scroll-pad-60", "scroll-pad-120", "scroll-pad-200":
		px, _ := strconv.Atoi(strings.TrimPrefix(action, "scroll-pad-"))
		st.paddingTop = px
		reload = true
	case "scroll-jump-top":
		page.ScrollTo(0, 0)
		return true, nil
	case "scroll-jump-snap", "scroll-jump-card1":
		scrollPageToBox(page, "sc-snap-1", st.paddingTop)
		return true, nil
	case "scroll-jump-card2":
		scrollPageToBox(page, "sc-snap-2", st.paddingTop)
		return true, nil
	case "scroll-jump-card3":
		scrollPageToBox(page, "sc-snap-3", st.paddingTop)
		return true, nil
	case "scroll-jump-margin":
		scrollPageToBox(page, "sc-mb", st.paddingTop)
		return true, nil
	default:
		return false, nil
	}

	if reload {
		// ReplaceCurrent reloads body{...} so viewport-propagating properties
		// (scrollbar-color, scrollbar-width, scrollbar-gutter, scroll-behavior,
		// scroll-snap-type) update immediately in Display.Boxes while the
		// window's pullScroll keeps the current scroll position intact.
		if err := page.Load(ctx, preserveSideScroll(page, a.Page("scroll")), ownframe.LoadOptions{ReplaceCurrent: true}); err != nil {
			return true, err
		}
	}

	return true, nil
}

// scrollPageToBox scrolls so the box's top edge sits clearance px below the
// viewport top, matching body scroll-padding-top so snap agrees with the jump.
func scrollPageToBox(page *ownframe.Page, id string, clearance int) {
	for _, b := range page.Boxes() {
		if b.ID == id {
			target := max(0, int(b.Y)-clearance)
			page.ScrollTo(0, target)
			return
		}
	}
}

func demoScrollMulti(id, style string, props []string) func() string {
	return demoScrollInherit(id, style, props, nil)
}

func demoScrollInherit(id, style string, props, childProps []string) func() string {
	return func() string {
		child := ""
		if len(childProps) > 0 {
			child = fmt.Sprintf(`<div id="%s-child" style="margin-top:4px;padding:2px 6px;background:#dbeafe;font-size:11px">nested child</div>`, id)
		}

		snip := fmt.Sprintf(`<div id="%s" style="%s;padding:6px 10px;background:#eef2f7;border:1px solid #cbd5e1;font-size:12px">%s%s</div>`,
			id, style, style, child)

		return navShow(snip, func(m navModel) string {
			idx := m.ByID(id)
			if idx < 0 {
				return resLine("box %q missing", id)
			}

			parts := make([]string, 0, len(props))
			for _, p := range props {
				parts = append(parts, fmt.Sprintf("%s=%q", p, m.Items[idx].Declared[p]))
			}

			out := resLine("exported: %s", strings.Join(parts, ", "))
			if len(childProps) > 0 {
				if cidx := m.ByID(id + "-child"); cidx >= 0 {
					cparts := make([]string, 0, len(childProps))
					for _, p := range childProps {
						cparts = append(cparts, fmt.Sprintf("%s=%q", p, m.Items[cidx].Declared[p]))
					}

					out += resLine("child: %s", strings.Join(cparts, ", "))
				}
			}

			return out
		})
	}
}

const (
	scrollPaddingDefault = 120 // px of scroll-padding-top the live demo starts with
	scrollMarkerDetails  = 2   // the second scroll marker, "02 Details"
	scrollMarkerSummary  = 3   // the third scroll marker, "03 Summary"
)
