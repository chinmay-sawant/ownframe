package main

// The fill-break and stroke-break row. A break says how a gradient paint
// spreads over the fragments of one broken element. An SVG shape is one
// fragment; the one SVG element with several is a <text> whose content holds
// several lines (a tspan with its own x or y starts a new text chunk). Each
// text picture below has a wide first line and a short second line that start
// at the same x, so the three modes give three different pictures.

const (
	svgBreakW = 200
	svgBreakH = 92
)

// svgBreakGradient runs red to blue, left to right. The colors are far apart
// so the position along the gradient reads off a pixel.
const svgBreakGradient = `<defs><linearGradient id="spb" x1="0%" y1="0%" x2="100%" y2="0%">` +
	`<stop offset="0" stop-color="#ef4444"/><stop offset="1" stop-color="#2563eb"/></linearGradient></defs>`

// svgBreakText is the two line text. Line 1 sits on y=34, line 2 on y=72.
func svgBreakText(style string) string {
	return `<text x="12" y="34" font-size="22" font-weight="700" style="` + style + `">A long first line` +
		`<tspan x="12" y="72">short</tspan></text>`
}

func demoSvgPaintBreakText() string {
	fill := func(style, caption string) svgPaintPanel {
		return svgPaintPanel{svgBreakW, svgBreakH, svgBreakGradient + svgBreakText(style), caption}
	}
	stroke := func(style, caption string) svgPaintPanel {
		return svgPaintPanel{svgBreakW, svgBreakH,
			svgBreakGradient + svgBreakText("fill:#f1f5f9;stroke-width:2.5;"+style), caption}
	}
	shape := func(style, caption string) svgPaintPanel {
		inner := svgBreakGradient + `<rect x="12" y="14" width="176" height="64" stroke-width="8" ` +
			`style="fill-image:url(#spb);stroke-image:url(#spb);` + style + `"/>`

		return svgPaintPanel{svgBreakW, svgBreakH, inner, caption}
	}

	return svgPaintRow(
		fill("fill:#334155", "control: flat fill, no gradient"),
		fill("fill-image:url(#spb);fill-break:bounding-box", "fill-break:bounding-box: one gradient over both lines, so the short line stays in the red end"),
		fill("fill-image:url(#spb);fill-break:slice", "fill-break:slice: the lines laid end to end, the short line takes the blue tail"),
		fill("fill-image:url(#spb);fill-break:clone", "fill-break:clone: each line has its own whole gradient"),
		stroke("stroke:#334155", "control: flat stroke on a pale fill"),
		stroke("stroke-image:url(#spb);stroke-break:bounding-box", "stroke-break:bounding-box: one gradient over both lines"),
		stroke("stroke-image:url(#spb);stroke-break:slice", "stroke-break:slice: the second line takes the blue tail"),
		stroke("stroke-image:url(#spb);stroke-break:clone", "stroke-break:clone: each line has its own whole gradient"),
		shape("", "control: a rect with a gradient fill and stroke"),
		shape("fill-break:slice;stroke-break:clone", "a rect is one fragment: slice and clone change nothing"),
	) + shapesRes("%s", "painted for SVG text with several lines; a shape or a one-line text has one fragment and looks the same; "+
		"wrapped HTML text does not paint fill-image or stroke-image, so there is no picture for it")
}
