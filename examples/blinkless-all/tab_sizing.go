package main

import (
	"fmt"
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
			Demo: demoSizingDeclared("sz-is", "interpolate-size:allow-keywords", "interpolate-size")},
	}, Head: func() string { return navHeadCSS }}
}

func demoSizingFlexLineCount() string {
	const items = `<div style="width:80px;height:20px;background:#93c5fd;margin:2px">1</div>` +
		`<div style="width:80px;height:20px;background:#93c5fd;margin:2px">2</div>` +
		`<div style="width:80px;height:20px;background:#93c5fd;margin:2px">3</div>` +
		`<div style="width:80px;height:20px;background:#93c5fd;margin:2px">4</div>` +
		`<div style="width:80px;height:20px;background:#93c5fd;margin:2px">5</div>`

	snip := `<div style="display:flex;gap:16px">` +
		`<div id="flc-ctrl" style="display:flex;flex-wrap:wrap;width:180px;border:1px solid #94a3b8;padding:4px">` + items + `</div>` +
		`<div id="flc-cap" style="display:flex;flex-wrap:wrap;flex-line-count:2;width:180px;border:1px solid #2563eb;padding:4px">` + items + `</div>` +
		`</div>`

	return navShow(snip, func(m navModel) string {
		ctrl := m.Items[m.ByID("flc-ctrl")]
		capped := m.Items[m.ByID("flc-cap")]

		return resLine("control height=%.0fpx (3 lines) vs flex-line-count:2 height=%.0fpx (2 lines), declared=%q",
			ctrl.H, capped.H, capped.Declared["flex-line-count"])
	})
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
