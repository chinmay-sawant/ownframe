package replay

import (
	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"image"
	"math"
	"strings"
)

// textFillPad is the slack in pixels around a run's ink for the temporary
// mask: the cache pad plus a pixel of fake bold.
const textFillPad = textRasterPad + 1

// gradientLayer is one gradient image that paints a run: the glyph fill or
// the glyph outline. x, y, w and h are its rectangle in device pixels,
// relative to the run's text origin (the top of the line, as the glyph
// painters take it), so the rectangle moves and transforms with the run.
type gradientLayer struct {
	image      layout.DisplayOp
	x, y, w, h float64
	ok         bool
}

// newGradientLayer places the gradient op, which carries absolute canvas
// points, against the run's baseline origin. ascent is the face ascent in
// device pixels, the distance from the text origin down to the baseline.
func newGradientLayer(gradient layout.DisplayOp, ok bool, op *layout.DisplayOp, ascent float64) gradientLayer {
	if !ok {
		return gradientLayer{}
	}

	return gradientLayer{
		image: gradient, ok: true,
		x: (gradient.X - op.X) * pxPerPt,
		y: (gradient.Y-op.Y)*pxPerPt + ascent,
		w: gradient.W * pxPerPt,
		h: gradient.H * pxPerPt,
	}
}

// drawGradientText paints a run whose glyphs (fill-image) or outline
// (stroke-image) carry a gradient from layout (Op.TextFillImage). It reports
// false when the run has neither, so the ordinary path draws it. x and y are
// the text origin in device pixels, as the glyph painters take them.
//
// The glyphs are drawn into a temporary mask the size of the run's ink, the
// gradient image is drawn into a second image at its rectangle, and the mask
// then keeps only the gradient pixels under the glyphs (BlendDestinationIn).
// The result is composited onto dst, so the clip dst carries applies. A
// gradient that does not decode paints the run in its flat color.
//
// A run with a CSS transform or a projection goes through drawXformText,
// which calls drawXformGradientText with the same machinery.
func (renderer *Renderer) drawGradientText(
	dst *ebiten.Image, face *text.GoTextFace, content string, x, y float64, op *layout.DisplayOp,
) bool {
	var geom ebiten.GeoM
	geom.Translate(x, y)

	return renderer.drawGradientRun(dst, face, content, geom, op)
}

// drawXformGradientText is drawGradientText for a run drawn through a baked
// transform. geom maps the run's text origin (top of the line, in unscaled
// device pixels) to dst. The gradient shares that map, so a rotation,
// scale or skew turns the gradient with the glyphs.
func (renderer *Renderer) drawXformGradientText(
	dst *ebiten.Image, face *text.GoTextFace, content string, geom ebiten.GeoM, op *layout.DisplayOp,
) bool {
	return renderer.drawGradientRun(dst, face, content, geom, op)
}

func (renderer *Renderer) drawGradientRun(
	dst *ebiten.Image, face *text.GoTextFace, content string, geom ebiten.GeoM, op *layout.DisplayOp,
) bool {
	fill, hasFill := op.TextFillImage()
	stroke, hasStroke := op.TextStrokeFillImage()

	if !hasFill && !hasStroke {
		return false
	}

	ascent := face.Metrics().HAscent
	run := gradientRun{
		face: face, content: content, op: op, geom: geom,
		fill:   newGradientLayer(fill, hasFill, op, ascent),
		stroke: newGradientLayer(stroke, hasStroke, op, ascent),
	}
	run.plain = geom.Element(0, 0) == 1 && geom.Element(0, 1) == 0 && geom.Element(1, 0) == 0 && geom.Element(1, 1) == 1

	pad := textFillPad
	if width, _, ok := op.TextStroke(); ok {
		pad += int(math.Ceil(width * pxPerPt / strokeHalfWidthDivisor))
	}

	ink, found := textInkBox(face, content, op.LetterSpacing*pxPerPt, op.TextAutospaceGap()*pxPerPt)
	if !found {
		return true
	}

	run.local = ink.Inset(-pad)
	renderer.paintGradientRun(dst, &run)

	return true
}

// gradientRun is everything one gradient paint needs: the shaped run, the
// map from its text origin to dst, and its ink box in text space.
type gradientRun struct {
	face    *text.GoTextFace
	content string
	op      *layout.DisplayOp
	geom    ebiten.GeoM
	// plain is set when geom only translates, so the run takes the cached
	// integer-aligned glyph path instead of the transformed one.
	plain        bool
	local        image.Rectangle
	fill, stroke gradientLayer
}

// deviceBox bounds the local box after the map, in whole pixels.
func deviceBox(local image.Rectangle, geom *ebiten.GeoM) image.Rectangle {
	lo := [2]float64{math.Inf(1), math.Inf(1)}
	hi := [2]float64{math.Inf(-1), math.Inf(-1)}

	for _, corner := range [4][2]int{
		{local.Min.X, local.Min.Y}, {local.Max.X, local.Min.Y}, {local.Max.X, local.Max.Y}, {local.Min.X, local.Max.Y},
	} {
		x, y := geom.Apply(float64(corner[0]), float64(corner[1]))
		lo[0], lo[1] = math.Min(lo[0], x), math.Min(lo[1], y)
		hi[0], hi[1] = math.Max(hi[0], x), math.Max(hi[1], y)
	}

	return image.Rect(int(math.Floor(lo[0])), int(math.Floor(lo[1])), int(math.Ceil(hi[0])), int(math.Ceil(hi[1])))
}

// compose paints the run's outline and glyph layers onto target through
// geom, which maps the text origin to target pixels. rect is the part of
// target the run can touch.
func (renderer *Renderer) composeGradientRun(target *ebiten.Image, rect image.Rectangle, run *gradientRun, geom ebiten.GeoM) {
	flatStroke := func(dst *ebiten.Image, g ebiten.GeoM) {
		if run.plain {
			renderer.drawTextStroke(dst, run.face, run.content, g.Element(0, geomTransCol), g.Element(1, geomTransCol), run.op)

			return
		}

		renderer.drawXformTextStroke(dst, run.face, run.content, g, run.op)
	}

	flatFill := func(dst *ebiten.Image, g ebiten.GeoM) {
		if run.plain {
			renderer.drawFlatText(dst, run.face, run.content, g.Element(0, geomTransCol), g.Element(1, geomTransCol), run.op)

			return
		}

		renderer.drawXformTextSpaced(dst, run.content, run.face, g, run.op)
	}

	if run.stroke.ok {
		renderer.maskGradient(target, rect, &run.stroke, geom, flatStroke)
	} else {
		flatStroke(target, geom)
	}

	if run.fill.ok {
		renderer.maskGradient(target, rect, &run.fill, geom, flatFill)

		return
	}

	flatFill(target, geom)
}

// drawFlatText is the ordinary fill path: the raster cache, then the direct
// run.
func (renderer *Renderer) drawFlatText(dst *ebiten.Image, face *text.GoTextFace, content string, x, y float64, op *layout.DisplayOp) {
	if !strings.ContainsRune(content, '\t') && renderer.cachedTextRun(dst, op, face, content, x, y) {
		return
	}

	renderer.drawTextRun(dst, face, content, x, y, op)
}

// maskGradient draws one gradient through a mask onto target at rect.
// drawMask paints the glyph (or outline) shape into the mask through the
// geom it is handed, which already maps the text origin onto the mask's
// pixels. The gradient lands through the same map, so it follows any rotation,
// scale or skew in geom.
func (renderer *Renderer) maskGradient(
	target *ebiten.Image, rect image.Rectangle, layer *gradientLayer, geom ebiten.GeoM,
	drawMask func(mask *ebiten.Image, geom ebiten.GeoM),
) {
	local := geom
	local.Translate(-float64(rect.Min.X), -float64(rect.Min.Y))

	src := renderer.decodedImage(&layer.image)

	mask := renderer.gradText.scratch.get(rect.Dx(), rect.Dy())
	defer renderer.gradText.scratch.put(mask)

	drawMask(mask.view, local)

	at := translateGeo(float64(rect.Min.X), float64(rect.Min.Y))

	if src == nil {
		// No gradient to apply: the mask is the run in its flat color.
		target.DrawImage(mask.view, &ebiten.DrawImageOptions{GeoM: at})

		return
	}

	painted := renderer.gradText.scratch.get(rect.Dx(), rect.Dy())
	defer renderer.gradText.scratch.put(painted)

	bounds := src.Bounds()
	geo := ebiten.GeoM{}
	geo.Scale(layer.w/float64(bounds.Dx()), layer.h/float64(bounds.Dy()))
	geo.Translate(layer.x, layer.y)
	geo.Concat(local)

	painted.view.DrawImage(src, &ebiten.DrawImageOptions{GeoM: geo, Filter: ebiten.FilterLinear})
	painted.view.DrawImage(mask.view, &ebiten.DrawImageOptions{Blend: ebiten.BlendDestinationIn})

	target.DrawImage(painted.view, &ebiten.DrawImageOptions{GeoM: at})
}

func translateGeo(tx, ty float64) ebiten.GeoM {
	geo := ebiten.GeoM{}
	geo.Translate(tx, ty)

	return geo
}
