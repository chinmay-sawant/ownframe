package replay

import (
	"fmt"
	"image"
	"math"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/hajimehoshi/ebiten/v2"
)

const batchDisplayW, batchDisplayH = 240, 200

// batchOp builds one op in pixel units for a display with PointsPerPixel
// pxPerPt.
func batchOp(kind layout.DisplayOp, x, y, w, h, radius, width, alpha float64, rgb [3]float64) layout.DisplayOp {
	return layout.DisplayOp{
		Kind: kind.Kind, X: x / pxPerPt, Y: y / pxPerPt, W: w / pxPerPt, H: h / pxPerPt,
		Radius: radius / pxPerPt, Width: width / pxPerPt,
		R: rgb[0], G: rgb[1], B: rgb[2], Alpha: alpha,
	}
}

func batchDisplay(ops []layout.DisplayOp) *layout.Display {
	d := &layout.Display{
		Width: batchDisplayW, Height: batchDisplayH, PointsPerPixel: pxPerPt,
		Ops: ops, Order: make([]int, len(ops)),
	}
	for i := range ops {
		d.Order[i] = i
	}

	return d
}

// batchScenarios are displays that cover every class the batcher takes and
// the fallbacks between them, so paint order is exercised.
func batchScenarios() map[string]*layout.Display {
	fill := layout.DisplayOp{Kind: layout.DisplayOpFillRect}
	stroke := layout.DisplayOp{Kind: layout.DisplayOpStrokeRect}
	line := layout.DisplayOp{Kind: layout.DisplayOpLine}
	red, green, blue := [3]float64{0.9, 0.2, 0.2}, [3]float64{0.2, 0.7, 0.3}, [3]float64{0.2, 0.4, 0.9}

	mixed := []layout.DisplayOp{
		batchOp(fill, 10, 10, 220, 180, 0, 0, 1, [3]float64{0.95, 0.95, 0.95}),
		batchOp(fill, 20, 20, 90, 50, 12, 0, 1, red),
		batchOp(stroke, 20, 20, 90, 50, 12, 2, 1, blue),
		batchOp(fill, 130, 20, 80, 50, 0, 0, 0.5, green),
		batchOp(fill, 140, 30, 80, 50, 10, 0, 0.5, blue),
	}

	// Four different circular radii (chat bubble) and an elliptical corner
	// that only the legacy painter takes, between two batched fills.
	bubble := batchOp(fill, 20, 90, 100, 40, 0, 0, 1, green)
	bubble.RadiusTopLeft, bubble.RadiusTopRight = 16/pxPerPt, 16/pxPerPt
	bubble.RadiusBottomRight, bubble.RadiusBottomLeft = 16/pxPerPt, 2/pxPerPt
	ellipse := batchOp(fill, 130, 90, 80, 40, 20, 0, 1, red)
	ellipse.RadiusY = 8 / pxPerPt
	mixed = append(mixed, bubble, ellipse, batchOp(fill, 150, 100, 40, 20, 4, 0, 0.6, blue))

	// Masked sharp sides, lines and a sharp border.
	masked := batchOp(stroke, 20, 145, 90, 40, 0, 3, 1, blue)
	masked.StrokeMask = strokeMaskBottom | strokeMaskLeft
	vline := batchOp(line, 125, 145, 0, 40, 0, 1, 1, red)
	hline := batchOp(line, 130, 150, 80, 0, 0, 2, 1, green)
	mixed = append(mixed, masked, vline, hline, batchOp(stroke, 135, 160, 70, 25, 0, 1, 1, red))

	rotate := func(op layout.DisplayOp, degrees, scale float64) layout.DisplayOp {
		cx, cy := op.X+op.W/2, op.Y+op.H/2
		if scale == 0 {
			scale = 1
		}
		sin, cos := math.Sincos(degrees * math.Pi / 180)
		m := layout.Matrix2D{A: scale * cos, B: scale * sin, C: -scale * sin, D: scale * cos}
		op.SetXform(layout.BakeOrigin(m, cx, cy))

		return op
	}
	moved := []layout.DisplayOp{
		batchOp(fill, 0, 0, 240, 200, 0, 0, 1, [3]float64{0.1, 0.1, 0.15}),
		rotate(batchOp(fill, 30, 30, 80, 50, 10, 0, 1, red), 25, 1),
		rotate(batchOp(stroke, 30, 110, 80, 50, 10, 3, 1, blue), -18, 1),
		rotate(batchOp(fill, 140, 40, 70, 30, 15, 0, 1, green), 0, 1.4),
		rotate(batchOp(fill, 140, 120, 60, 40, 0, 0, 0.7, blue), 45, 0.8),
	}

	return map[string]*layout.Display{"mixed": batchDisplay(mixed), "transformed": batchDisplay(moved)}
}

// drawBatchDisplay paints display with the batcher on or off.
func drawBatchDisplay(display *layout.Display, batched bool, rect *image.Rectangle) (*ebiten.Image, BatchStats) {
	var renderer Renderer
	defer renderer.Close()
	renderer.SetBatching(batched)

	dst := newParityImage(batchDisplayW, batchDisplayH)
	if rect != nil {
		renderer.DrawRect(dst, display, *rect, 0, 0)
	} else {
		renderer.Draw(dst, display, 0, 0)
	}

	return dst, renderer.BatchStats()
}

// checkBatchedDisplays compares whole displays painted with and without the
// batcher, whole frame and clipped to a dirty rect.
func checkBatchedDisplays() error {
	clip := image.Rect(60, 40, 190, 150)

	for name, display := range batchScenarios() {
		slack, edges := batchParitySlack, 1500
		if name == "transformed" {
			// The legacy path blits a linear-filtered raster; the batch
			// evaluates the SDF, so rotated edges differ by a few levels.
			slack, edges = 2*batchParitySlack, 4000
		}

		for _, rect := range []*image.Rectangle{nil, &clip} {
			legacy, _ := drawBatchDisplay(display, false, rect)
			batched, stats := drawBatchDisplay(display, true, rect)

			label := name
			if rect != nil {
				label += " clipped"
			}
			err := compareImages(label, legacy, batched, slack, edges)
			legacy.Deallocate()
			batched.Deallocate()
			if err != nil {
				return err
			}
			if stats.BatchedQuads == 0 {
				return fmt.Errorf("%s: nothing went through the batcher: %+v", label, stats)
			}
			// The mixed scenario has one elliptical fill between batched
			// ops, so it needs one extra flush; the rest share a batch.
			if name == "mixed" && rect == nil && (stats.FallbackOps != 1 || stats.BatchFlushes > 3) {
				return fmt.Errorf("%s: want 1 fallback and at most 3 flushes, got %+v", label, stats)
			}
			if name == "transformed" && stats.FallbackOps != 0 {
				return fmt.Errorf("%s: transformed ops fell back: %+v", label, stats)
			}
		}
	}

	return nil
}
