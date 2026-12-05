package main

import "html"

// The fill-image row paints the text of a wrapped HTML paragraph with a CSS
// gradient. fill-break says how that gradient spreads over the lines the
// paragraph wraps into: one gradient over the union box of all lines
// (bounding-box, the initial value), the lines laid end to end in one strip
// (slice), or a whole gradient per line (clone). Every paragraph has long
// first lines and a short last line that start at the same x, so the three
// modes give three different pictures.

const (
	htmlFillW = 214 // paragraph width in px
	htmlFillS = "Gradients paint wrapped words, and so on to the end"
)

// htmlFillGradient runs red to blue, left to right. The ends are far apart so
// the position along the gradient reads off a pixel.
const htmlFillGradient = "linear-gradient(90deg,#ef4444,#2563eb)"

const htmlFillHead = `<style>.tf{margin:0;width:214px;font-size:22px;font-weight:700;line-height:30px}` +
	`.tfbox{width:214px;background:#f8fafc}</style>`

// htmlTextFillRow is the row of the fill-image property and, with it,
// stroke-image: both paint a CSS gradient on wrapped HTML text.
func htmlTextFillRow() Prop {
	return Prop{Name: "fill-image",
		Covers:      []string{"stroke-image"},
		Note:        "Paints the text of an HTML element with a CSS gradient, and its -webkit-text-stroke outline with stroke-image. fill-color and stroke-color give the text a flat color when no ordinary color rule is closer. fill-break and stroke-break set how a wrapped paragraph takes the gradient.",
		Description: "fill-image and stroke-image: a CSS gradient (linear, radial, conic, repeating or not); the first item of a list paints, and a color or none leaves the text alone. The gradient layers over the element's color. fill-color and stroke-color: a color. An element's own color or -webkit-text-stroke-color wins over them. fill-break and stroke-break: bounding-box | slice | clone.",
		Validate:    "Red to blue gradient on wrapped text. The control is flat slate. bounding-box: one gradient over the widest line, so the short last line stays near the red end. slice: the lines are laid end to end, so each line starts where the one above stopped and the last line ends in blue. clone: every line goes the whole way from red to blue. The radial text is yellow near the middle of the paragraph and crimson at its edge. The fill-color text is teal, and the one with its own color stays crimson. Pale text with an outline: the stroke-color outline is green, and the stroke-image outline runs red to blue on every line. The same words rendered in the same place keep their glyph shape in every picture; only the paint changes.",
		Demo:        demoHTMLTextFill}
}

// htmlFillCell is one paragraph with a caption under it. id names the
// paragraph for the tests that read its picture.
func htmlFillCell(id, style, caption string) string {
	return `<div class="cell"><div class="tfbox"><p class="tf" id="` + id + `" style="` + style + `">` + htmlFillS +
		`</p></div><div class="cap" style="width:` + "214" + `px">` + html.EscapeString(caption) + `</div></div>`
}

// demoHTMLTextFill is the demo of the fill-image row: the break modes on
// wrapped HTML text, then a radial gradient, a flat fill-color, the ordinary
// color rule that wins over it, and the same paint on a text outline.
func demoHTMLTextFill() string {
	g := "fill-image:" + htmlFillGradient + ";"

	return htmlFillHead +
		htmlFillCell("tf-control", "color:#334155", "control: flat color:#334155, no fill-image") +
		htmlFillCell("tf-box", g+"fill-break:bounding-box", "fill-break:bounding-box: one gradient over all the lines, so the short last line stays in the red end") +
		htmlFillCell("tf-slice", g+"fill-break:slice", "fill-break:slice: the lines laid end to end, so each line takes the next slice and the last one the blue tail") +
		htmlFillCell("tf-clone", g+"fill-break:clone", "fill-break:clone: every line has its own whole red to blue gradient") +
		htmlFillCell("tf-radial", "fill-image:radial-gradient(circle,#fde047,#be123c);fill-break:bounding-box", "a radial gradient: yellow in the middle of the lines, crimson at the edge") +
		htmlFillCell("tf-color", "fill-color:#0891b2", "fill-color:#0891b2 with no color rule on the element: flat teal") +
		htmlFillCell("tf-own", "fill-color:#0891b2;color:#be123c", "fill-color beside the element's own color:#be123c: the ordinary color rule wins, so crimson") +
		htmlFillCell("tf-stroke", "color:#e2e8f0;-webkit-text-stroke-width:1.5px;stroke-color:#16a34a", "stroke-color:#16a34a on a -webkit-text-stroke-width:1.5px outline over pale text: a flat green outline") +
		htmlFillCell("tf-stroke-grad", "color:#e2e8f0;-webkit-text-stroke-width:1.5px;stroke-image:"+htmlFillGradient+";stroke-break:clone", "stroke-image with stroke-break:clone: each line's outline has the whole red to blue gradient") +
		shapesRes("%s", "painted: fill-image and stroke-image with a CSS gradient on wrapped HTML text, fill-color and stroke-color as flat colors; "+
			"text that is rotated or has a CSS transform keeps its flat color")
}
