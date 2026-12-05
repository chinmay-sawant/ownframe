package bitmap

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"

	"github.com/chinmay-sawant/blinkless/layout"
)

// strokeRingPoints is how many offsets one ring of the outline uses.
const strokeRingPoints = 12

// strokeHalfWidthDivisor turns a stroke width into the radius of its centre ring.
// wideStrokeRadius is the radius in pixels above which a smaller inner ring is
// drawn too, and innerRingDivisor sets that inner ring to half the radius.
const (
	strokeHalfWidthDivisor = 2
	wideStrokeRadius       = 1.5
	innerRingDivisor       = 2
)

// paintTextStroke paints the -webkit-text-stroke outline under the fill by
// drawing the run in the stroke color on a circle of half the stroke width,
// and on a smaller ring for wide strokes. The caller draws the fill after, so
// only the outer half of the stroke shows. A real stroke is centered on the
// glyph edge and paints over the fill.
func paintTextStroke(dst *image.NRGBA, op *layout.DisplayOp, face font.Face, content string, x, y float64) {
	width, rgb, ok := op.TextStroke()
	if !ok {
		return
	}

	// The outline has its own alpha (stroke-color): the element opacity, without
	// the fill's Alpha, times the outline's.
	opacity := op.Opacity()
	if op.Alpha > 0 && op.Alpha < 1 {
		opacity /= float64(op.Alpha)
	}

	opacity *= op.TextStrokeAlpha()

	radius := width * pxPerPt / strokeHalfWidthDivisor

	if opacity >= 1 {
		paintStrokeRings(dst, op, face, content, x, y, radius, rgb, channelMax)

		return
	}

	// The outline is many shifted copies of the run. Drawn translucent they
	// would stack and come out nearly opaque, so draw them opaque on a layer
	// and lay the layer down once at the outline's alpha.
	pad := radius + op.Size*pxPerPt*strokeLayerPadScale
	bounds := image.Rect(
		int(math.Floor(x*pxPerPt-pad)), int(math.Floor(y*pxPerPt-pad)),
		int(math.Ceil((x+op.W)*pxPerPt+pad)), int(math.Ceil(y*pxPerPt+pad)),
	).Intersect(dst.Bounds())
	if bounds.Empty() {
		return
	}

	layer := image.NewNRGBA(bounds)
	paintStrokeRings(layer, op, face, content, x, y, radius, rgb, channelMax)

	mask := image.NewUniform(color.Alpha{A: channel(opacity)})
	draw.DrawMask(dst, bounds, layer, bounds.Min, mask, image.Point{}, draw.Over)
}

// strokeLayerPadScale is how many font sizes of room the translucent outline
// layer keeps above and below the baseline and past the run's ends.
const strokeLayerPadScale = 1.5

// paintStrokeRings draws the run on each ring offset in the outline color at
// the given 0..255 alpha.
func paintStrokeRings(
	dst *image.NRGBA, op *layout.DisplayOp, face font.Face, content string, x, y, radius float64,
	rgb [3]float64, alpha uint8,
) {
	rings := []float64{radius}

	if radius > wideStrokeRadius {
		rings = append(rings, radius/innerRingDivisor)
	}

	for _, ring := range rings {
		for step := range strokeRingPoints {
			angle := 2 * math.Pi * float64(step) / strokeRingPoints
			drawer := font.Drawer{
				Dst:  dst,
				Src:  image.NewUniform(color.NRGBA{R: channel(rgb[0]), G: channel(rgb[1]), B: channel(rgb[2]), A: alpha}),
				Face: face,
				Dot: fixed.Point26_6{
					X: fixed.Int26_6(math.Round((x*pxPerPt + ring*math.Cos(angle)) * fixedPointScale)),
					Y: fixed.Int26_6(math.Round((y*pxPerPt + ring*math.Sin(angle)) * fixedPointScale)),
				},
			}
			drawString(&drawer, content, op.LetterSpacing*pxPerPt, op.TextAutospaceGap()*pxPerPt, op.W*pxPerPt)
		}
	}
}
