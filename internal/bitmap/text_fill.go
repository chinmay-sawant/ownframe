package bitmap

import (
	"image"
	"image/draw"
	"math"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/masking"
)

// textFillPad is the slack in pixels around a run for the temporary mask: the
// italic overhang, fake bold, and the stroke ring.
const textFillPad = 6

// paintGradientText paints a run whose glyphs (fill-image) or outline
// (stroke-image) carry a gradient from layout (Op.TextFillImage). It reports
// false when the run has neither, so the ordinary path draws it.
//
// The glyphs are drawn into a transparent mask the size of the run, the
// gradient is scaled into a second buffer at its rectangle, and the mask
// alpha scales the gradient alpha before the result is composited onto dst. A
// gradient that does not decode paints the run in its flat color.
func paintGradientText(dst *image.NRGBA, op *layout.DisplayOp, face font.Face, content string, x, y float64) bool {
	fill, hasFill := op.TextFillImage()
	stroke, hasStroke := op.TextStrokeFillImage()

	if !hasFill && !hasStroke {
		return false
	}

	metrics := face.Metrics()
	pad := textFillPad
	if width, _, ok := op.TextStroke(); ok {
		pad += int(math.Ceil(width * pxPerPt / strokeHalfWidthDivisor))
	}

	rect := image.Rect(
		int(math.Floor(x*pxPerPt))-pad,
		int(math.Floor(y*pxPerPt))-metrics.Ascent.Ceil()-pad,
		int(math.Ceil((x+op.W)*pxPerPt))+pad,
		int(math.Ceil(y*pxPerPt))+metrics.Descent.Ceil()+pad,
	).Intersect(dst.Bounds())
	if rect.Empty() {
		return true
	}

	if hasStroke {
		mask := image.NewNRGBA(rect)
		paintTextStroke(mask, op, face, content, x, y)
		applyTextGradient(dst, mask, &stroke)
	} else {
		paintTextStroke(dst, op, face, content, x, y)
	}

	if hasFill {
		mask := image.NewNRGBA(rect)
		paintTextFill(mask, op, face, content, x, y)
		applyTextGradient(dst, mask, &fill)

		return true
	}

	paintTextFill(dst, op, face, content, x, y)

	return true
}

// applyTextGradient composites the gradient over dst where mask has ink. The
// gradient op holds canvas points; a bitmap page has no scroll offset.
func applyTextGradient(dst, mask *image.NRGBA, gradient *layout.DisplayOp) {
	rect := mask.Bounds()

	src, _, skip, err := masking.DecodeImage(gradient)
	if skip || err != nil {
		draw.Draw(dst, rect, mask, rect.Min, draw.Over)

		return
	}

	frame := image.Rect(
		int(math.Round(gradient.X*pxPerPt)), int(math.Round(gradient.Y*pxPerPt)),
		int(math.Round((gradient.X+gradient.W)*pxPerPt)), int(math.Round((gradient.Y+gradient.H)*pxPerPt)),
	)
	if frame.Empty() {
		return
	}

	painted := image.NewNRGBA(rect)
	xdraw.BiLinear.Scale(painted, frame, src, src.Bounds(), draw.Src, nil)

	// The mask carries the run alpha (opacity and antialiasing); keep the
	// gradient color and scale only its alpha.
	for i := 0; i+3 < len(painted.Pix) && i+3 < len(mask.Pix); i += 4 {
		painted.Pix[i+3] = uint8(uint32(painted.Pix[i+3]) * uint32(mask.Pix[i+3]) / channelMax & channelMax)
	}

	draw.Draw(dst, rect, painted, rect.Min, draw.Over)
}
