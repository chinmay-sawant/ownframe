package main

import (
	"fmt"
	"math"
	"strings"
)

// sizingTab is the "Draft layout, sizing, and values" tab: 4 properties.
func sizingTab() Tab {
	return Tab{ID: "sizing", Title: "Draft sizing and values", Props: []Prop{
		{Name: "flex-line-count",
			Note: "Caps the number of wrapped flex lines; remaining items stay on the last allowed line.",
			Demo: demoSizingFlexLineCount},
		{Name: "frame-sizing",
			Note: "Controls whether a replaced frame sizes from its content axis; exported for hosts.",
			Demo: demoSizingDeclared("sz-fs", "frame-sizing:content-height", "frame-sizing")},
		{Name: "min-intrinsic-sizing",
			Note: "Compresses automatic minimum intrinsic size for scroll or extrinsic boxes; canonicalized and exported.",
			Demo: demoSizingDeclared("sz-mis", "min-intrinsic-sizing:zero-if-extrinsic zero-if-scroll", "min-intrinsic-sizing")},
		{Name: "interpolate-size",
			Note: "Allows host transitions to interpolate intrinsic size keywords like auto; inherits and exports.",
			Demo: demoSizingInherit("sz-is", "interpolate-size:allow-keywords", "interpolate-size")},
	}, Head: func() string { return navHeadCSS }}
}

func demoSizingFlexLineCount() string {
	makeItems := func(prefix string) string {
		var b strings.Builder
		for i := 1; i <= 5; i++ {
			fmt.Fprintf(&b, `<div id="%s-%d" style="width:80px;height:20px;background:#93c5fd;margin:2px">%d</div>`, prefix, i, i)
		}

		return b.String()
	}

	snip := `<div style="display:flex;align-items:flex-start;gap:16px">` +
		`<div id="flc-ctrl" style="display:flex;flex-wrap:wrap;width:180px;border:1px solid #94a3b8;padding:4px">` + makeItems("flc-c") + `</div>` +
		`<div id="flc-cap" style="display:flex;flex-wrap:wrap;flex-line-count:2;width:180px;border:1px solid #2563eb;padding:4px">` + makeItems("flc-k") + `</div>` +
		`</div>`

	return navShow(snip, func(m navModel) string {
		countLines := func(prefix string) int {
			ys := map[int]bool{}
			for i := 1; i <= 5; i++ {
				if idx := m.ByID(fmt.Sprintf("%s-%d", prefix, i)); idx >= 0 {
					ys[int(math.Round(m.Items[idx].Y))] = true
				}
			}

			return len(ys)
		}

		ctrl := m.Items[m.ByID("flc-ctrl")]
		capped := m.Items[m.ByID("flc-cap")]

		return resLine("control height=%.0fpx (%d lines) vs flex-line-count:2 height=%.0fpx (%d lines), declared=%q",
			ctrl.H, countLines("flc-c"), capped.H, countLines("flc-k"), capped.Declared["flex-line-count"])
	})
}

func demoSizingInherit(id, style, prop string) func() string {
	return func() string {
		snip := fmt.Sprintf(`<div id="%s" style="%s;padding:6px 10px;background:#eff6ff;border:1px solid #93c5fd;font-size:12px">%s`+
			`<div id="%s-child" style="margin-top:4px;padding:2px 6px;background:#dbeafe;font-size:11px">nested child</div></div>`,
			id, style, style, id)

		return navShow(snip, func(m navModel) string {
			parentVal := strings.TrimSpace(m.Items[m.ByID(id)].Declared[prop])
			childVal := strings.TrimSpace(m.Items[m.ByID(id+"-child")].Declared[prop])

			return resLine("%s=%q, child=%q (inherited and exported)", prop, parentVal, childVal)
		})
	}
}

func demoSizingDeclared(id, style, prop string) func() string {
	return func() string {
		snip := fmt.Sprintf(`<div id="%s" style="%s;padding:6px 10px;background:#eff6ff;border:1px solid #93c5fd;font-size:12px">%s</div>`,
			id, style, style)

		return navShow(snip, func(m navModel) string {
			idx := m.ByID(id)
			if idx < 0 {
				return resLine("box %q missing", id)
			}

			return resLine("%s=%q (exported to host)", prop, strings.TrimSpace(m.Items[idx].Declared[prop]))
		})
	}
}
