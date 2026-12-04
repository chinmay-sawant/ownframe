package main

import (
	"context"
	"fmt"
	"html"
	"strings"
)

// svgPaintTab is the "SVG fill and stroke extensions" tab: 20 properties.
func svgPaintTab() Tab {
	return Tab{ID: "svg-paint", Title: "SVG fill and stroke", Props: []Prop{
		{Name: "fill-color",
			Covers: []string{"fill-image"},
			Note:   "fill-color paints the SVG fill when no ordinary fill is set; fill-image url(#id) wins over fill-color.",
			Demo:   demoSvgPaintFill},
		{Name: "fill-break",
			Covers: []string{"fill-origin", "fill-position", "fill-repeat", "fill-size"},
			Note:   "Fill layer box, position, repeat, size, and break longhands are validated, inherited, and exported.",
			Demo: demoSvgPaintDeclared("sp-fl",
				"fill-break:clone;fill-origin:stroke-box;fill-position:left 10px top 20%;fill-repeat:no-repeat;fill-size:cover",
				[]string{"fill-break", "fill-origin", "fill-position", "fill-repeat", "fill-size"})},
		{Name: "stroke-color",
			Covers: []string{"stroke-image"},
			Note:   "stroke-color paints the SVG stroke when no ordinary stroke is set; stroke-image url(#id) wins over stroke-color.",
			Demo:   demoSvgPaintStroke},
		{Name: "stroke-align",
			Covers: []string{"stroke-alignment", "stroke-break", "stroke-origin", "stroke-position", "stroke-repeat", "stroke-size"},
			Note:   "Stroke alignment, break, origin, position, repeat, and size longhands are validated, inherited, and exported.",
			Demo: demoSvgPaintDeclared("sp-sa",
				"stroke-align:inset;stroke-alignment:outer;stroke-break:slice;stroke-origin:match-parent;stroke-position:center;stroke-repeat:repeat space;stroke-size:10px auto",
				[]string{"stroke-align", "stroke-alignment", "stroke-break", "stroke-origin", "stroke-position", "stroke-repeat", "stroke-size"})},
		{Name: "stroke-dash-corner",
			Covers: []string{"stroke-dash-justify", "stroke-dashadjust", "stroke-dashcorner"},
			Note:   "Stroke dash corner and justification longhands are validated, inherited, and exported.",
			Demo: demoSvgPaintDeclared("sp-sd",
				"stroke-dash-corner:4px;stroke-dash-justify:stretch dashes;stroke-dashadjust:compress gaps;stroke-dashcorner:none",
				[]string{"stroke-dash-corner", "stroke-dash-justify", "stroke-dashadjust", "stroke-dashcorner"})},
	}, Head: shapesHead}
}

func demoSvgPaintFill() string {
	grad := `<defs><linearGradient id="spg" x1="0%" y1="0%" x2="100%" y2="0%"><stop offset="0" stop-color="#2563eb"/><stop offset="1" stop-color="#10b981"/></linearGradient></defs>`
	svgInner := grad +
		`<rect x="10" y="12" width="110" height="60" style="fill-color:#dc2626"/>` +
		`<rect x="150" y="12" width="110" height="60" style="fill-color:#dc2626;fill-image:url(#spg)"/>`

	return svgShow("sp-fc", "fill-color", "fill-color:#dc2626;fill-image:url(#spg)", svgInner,
		"left: fill-color #dc2626 (red); right: fill-image url(#spg) wins over fill-color")
}

func demoSvgPaintStroke() string {
	grad := `<defs><linearGradient id="sps" x1="0%" y1="0%" x2="100%" y2="0%"><stop offset="0" stop-color="#7c3aed"/><stop offset="1" stop-color="#f59e0b"/></linearGradient></defs>`
	svgInner := grad +
		`<rect x="14" y="16" width="106" height="54" fill="none" stroke-width="5" style="stroke-color:#1d4ed8"/>` +
		`<rect x="154" y="16" width="106" height="54" fill="none" stroke-width="5" style="stroke-color:#1d4ed8;stroke-image:url(#sps)"/>`

	return svgShow("sp-sc", "stroke-color", "stroke-color:#1d4ed8;stroke-image:url(#sps)", svgInner,
		"left: stroke-color #1d4ed8; right: stroke-image url(#sps) wins over stroke-color")
}

func demoSvgPaintDeclared(id, style string, props []string) func() string {
	return func() string {
		label := strings.ReplaceAll(style, ";", "; ")
		markup := fmt.Sprintf(`<div style="display:block;width:100%%;margin:0 0 8px 0"><div id="%s" style="%s;font-size:12px;padding:6px 8px;background:#f1efe7;width:100%%;box-sizing:border-box;overflow-wrap:anywhere">%s</div></div>`,
			id, html.EscapeString(style), html.EscapeString(label))

		d, err := shapesLayout(context.Background(), markup)
		if err != nil {
			return markup + "<p>layout failed: " + html.EscapeString(err.Error()) + "</p>"
		}

		decl := declaredByID(d)[id]
		parts := make([]string, 0, len(props))

		for _, p := range props {
			parts = append(parts, fmt.Sprintf("%s=%q", p, decl[p]))
		}

		return markup + shapesRes("exported: %s", strings.Join(parts, ", "))
	}
}
