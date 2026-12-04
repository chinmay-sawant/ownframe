package main

// mathmlTab is the "MathML layout" tab: 3 properties.
func mathmlTab() Tab {
	return Tab{ID: "mathml", Title: "MathML layout", Props: []Prop{
		{Name: "math-depth",
			Note: "Computes nested script depth from parent (integer, add(N), or auto-add when parent math-style is compact).",
			Demo: demoMathMLDepth},
		{Name: "math-shift",
			Note: "Switches superscript shift between normal and compact; inherits and exports.",
			Demo: demoMathMLSimple("mm-sh", "math-shift:compact", "math-shift")},
		{Name: "math-style",
			Note: "Switches display (normal) vs inline cramped (compact) math layout and drives math-depth: auto-add.",
			Demo: demoMathMLSimple("mm-st", "math-style:compact", "math-style")},
	}, Head: func() string { return navHeadCSS }}
}

func demoMathMLDepth() string {
	snip := `<div id="mm-p" style="math-style:compact;padding:6px 10px;background:#faf5ff;border:1px solid #d8b4fe;font-size:13px">` +
		`parent (math-style:compact)` +
		`<div id="mm-a" style="math-depth:auto-add">auto-add child` +
		`<div id="mm-b" style="math-depth:add(2)">add(2) grandchild</div></div></div>`

	return navShow(snip, func(m navModel) string {
		a := m.Items[m.ByID("mm-a")].Declared["math-depth"]
		b := m.Items[m.ByID("mm-b")].Declared["math-depth"]

		return resLine("computed math-depth: auto-add=%q (expected 1), add(2)=%q (expected 3)", a, b)
	})
}

func demoMathMLSimple(id, style, prop string) func() string {
	return func() string {
		snip := `<div id="` + id + `" style="` + style + `;padding:6px 10px;background:#faf5ff;border:1px solid #d8b4fe;font-size:12px">` +
			style + `<div id="` + id + `-child" style="margin-top:4px;padding:2px 6px;background:#f3e8ff;font-size:11px">nested child</div></div>`

		return navShow(snip, func(m navModel) string {
			p := m.Items[m.ByID(id)].Declared[prop]
			c := m.Items[m.ByID(id+"-child")].Declared[prop]

			return resLine("%s=%q, child=%q (inherited and exported)", prop, p, c)
		})
	}
}
