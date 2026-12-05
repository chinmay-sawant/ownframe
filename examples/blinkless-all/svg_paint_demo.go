package main

import (
	"fmt"
	"html"
	"strings"
)

// The SVG fill and stroke tab draws each property as a row of small pictures:
// the first picture is the control (the same shape without the property), the
// others set it. A thin black hairline marks the true edge of the shape so a
// stroke that moves across the edge, or a dash that lands on a corner, can be
// seen without a readout.

// svgPaintPanel is one picture: inline svg markup in a w x h box, and its caption.
type svgPaintPanel struct {
	w, h    int
	inner   string
	caption string
}

// svgPaintRow draws the panels side by side, wrapping when the page is narrow.
func svgPaintRow(panels ...svgPaintPanel) string {
	var b strings.Builder

	for _, p := range panels {
		fmt.Fprintf(&b, `<div class="cell"><svg width="%d" height="%d" viewBox="0 0 %d %d" xmlns="http://www.w3.org/2000/svg">%s</svg>`+
			`<div class="cap" style="width:%dpx">%s</div></div>`,
			p.w, p.h, p.w, p.h, p.inner, p.w, html.EscapeString(p.caption))
	}

	return b.String()
}

// svgPaintGradient is the two gradients the rows paint with: a horizontal one and a
// vertical one, each from a strong color to another.
const svgPaintGradient = `<defs><linearGradient id="spg" x1="0%" y1="0%" x2="100%" y2="0%">` +
	`<stop offset="0" stop-color="#2563eb"/><stop offset="1" stop-color="#10b981"/></linearGradient>` +
	`<linearGradient id="spv" x1="0%" y1="0%" x2="0%" y2="100%">` +
	`<stop offset="0" stop-color="#f59e0b"/><stop offset="1" stop-color="#7c3aed"/></linearGradient></defs>`

// svgPaintEdge is the hairline that marks where a shape's edge really is.
func svgPaintEdge(shape string) string {
	return strings.Replace(shape, "/>", ` fill="none" stroke="#000000" stroke-width="1"/>`, 1)
}

const (
	svgPaintW = 168
	svgPaintH = 104
)

// svgPaintBox is the rect every picture of the paint rows uses.
const svgPaintBox = `<rect x="22" y="22" width="124" height="60"`

func demoSvgPaintFill() string {
	panel := func(style, caption string) svgPaintPanel {
		return svgPaintPanel{svgPaintW, svgPaintH, svgPaintGradient + svgPaintBox + ` style="` + style + `"/>`, caption}
	}

	return svgPaintRow(
		panel("fill-color:#dc2626", "fill-color:#dc2626 paints the fill red"),
		panel("fill-color:#dc2626;fill-image:url(#spg)", "fill-image:url(#spg) wins over fill-color: blue to green"),
		panel("fill:#16a34a;fill-color:#dc2626", "an ordinary fill:#16a34a wins over both"),
	)
}

func demoSvgPaintStroke() string {
	panel := func(style, caption string) svgPaintPanel {
		return svgPaintPanel{svgPaintW, svgPaintH, svgPaintGradient + svgPaintBox + ` fill="none" stroke-width="8" style="` + style + `"/>`, caption}
	}

	return svgPaintRow(
		panel("stroke-color:#1d4ed8", "stroke-color:#1d4ed8 paints the stroke blue"),
		panel("stroke-color:#1d4ed8;stroke-image:url(#spg)", "stroke-image:url(#spg) wins over stroke-color: blue to green"),
		panel("stroke:#16a34a;stroke-color:#1d4ed8", "an ordinary stroke:#16a34a wins over both"),
	)
}

func demoSvgPaintAlign() string {
	panel := func(style, caption string) svgPaintPanel {
		shape := svgPaintBox + ` fill="#fef3c7" stroke="#dc2626" stroke-width="16" style="` + style + `"/>`

		return svgPaintPanel{svgPaintW, svgPaintH, shape + svgPaintEdge(svgPaintBox+`/>`), caption}
	}

	return svgPaintRow(
		panel("", "control: the stroke is centered on the black edge"),
		panel("stroke-align:inset", "stroke-align:inset keeps the whole stroke inside the edge"),
		panel("stroke-align:outset", "stroke-align:outset puts the whole stroke outside the edge"),
		panel("stroke-alignment:inner", "stroke-alignment:inner is the same as inset"),
		panel("stroke-alignment:outer", "stroke-alignment:outer is the same as outset"),
	)
}

// svgPaintLine is a thick dashed line (dashes 36 on, 22 off) 300 long, with a
// black tick at each end of the path and a faint grid mark every 58 units, the
// length of one dash and gap. The control ends in a 10 unit stub.
func svgPaintLine(style string) string {
	var grid strings.Builder

	for x := 20; x <= 320; x += 58 {
		fmt.Fprintf(&grid, "M%d 30 V36 ", x)
	}

	return `<path d="M20 12 H320" fill="none" stroke="#dc2626" stroke-width="10" stroke-dasharray="36 22" style="` + style + `"/>` +
		`<path d="` + grid.String() + `" fill="none" stroke="#94a3b8" stroke-width="1"/>` +
		`<path d="M20 2 V24 M320 2 V24" fill="none" stroke="#000000" stroke-width="1.5"/>`
}

// svgPaintRing is a dashed circle (dashes 18 on, 12 off) 251 long. The dashes
// start at the black dot on the right; the control's last dash runs into the
// first one there and makes a dash that is longer than the rest.
func svgPaintRing(style string) string {
	return `<circle cx="55" cy="55" r="40" fill="none" stroke="#2563eb" stroke-width="10" stroke-dasharray="18 12" style="` + style + `"/>` +
		`<circle cx="95" cy="55" r="3" fill="#000000"/>`
}

func demoSvgPaintJustify() string {
	line := func(style, caption string) svgPaintPanel {
		return svgPaintPanel{340, 40, svgPaintLine(style), caption}
	}

	ring := func(style, caption string) svgPaintPanel {
		return svgPaintPanel{120, 110, svgPaintRing(style), caption}
	}

	return svgPaintRow(
		line("", "control: dashes 36 on, 22 off. The line ends in a 10 unit stub, not a full dash"),
		line("stroke-dash-justify:stretch gaps", "stretch gaps: gaps 22 become 30, the line starts and ends on a full dash"),
		line("stroke-dash-justify:compress gaps", "compress gaps: gaps 22 become 17, one more dash fits"),
		line("stroke-dash-justify:stretch dashes", "stretch dashes: dashes 36 become 42, gaps stay 22"),
		line("stroke-dash-justify:compress dashes", "compress dashes: dashes 36 become 32, gaps stay 22"),
		line("stroke-dashadjust:stretch", "stroke-dashadjust:stretch scales dashes and gaps together: 36 and 22 become 40 and 25"),
	) + svgPaintRow(
		ring("", "control: dashes 18 on, 12 off. At the black dot the last dash runs into the first, one dash is longer"),
		ring("stroke-dash-justify:stretch gaps", "stretch gaps: even rhythm all the way round, no long dash"),
		ring("stroke-dash-justify:compress gaps", "compress gaps: a tighter even rhythm"),
		ring("stroke-dash-justify:stretch dashes", "stretch dashes: longer even dashes"),
		ring("stroke-dash-justify:compress dashes", "compress dashes: shorter even dashes"),
	)
}

func demoSvgPaintCorner() string {
	panel := func(style, caption string) svgPaintPanel {
		shape := `<rect x="8" y="8" width="56" height="24" fill="none" stroke="#dc2626" stroke-width="1" ` +
			`stroke-dasharray="4 8" style="` + style + `"/>`

		return svgPaintPanel{170, 92, `<g transform="scale(2)">` + shape + `</g>`, caption}
	}

	return svgPaintRow(
		panel("", "control: three corners are bare, no dash runs through them"),
		panel("stroke-dash-corner:5px", "stroke-dash-corner:5px stretches the nearest dash over each bare corner"),
		panel("stroke-dashcorner:5px", "stroke-dashcorner:5px is the same value, other spelling"),
	)
}

func demoSvgPaintFillTiles() string {
	panel := func(style, caption string) svgPaintPanel {
		shape := svgPaintGradient + `<rect x="22" y="22" width="124" height="60" stroke="#475569" stroke-width="12" ` +
			`style="fill-image:url(#spg);` + style + `"/>`

		return svgPaintPanel{svgPaintW, svgPaintH, shape, caption}
	}

	return svgPaintRow(
		panel("", "control: one gradient over the whole shape"),
		panel("fill-size:31px 60px", "fill-size:31px 60px repeats the gradient, four tiles across"),
		panel("fill-size:50px 40px;fill-repeat:no-repeat", "fill-repeat:no-repeat paints one 50x40 tile in the corner"),
		panel("fill-size:50px 40px;fill-repeat:no-repeat;fill-position:center", "fill-position:center puts that tile in the middle"),
		panel("fill-size:40px 60px;fill-repeat:space", "fill-repeat:space spreads whole tiles with gaps between"),
		panel("fill-size:40px 60px;fill-repeat:round", "fill-repeat:round stretches the tiles so they fit exactly"),
		panel("fill-size:41px 60px;fill-origin:stroke-box", "fill-origin:stroke-box starts the tiles at the outer stroke edge"),
	)
}

func demoSvgPaintStrokeTiles() string {
	panel := func(style, caption string) svgPaintPanel {
		shape := svgPaintGradient + svgPaintBox + ` fill="none" stroke-width="14" style="stroke-image:url(#spv);` + style + `"/>`

		return svgPaintPanel{svgPaintW, svgPaintH, shape, caption}
	}

	return svgPaintRow(
		panel("", "control: one gradient over the shape's box"),
		panel("stroke-size:28px 28px", "stroke-size:28px 28px repeats it in tiles along the stroke"),
		panel("stroke-size:60px 40px;stroke-repeat:no-repeat", "stroke-repeat:no-repeat keeps one tile; the rest of the stroke is empty"),
		panel("stroke-size:60px 40px;stroke-repeat:no-repeat;stroke-position:right bottom", "stroke-position:right bottom moves the tile to the far corner"),
		panel("stroke-size:28px 28px;stroke-origin:stroke-box", "stroke-origin:stroke-box starts the tiles at the outer stroke edge"),
	)
}
