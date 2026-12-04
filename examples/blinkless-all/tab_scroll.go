package main

import (
	"fmt"
	"strings"
)

// scrollTab is the "Scroll, snap, overscroll, and scrollbars" tab: 34 properties.
func scrollTab() Tab {
	return Tab{ID: "scroll", Title: "Scroll and scrollbars", Props: []Prop{
		{Name: "overflow-anchor",
			Note: "Controls scroll anchoring adjustment when content above the viewport changes.",
			Demo: demoScrollSimple("sc-oa", "overflow-anchor", "overflow-anchor:none")},
		{Name: "overscroll-behavior",
			Covers: []string{
				"overscroll-behavior-block", "overscroll-behavior-inline",
				"overscroll-behavior-x", "overscroll-behavior-y",
			},
			Note: "Controls scroll chaining and bounce at scroll boundaries; shorthand expands to x and y.",
			Demo: demoScrollMulti("sc-ob", "overscroll-behavior:contain none;overscroll-behavior-block:chain;overscroll-behavior-inline:contain",
				[]string{"overscroll-behavior", "overscroll-behavior-x", "overscroll-behavior-y", "overscroll-behavior-block", "overscroll-behavior-inline"})},
		{Name: "scroll-behavior",
			Covers: []string{"scroll-axis-lock", "scroll-initial-target"},
			Note:   "Controls smooth scrolling, axis locking, and initial scroll target selection.",
			Demo: demoScrollMulti("sc-beh", "scroll-behavior:smooth;scroll-axis-lock:none;scroll-initial-target:nearest",
				[]string{"scroll-behavior", "scroll-axis-lock", "scroll-initial-target"})},
		{Name: "scroll-marker-group",
			Covers: []string{"scroll-target-group"},
			Note:   "Configures scroll marker and scroll target navigation groups for carousels and tabs.",
			Demo: demoScrollMulti("sc-mg", "scroll-marker-group:before tabs;scroll-target-group:auto",
				[]string{"scroll-marker-group", "scroll-target-group"})},
		{Name: "scroll-margin-block",
			Covers: []string{
				"scroll-margin-block-start", "scroll-margin-block-end",
				"scroll-margin-inline", "scroll-margin-inline-start", "scroll-margin-inline-end",
			},
			Note: "Sets logical scroll-snap outset margins; shorthands expand to start and end.",
			Demo: demoScrollMulti("sc-mb", "scroll-margin-block:12px 24px;scroll-margin-inline:8px 16px",
				[]string{"scroll-margin-block", "scroll-margin-block-start", "scroll-margin-block-end", "scroll-margin-inline", "scroll-margin-inline-start", "scroll-margin-inline-end"})},
		{Name: "scroll-padding",
			Covers: []string{
				"scroll-padding-top", "scroll-padding-right", "scroll-padding-bottom", "scroll-padding-left",
				"scroll-padding-block", "scroll-padding-block-start", "scroll-padding-block-end",
				"scroll-padding-inline", "scroll-padding-inline-start", "scroll-padding-inline-end",
			},
			Note: "Sets scrollport snapport insets; physical and logical shorthands expand to longhands.",
			Demo: demoScrollMulti("sc-sp", "scroll-padding:8px 12px 16px 20px;scroll-padding-block:6px 10px;scroll-padding-inline:4px 8px",
				[]string{
					"scroll-padding", "scroll-padding-top", "scroll-padding-right", "scroll-padding-bottom", "scroll-padding-left",
					"scroll-padding-block", "scroll-padding-block-start", "scroll-padding-block-end",
					"scroll-padding-inline", "scroll-padding-inline-start", "scroll-padding-inline-end",
				})},
		{Name: "scroll-snap-type",
			Covers: []string{"scroll-snap-align", "scroll-snap-stop"},
			Note:   "Configures snap axis, strictness, child alignment, and forced snap stops.",
			Demo: demoScrollMulti("sc-sn", "scroll-snap-type:y mandatory;scroll-snap-align:start center;scroll-snap-stop:always",
				[]string{"scroll-snap-type", "scroll-snap-align", "scroll-snap-stop"})},
		{Name: "scrollbar-color",
			Covers: []string{"scrollbar-gutter", "scrollbar-width"},
			Note:   "Styles scrollbar thumb/track colors (inherited), reserved gutter, and bar width.",
			Demo: demoScrollMulti("sc-sb", "scrollbar-color:#1e40af #e2e8f0;scrollbar-gutter:stable both-edges;scrollbar-width:thin",
				[]string{"scrollbar-color", "scrollbar-gutter", "scrollbar-width"})},
	}, Head: func() string { return navHeadCSS }}
}

func demoScrollSimple(id, prop, style string) func() string {
	return demoScrollMulti(id, style, []string{prop})
}

func demoScrollMulti(id, style string, props []string) func() string {
	return func() string {
		snip := fmt.Sprintf(`<div id="%s" style="%s;padding:6px 10px;background:#eef2f7;border:1px solid #cbd5e1;font-size:12px">%s</div>`,
			id, style, style)

		return navShow(snip, func(m navModel) string {
			idx := m.ByID(id)
			if idx < 0 {
				return resLine("box %q missing", id)
			}

			parts := make([]string, 0, len(props))
			for _, p := range props {
				parts = append(parts, fmt.Sprintf("%s=%q", p, m.Items[idx].Declared[p]))
			}

			return resLine("exported: %s", strings.Join(parts, ", "))
		})
	}
}
