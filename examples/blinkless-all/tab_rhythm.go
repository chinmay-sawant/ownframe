package main

import (
	"fmt"
	"strings"
)

// rhythmTab is the "Rhythmic sizing and line grid" tab: 9 properties.
func rhythmTab() Tab {
	return Tab{ID: "rhythm", Title: "Rhythm and line grid", Props: []Prop{
		{Name: "block-step",
			Covers: []string{"block-step-size", "block-step-insert", "block-step-align", "block-step-round"},
			Note:   "Rhythmic block-size rounding shorthand and longhands; validated, normalized, and exported.",
			Demo: demoRhythmMulti("rh-bs",
				"block-step:24px margin-box center nearest;block-step-size:24px;block-step-insert:padding-box;block-step-align:center;block-step-round:down",
				[]string{"block-step", "block-step-size", "block-step-insert", "block-step-align", "block-step-round"})},
		{Name: "line-height-step",
			Note: "Minimum step unit for line box heights; inherited and exported.",
			Demo: demoRhythmMulti("rh-lhs", "line-height-step:20px", []string{"line-height-step"})},
		{Name: "line-grid",
			Covers: []string{"line-snap", "box-snap"},
			Note:   "Line grid creation and line/box baseline snapping; line-grid and line-snap inherit.",
			Demo: demoRhythmMulti("rh-lg", "line-grid:create;line-snap:baseline;box-snap:last-baseline",
				[]string{"line-grid", "line-snap", "box-snap"})},
	}, Head: func() string { return navHeadCSS }}
}

func demoRhythmMulti(id, style string, props []string) func() string {
	return func() string {
		snip := fmt.Sprintf(`<div id="%s" style="%s;padding:6px 10px;background:#f0fdf4;border:1px solid #86efac;font-size:12px">Rhythm sample (%s)</div>`,
			id, style, id)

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
