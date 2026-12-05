package main

import (
	"bytes"
	"html"
	"image"
	"image/color"
	"image/png"
)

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

// fillStripesAsset names the virtual image the url() cells paint text with:
// four vertical bands, so the position along the image reads off a pixel.
const fillStripesAsset = "fill-stripes"

// fillStripeColors are the bands of the fill-stripes image, left to right.
//
//nolint:mnd // the band colors are the data of the demo image
func fillStripeColors() [4]color.NRGBA {
	return [4]color.NRGBA{
		{R: 0xf5, G: 0x9e, B: 0x0b, A: 0xff}, // amber
		{R: 0xdb, G: 0x27, B: 0x77, A: 0xff}, // pink
		{R: 0x7c, G: 0x3a, B: 0xed, A: 0xff}, // violet
		{R: 0x08, G: 0x91, B: 0xb2, A: 0xff}, // cyan
	}
}

// fillStripesPNG encodes the fill-stripes image: 32x8 pixels, four bands.
func fillStripesPNG() ([]byte, error) {
	const bandW, height, bandCount = 8, 8, 4

	img := image.NewNRGBA(image.Rect(0, 0, bandW*bandCount, height))

	for band, c := range fillStripeColors() {
		for y := range height {
			for x := range bandW {
				img.SetNRGBA(band*bandW+x, y, c)
			}
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// htmlFillAlphaBackdrop is the green box behind the translucent-color cells.
const htmlFillAlphaBackdrop = "#16a34a"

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
		Note:        "Paints the text of an HTML element with a CSS gradient or a url() image, and its -webkit-text-stroke outline with stroke-image. fill-size, fill-position, fill-repeat and fill-origin size, place and tile the image inside the break rectangle. fill-color and stroke-color give the text a flat color when no ordinary color rule is closer; space-separated rgb() and hsl() colors and color alpha work. fill-break and stroke-break set how a wrapped paragraph takes the gradient.",
		Description: "fill-image and stroke-image: a CSS gradient (linear, radial, conic, repeating or not) or a url() image; the first item of a list paints. The image is stretched to the break rectangle unless fill-size, fill-position or fill-repeat is set. Then that rectangle is the positioning area (every fill-origin keyword means it, and stroke-box grows it by half the stroke width): fill-size is auto (the natural size of a url() image, the whole area for a gradient), one or two lengths or percentages, cover or contain; fill-position places the first tile; fill-repeat is repeat, no-repeat, repeat-x, repeat-y, space or round. Where no tile reaches, the text keeps its own color. A plain color acts like fill-color, and none leaves the text alone. A url() that does not load paints its fallback color or the element's color. The paint layers over the element's color. A text-shadow stays the plain shadow color and does not split the gradient. fill-color and stroke-color: a color, including space-separated rgb() and hsl(); its alpha fades the glyphs (the fill) or the outline (the stroke). An element's own color or -webkit-text-stroke-color wins over them. fill-break and stroke-break: bounding-box | slice | clone.",
		Validate:    "Red to blue gradient on wrapped text. The control is flat slate. bounding-box: one gradient over the widest line, so the short last line stays near the red end. slice: the lines are laid end to end, so each line starts where the one above stopped and the last line ends in blue. clone: every line goes the whole way from red to blue. The radial text is yellow near the middle of the paragraph and crimson at its edge. The fill-color text is teal, and the one with its own color stays crimson. Pale text with an outline: the stroke-color outline is green, and the stroke-image outline runs red to blue on every line. fill-image:#ef4444 is flat red. The url() image has four vertical bands, amber, pink, violet and cyan: with bounding-box the bands run left to right over the widest line, with clone every line shows all four. The shadowed gradient paragraph has one red to blue gradient over all its lines, like the plain bounding-box one, with a flat slate shadow offset down and right of the glyphs. The tiled url() text repeats the four bands every 32px, amber, pink, violet, cyan, across every line. The no-repeat text shows the four bands, 25px each, only where its one 100px by 30px tile sits, over the middle of the second line, and keeps the slate color elsewhere. With fill-size:cover the image fills the paragraph height, so the left part of the paragraph shows only the first bands; with contain the whole image fits the paragraph width and covers only the top lines, and the lines below it stay slate. The rgb(8 145 178) text is the same teal as fill-color:#0891b2, and hsl(262 83% 58%) is violet. On the green backdrop, rgba(0,0,0,.5) text is dark green (half black over green) and rgb(255 255 255 / 50%) text is pale green. The same words rendered in the same place keep their glyph shape in every picture; only the paint changes.",
		Demo:        demoHTMLTextFill}
}

// htmlFillCell is one paragraph with a caption under it. id names the
// paragraph for the tests that read its picture.
func htmlFillCell(id, style, caption string) string {
	return htmlFillCellOn(id, "", style, caption)
}

// htmlFillCellOn is htmlFillCell over a box of its own background color.
func htmlFillCellOn(id, background, style, caption string) string {
	box := ""
	if background != "" {
		box = ` style="background:` + background + `"`
	}

	return `<div class="cell"><div class="tfbox"` + box + `><p class="tf" id="` + id + `" style="` + style + `">` + htmlFillS +
		`</p></div><div class="cap" style="width:` + "214" + `px">` + html.EscapeString(caption) + `</div></div>`
}

// demoHTMLTextFill is the demo of the fill-image row: the break modes on
// wrapped HTML text, then a radial gradient, a flat fill-color, the ordinary
// color rule that wins over it, and the same paint on a text outline, a
// shadowed gradient, then the sizing longhands on a url() image, the
// space-separated colors and the color alpha.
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
		htmlFillCell("tf-color-image", "fill-image:#ef4444", "fill-image:#ef4444: a plain color acts like fill-color, so flat red") +
		htmlFillCell("tf-url", "fill-image:url("+fillStripesAsset+");fill-break:bounding-box", "fill-image:url(fill-stripes), bounding-box: the four-band image stretched over all the lines") +
		htmlFillCell("tf-url-clone", "fill-image:url("+fillStripesAsset+");fill-break:clone", "the same url() image with fill-break:clone: every line shows all four bands") +
		htmlFillCell("tf-shadow", g+"fill-break:bounding-box;text-shadow:3px 3px 0 #94a3b8", "gradient text with text-shadow:3px 3px 0 #94a3b8: one gradient over all the lines, a flat slate shadow") +
		htmlFillCell("tf-tile", "fill-image:url("+fillStripesAsset+");fill-size:32px 16px;fill-repeat:repeat", "fill-size:32px 16px with fill-repeat:repeat: the four bands repeat every 32px along every line") +
		htmlFillCell("tf-norepeat", "color:#334155;fill-image:url("+fillStripesAsset+");fill-size:100px 30px;fill-repeat:no-repeat;fill-position:20px 30px", "fill-repeat:no-repeat, fill-position:20px 30px, 100px by 30px: one tile over the middle of the second line, and the text keeps its slate color elsewhere") +
		htmlFillCell("tf-cover", "color:#334155;fill-image:url("+fillStripesAsset+");fill-size:cover;fill-repeat:no-repeat", "fill-size:cover, no-repeat: the 4:1 image fills the paragraph height, so only its left bands reach the text") +
		htmlFillCell("tf-contain", "color:#334155;fill-image:url("+fillStripesAsset+");fill-size:contain;fill-repeat:no-repeat", "fill-size:contain, no-repeat: the whole image fits the paragraph width and covers only the top lines") +
		htmlFillCell("tf-rgb-space", "fill-color:rgb(8 145 178)", "fill-color:rgb(8 145 178), space-separated: the same flat teal as #0891b2") +
		htmlFillCell("tf-hsl-space", "fill-color:hsl(262 83% 58%)", "fill-color:hsl(262 83% 58%), space-separated: flat violet") +
		htmlFillCellOn("tf-alpha-black", htmlFillAlphaBackdrop, "fill-color:rgba(0,0,0,.5)", "fill-color:rgba(0,0,0,.5) over a green box: half black, so the green shows through the glyphs") +
		htmlFillCellOn("tf-alpha-white", htmlFillAlphaBackdrop, "fill-color:rgb(255 255 255 / 50%)", "fill-color:rgb(255 255 255 / 50%) over the same green box: half white, a pale green") +
		htmlFillCell("tf-stroke-alpha", "color:#fff;-webkit-text-stroke-width:2px;stroke-color:rgb(220 38 38 / 25%)", "stroke-color:rgb(220 38 38 / 25%) on a 2px outline: a faint pink outline, drawn once at 25%, not stacked") +
		shapesRes("%s", "painted: fill-image and stroke-image with a CSS gradient or a url() image on wrapped HTML text, sized, positioned and tiled by fill-size, fill-position and fill-repeat, a color fill-image, fill-color and stroke-color as flat colors, space-separated rgb() and hsl(), and the alpha of a fill color; "+
			"rotated, scaled, skewed, perspective-projected and vertical text keep the gradient, and the alpha of a stroke color paints the outline translucent")
}
