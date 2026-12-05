package main

// mathmlTab is the "MathML layout" tab: 3 properties. The engine exports the
// computed value of each and passes it down the way the spec says, but has no
// math layout, so the pictures are host-drawn from the exported value of every
// level of a chain of nested boxes (ex_view.go, mathml_view.go).
func mathmlTab() Tab {
	return Tab{ID: "mathml", Title: "MathML layout", Props: []Prop{
		{Name: "math-depth",
			Note:        "Computes nested script depth from the parent (an integer, add(N), or auto-add when the parent math-style is compact); with font-size math each step scales the text by 0.71.",
			Description: "math-depth: auto-add | add(<integer>) | <integer>. An integer sets the depth, add(N) adds N to the inherited depth, and auto-add adds one when the inherited math-style is compact and nothing when it is normal. Inherited. Where the font size is math (the user-agent sheet gives MathML elements that) a change of depth rescales the text by 0.71 for every step, down or up. Host-drawn: the engine exports the computed depth of every level and does not resize anything.",
			Validate:    "Each card is a chain of four boxes; the glyph under each is x at the size its depth gives: 26px at depth 0, 18.5px at 1, 13.1px at 2, 9.3px at 3, and larger for a negative depth. The depths in the line under the card are the engine's, so the arithmetic of integer, add and auto-add is the engine's. auto-add shrinks the text only under math-style:compact. add(1.5) is not an integer and is dropped, so the box keeps its inherited depth.",
			Demo: func() string {
				return exRowHTML(mmDepthCases(), mmSample, mmDepthCard, []string{"math-depth", "math-style"})
			}},
		{Name: "math-shift",
			Note:        "Switches the superscript shift between normal and compact (cramped); inherited and exported.",
			Description: "math-shift: normal | compact. compact places a superscript at the cramped height (the font's superscriptShiftUpCramped), normal at the usual one. Inherited. Host-drawn from the exported value of each level; the two shifts here, 36% and 27% of the font size, are the demo's own, because the real ones come from the font's MATH table.",
			Validate:    "Each card is a chain of three boxes; at each level x squared is drawn with the 2 raised to the height the exported value gives. A pink line marks the raised height and the label says how many pixels. normal sits higher than compact; a level that writes nothing keeps its parent's value. math-shift:cramped is not a value and is dropped.",
			Demo: func() string {
				return exRowHTML(mmShiftCases(), mmSample, mmShiftCard, []string{"math-shift", "math-style"})
			}},
		{Name: "math-style",
			Note:        "Switches display (normal) and inline cramped (compact) math layout, and drives math-depth: auto-add.",
			Description: "math-style: normal | compact. normal is display math; compact is inline math, laid out to use less height: the font shrinks when math-depth is auto-add, a large operator is not enlarged, the limits of a sum sit beside it and fractions use smaller gaps. Inherited. Host-drawn from the exported value and depth of each level; the sizes and gaps are the demo's own.",
			Validate:    "Each level of a card shows a sum and a fraction. In normal the sum is large with its limits above and below and the fraction has a wide gap; in compact the sum is plain with its limits beside it and the gap is narrow. Under compact with auto-add the text of each level gets smaller. math-style:inline and math-style:display are not values and are dropped.",
			Demo: func() string {
				return exRowHTML(mmStyleCases(), mmSample, mmStyleCard, []string{"math-style", "math-depth"})
			}},
	}, Head: func() string { return navHeadCSS + exCardCSS }}
}
