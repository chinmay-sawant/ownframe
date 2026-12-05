package main

import (
	"fmt"
	"html"
	"strings"
)

// rhythmTab is the "Rhythmic sizing and line grid" tab: 9 properties.
func rhythmTab() Tab {
	return Tab{ID: "rhythm", Title: "Rhythm and line grid", Props: []Prop{
		{Name: "block-step",
			Covers: []string{"block-step-size", "block-step-insert", "block-step-align", "block-step-round"},
			Note:   "Rhythmic block-size rounding shorthand expands to block-step-size, insert, align, and round.",
			Demo: demoRhythmMulti("rh-bs", "block-step:24px margin-box center nearest",
				[]string{"block-step", "block-step-size", "block-step-insert", "block-step-align", "block-step-round"}, nil)},
		{Name: "line-height-step",
			Note: "Minimum step unit for line box heights; inherited to descendants and exported.",
			Demo: demoRhythmMulti("rh-lhs", "line-height-step:20px",
				[]string{"line-height-step"}, []string{"line-height-step"})},
		{Name: "line-grid",
			Covers: []string{"line-snap", "box-snap"},
			Note:   "Line grid creation and line/box baseline snapping; line-grid and line-snap inherit, box-snap does not.",
			Demo: demoRhythmMulti("rh-lg", "line-grid:create;line-snap:baseline;box-snap:last-baseline",
				[]string{"line-grid", "line-snap", "box-snap"}, []string{"line-grid", "line-snap", "box-snap"})},
	}, Head: func() string { return navHeadCSS }}
}

func demoRhythmMulti(id, style string, props, childProps []string) func() string {
	return func() string {
		child := ""
		if len(childProps) > 0 {
			child = fmt.Sprintf(`<div id="%s-child" style="margin-top:4px;padding:2px 6px;background:#dcfce7;font-size:11px">nested child</div>`, id)
		}

		snip := fmt.Sprintf(`<div id="%s" style="%s;padding:6px 10px;background:#f0fdf4;border:1px solid #86efac;font-size:12px">Rhythm sample (%s)%s</div>`,
			id, html.EscapeString(style), id, child)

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
