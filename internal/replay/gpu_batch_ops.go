package replay

import (
	"image"
	"image/color"
	"math"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/masking"
	"github.com/hajimehoshi/ebiten/v2"
)

// batchClass says how the batcher takes an op, or that it cannot.
type batchClass uint8

const (
	classNone         batchClass = iota // legacy painter
	classFillSharp                      // snapped rectangle fill
	classFillRound                      // one circular radius
	classFillCorners                    // four circular radii
	classStroke                         // uniform border, one circular radius
	classStrokeMasked                   // sharp border on selected sides
	classStrokeNone                     // unknown mask bits: paints nothing
	classLine                           // horizontal or vertical solid line
	classXformFill                      // 2D similarity transform, one radius
	classXformStroke                    // 2D similarity transform, uniform border
)

// classifyBatch decides how op paints through the batcher. It is pure: the
// result depends on the op alone, so a chunk planner can ask the same
// question without queueing anything. Anything else flushes the open batch
// and runs the legacy painter, which keeps CSS paint order exact:
// elliptical corners, dashed borders, diagonal lines, paths, text, images,
// grids, projective transforms and clipped transformed shapes.
func classifyBatch(op *layout.DisplayOp) (batchClass, [4]float64) {
	if _, ok := textProjection(op); ok {
		return classNone, [4]float64{}
	}

	transformed := op.XformSet && !op.Transform().IsIdentity()
	if transformed && !gpuBatchPhase3 {
		return classNone, [4]float64{}
	}
	if transformed {
		if _, projective := op.ProjectiveTransformValue(); projective {
			return classNone, [4]float64{}
		}
		if _, _, _, _, clipped := op.OverflowClip(); clipped {
			return classNone, [4]float64{}
		}
		if _, ok := (affineOf(op, 0, 0)).uniformScale(); !ok {
			return classNone, [4]float64{}
		}
	}

	switch op.Kind {
	case layout.DisplayOpFillRect:
		return classifyFill(op, transformed)
	case layout.DisplayOpStrokeRect:
		return classifyStroke(op, transformed)
	case layout.DisplayOpLine:
		if transformed {
			return classNone, [4]float64{}
		}
		if _, _, w, h, _ := op.PaintLineGeometry(); w != 0 && h != 0 {
			return classNone, [4]float64{}
		}

		return classLine, [4]float64{}
	}

	return classNone, [4]float64{}
}

func classifyFill(op *layout.DisplayOp, transformed bool) (batchClass, [4]float64) {
	radii, ok := masking.FillRadii(op)
	if !ok {
		return classNone, [4]float64{}
	}

	uniform := radii[0] == radii[1] && radii[1] == radii[2] && radii[2] == radii[3]
	switch {
	case transformed && uniform:
		return classXformFill, radii
	case transformed:
		return classNone, radii
	case radii == [4]float64{}:
		return classFillSharp, radii
	case uniform:
		return classFillRound, radii
	case !gpuBatchPhase3:
		return classNone, radii
	}

	return classFillCorners, radii
}

func classifyStroke(op *layout.DisplayOp, transformed bool) (batchClass, [4]float64) {
	if op.StrokeMask&^0x0F != 0 {
		return classStrokeNone, [4]float64{}
	}

	rx, ry := masking.RadiiXY(op)
	if rx != ry || rx[0] != rx[1] || rx[1] != rx[2] || rx[2] != rx[3] {
		return classNone, rx
	}

	switch {
	case op.StrokeMask != 0 && rx[0] == 0 && !transformed && gpuBatchPhase3:
		return classStrokeMasked, rx
	case op.StrokeMask != 0:
		return classNone, rx
	case transformed:
		return classXformStroke, rx
	}

	return classStroke, rx
}

// affineOf converts the op's baked transform to a local-pixel matrix, as
// xformGeom does for the legacy painter.
func affineOf(op *layout.DisplayOp, dx, dy float64) affine {
	g := xformGeom(op, dx, dy)

	return affine{
		a: g.Element(0, 0), c: g.Element(0, 1), e: g.Element(0, geomTransCol),
		b: g.Element(1, 0), d: g.Element(1, 1), f: g.Element(1, geomTransCol),
	}
}

// batchable reports whether the batcher takes the op, for planners that
// choose between a baked chunk and direct drawing.
func batchable(op *layout.DisplayOp) bool {
	class, _ := classifyBatch(op)

	return class != classNone
}

// tryBatchOp queues op on the renderer's batch and reports true, or reports
// false so the caller flushes and paints the legacy way.
func (renderer *Renderer) tryBatchOp(dst *ebiten.Image, op *layout.DisplayOp, dx, dy float64) bool {
	batch := &renderer.batch
	if dst == nil || !batch.enabled() {
		return false
	}

	class, radii := classifyBatch(op)
	if class == classNone {
		return false
	}

	clr := rgba(op)
	x := float32(op.X*pxPerPt + dx)
	y := float32(op.Y*pxPerPt + dy)
	w := float32(op.W * pxPerPt)
	h := float32(op.H * pxPerPt)

	switch class {
	case classNone:
		return false
	case classStrokeNone:
		return true
	case classFillSharp:
		left, top, right, bottom := snapped(op, dx, dy)

		return batch.pushQuad(dst, left, top, right-left, bottom-top, 0, 0, clr)
	case classFillRound:
		return batch.pushQuad(dst, x, y, w, h, float32(radii[0]*pxPerPt), 0, clr)
	case classFillCorners:
		return batch.pushCorners(dst, x, y, w, h, radius4(radii), clr)
	case classStroke:
		return batch.pushQuad(dst, x, y, w, h, float32(radii[0]*pxPerPt), strokeWidth(op), clr)
	case classStrokeMasked:
		return pushMaskedSides(batch, dst, x, y, w, h, strokeWidth(op), op.StrokeMask, clr)
	case classLine:
		return pushLine(batch, dst, op, dx, dy, clr)
	case classXformFill:
		return batch.pushTransformed(dst, affineOf(op, dx, dy), w, h, float32(radii[0]*pxPerPt), 0, clr)
	case classXformStroke:
		return batch.pushTransformed(dst, affineOf(op, dx, dy), w, h, float32(radii[0]*pxPerPt), strokeWidth(op), clr)
	}

	return false
}

// strokeWidth is the border width in pixels, never under one.
func strokeWidth(op *layout.DisplayOp) float32 {
	width := float32(op.Width * pxPerPt)
	if width < 1 {
		return 1
	}

	return width
}

// pushMaskedSides queues the straight sides of a sharp border as plain
// quads, with the same corner joins as strokeMaskedSides.
func pushMaskedSides(b *rectBatch, dst *ebiten.Image, x, y, w, h, width float32, mask uint8, clr color.RGBA) bool {
	half := width / halfDiv
	hasTop := mask&strokeMaskTop != 0
	hasRight := mask&strokeMaskRight != 0
	hasBottom := mask&strokeMaskBottom != 0
	hasLeft := mask&strokeMaskLeft != 0

	horizontal := func(edgeY float32) bool {
		x0, x1 := x, x+w
		if hasLeft {
			x0 -= half
		}
		if hasRight {
			x1 += half
		}

		return b.pushQuad(dst, x0, edgeY, x1-x0, width, 0, 0, clr)
	}
	vertical := func(edgeX float32) bool {
		y0, y1 := y, y+h
		if hasTop {
			y0 += half
		}
		if hasBottom {
			y1 -= half
		}

		return b.pushQuad(dst, edgeX, y0, width, y1-y0, 0, 0, clr)
	}

	ok := true
	if hasTop {
		ok = horizontal(y-half) && ok
	}
	if hasBottom {
		ok = horizontal(y+h-half) && ok
	}
	if hasRight {
		ok = vertical(x+w-half) && ok
	}
	if hasLeft {
		ok = vertical(x-half) && ok
	}

	return ok
}

// pushLine queues a horizontal or vertical solid line as a rectangle with
// the same pixel snapping as drawLine.
func pushLine(b *rectBatch, dst *ebiten.Image, op *layout.DisplayOp, dx, dy float64, clr color.RGBA) bool {
	x, y, w, h, width := op.PaintLineGeometry()

	stroke := math.Round(width * pxPerPt)
	if stroke < 1 {
		stroke = 1
	}
	half := stroke / lineHalf / pxPerPt

	var box image.Rectangle
	if op.H <= 0 {
		box = snap(x-half, y-half, w+lineHalf*half, lineHalf*half)
	} else {
		box = snap(x-half, y-half, lineHalf*half, h+lineHalf*half)
	}

	return b.pushQuad(dst,
		float32(box.Min.X)+float32(dx), float32(box.Min.Y)+float32(dy),
		float32(box.Dx()), float32(box.Dy()), 0, 0, clr)
}
