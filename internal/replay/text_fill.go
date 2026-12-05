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

// drawGradientText paints a run whose glyphs (fill-image) or outline
// (stroke-image) carry a gradient from layout (Op.TextFillImage). It reports
// false when the run has neither, so the ordinary path draws it.
//
// The glyphs are drawn into a temporary mask the size of the run's ink, the
// gradient image is drawn into a second image at its rectangle, and the mask
// then keeps only the gradient pixels under the glyphs (BlendDestinationIn).
// The result is composited onto dst, so the clip dst carries applies. The
// mask goes through the text raster cache like any run. A gradient that does
// not decode paints the run in its flat color.
//
// A run with a CSS transform or a projection never reaches this function:
// drawOpAt sends it through drawXformText, which paints the flat color.
func (renderer *Renderer) drawGradientText(
	dst *ebiten.Image, face *text.GoTextFace, content string, x, y, dx, dy float64, op *layout.DisplayOp,
) bool {
	fill, hasFill := op.TextFillImage()
	stroke, hasStroke := op.TextStrokeFillImage()

	if !hasFill && !hasStroke {
		return false
	}

	pad := textFillPad
	if width, _, ok := op.TextStroke(); ok {
		pad += int(math.Ceil(width * pxPerPt / strokeHalfWidthDivisor))
	}

	rect, ok := renderer.textFillRect(dst, face, content, x, y, op, pad)
	if !ok {
		return true
	}

	if hasStroke {
		renderer.maskGradient(dst, rect, &stroke, dx, dy, func(mask *ebiten.Image, ox, oy float64) {
			renderer.drawTextStroke(mask, face, content, x+ox, y+oy, op)
		})
	} else {
		renderer.drawTextStroke(dst, face, content, x, y, op)
	}

	if hasFill {
		renderer.maskGradient(dst, rect, &fill, dx, dy, func(mask *ebiten.Image, ox, oy float64) {
			renderer.drawFlatText(mask, face, content, x+ox, y+oy, op)
		})

		return true
	}

	renderer.drawFlatText(dst, face, content, x, y, op)

	return true
}

// drawFlatText is the ordinary fill path: the raster cache, then the direct
// run.
func (renderer *Renderer) drawFlatText(dst *ebiten.Image, face *text.GoTextFace, content string, x, y float64, op *layout.DisplayOp) {
	if !strings.ContainsRune(content, '\t') && renderer.cachedTextRun(dst, op, face, content, x, y) {
		return
	}

	renderer.drawTextRun(dst, face, content, x, y, op)
}

// textFillRect is the device rectangle the run's ink and outline can touch,
// clipped to dst. It reports false when nothing can show.
func (renderer *Renderer) textFillRect(
	dst *ebiten.Image, face *text.GoTextFace, content string, x, y float64, op *layout.DisplayOp, pad int,
) (image.Rectangle, bool) {
	ink, found := textInkBox(face, content, op.LetterSpacing*pxPerPt, op.TextAutospaceGap()*pxPerPt)
	if !found {
		return image.Rectangle{}, false
	}

	left, top := int(math.Floor(x)), int(math.Floor(y))
	rect := image.Rect(left+ink.Min.X-pad, top+ink.Min.Y-pad, left+ink.Max.X+pad, top+ink.Max.Y+pad)
	rect = rect.Intersect(dst.Bounds())

	return rect, !rect.Empty()
}

// maskGradient draws one gradient through a mask. drawMask paints the glyph
// (or outline) shape into the temporary mask; its offsets move the page's
// device origin onto the mask's. The gradient image op carries its rectangle
// in canvas points.
func (renderer *Renderer) maskGradient(
	dst *ebiten.Image, rect image.Rectangle, gradient *layout.DisplayOp, dx, dy float64,
	drawMask func(mask *ebiten.Image, ox, oy float64),
) {
	ox, oy := -float64(rect.Min.X), -float64(rect.Min.Y)
	src := renderer.decodedImage(gradient)

	mask := ebiten.NewImage(rect.Dx(), rect.Dy())
	defer mask.Deallocate()

	drawMask(mask, ox, oy)

	if src == nil {
		// No gradient to apply: the mask is the run in its flat color.
		dst.DrawImage(mask, &ebiten.DrawImageOptions{GeoM: translateGeo(float64(rect.Min.X), float64(rect.Min.Y))})

		return
	}

	painted := ebiten.NewImage(rect.Dx(), rect.Dy())
	defer painted.Deallocate()

	bounds := src.Bounds()
	geo := ebiten.GeoM{}
	geo.Scale(gradient.W*pxPerPt/float64(bounds.Dx()), gradient.H*pxPerPt/float64(bounds.Dy()))
	// The gradient op holds canvas points, so its device origin is its own
	// position plus the page translation, moved onto the mask's origin.
	geo.Translate(gradient.X*pxPerPt+dx+ox, gradient.Y*pxPerPt+dy+oy)

	painted.DrawImage(src, &ebiten.DrawImageOptions{GeoM: geo, Filter: ebiten.FilterLinear})
	painted.DrawImage(mask, &ebiten.DrawImageOptions{Blend: ebiten.BlendDestinationIn})

	dst.DrawImage(painted, &ebiten.DrawImageOptions{GeoM: translateGeo(float64(rect.Min.X), float64(rect.Min.Y))})
}

func translateGeo(tx, ty float64) ebiten.GeoM {
	geo := ebiten.GeoM{}
	geo.Translate(tx, ty)

	return geo
}
