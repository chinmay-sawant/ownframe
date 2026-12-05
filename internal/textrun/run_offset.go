package textrun

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/chinmay-sawant/blinkless/layout"
)

// runWidth measures a run in CSS pixels.
func runWidth(op *layout.DisplayOp, pxPerPt float64) float64 {
	face := faceFor(op, pxPerPt)
	if face == nil {
		return op.W * pxPerPt
	}

	w, _ := text.Measure(drawn(op), face, 0)

	return w
}

// OffsetInOp returns the rune offset nearest dxPx (in CSS pixels) from the
// start of op. Uses O(log N) binary search when letter-spacing is zero and
// falls back to proportional estimation when no font face is available.
func OffsetInOp(op *layout.DisplayOp, dxPx, pxPerPt float64) int {
	if op == nil {
		return 0
	}

	runes := []rune(drawn(op))
	n := len(runes)
	if n == 0 || dxPx <= 0 {
		return 0
	}

	face := faceFor(op, pxPerPt)
	if face == nil {
		w := op.W * pxPerPt
		if w <= 0 {
			return n
		}
		if dxPx >= w {
			return n
		}
		return int(math.Round(dxPx / w * float64(n)))
	}

	if op.LetterSpacing != 0 {
		return offsetIn(op, dxPx, pxPerPt)
	}

	// Binary search for the first prefix whose width >= dxPx.
	lo, hi := 0, n
	for lo < hi {
		mid := lo + (hi-lo)>>1
		w, _ := text.Measure(string(runes[:mid]), face, 0)
		if w < dxPx {
			lo = mid + 1
		} else {
			hi = mid
		}
	}

	if lo == 0 {
		return 0
	}

	wHi, _ := text.Measure(string(runes[:lo]), face, 0)
	wLo, _ := text.Measure(string(runes[:lo-1]), face, 0)
	if math.Abs(wLo-dxPx) <= math.Abs(wHi-dxPx) {
		return lo - 1
	}

	return lo
}

// AdvanceOp returns the CSS-pixel width of the first count runes of op.
// Falls back to proportional width when no font face is available.
func AdvanceOp(op *layout.DisplayOp, count int, pxPerPt float64) float64 {
	if op == nil || count <= 0 {
		return 0
	}

	runes := []rune(drawn(op))
	if len(runes) == 0 {
		return 0
	}

	if count >= len(runes) {
		if w, ok := advance(op, len(runes), pxPerPt); ok {
			return w
		}
		return op.W * pxPerPt
	}

	if w, ok := advance(op, count, pxPerPt); ok {
		return w
	}

	return op.W * pxPerPt * float64(count) / float64(len(runes))
}

// offsetIn returns the rune offset nearest dxPx from the run's start.
// dxPx is in CSS pixels.
func offsetIn(op *layout.DisplayOp, dxPx, pxPerPt float64) int {
	runes := []rune(drawn(op))
	if len(runes) == 0 {
		return 0
	}

	face := faceFor(op, pxPerPt)
	if face == nil {
		return len(runes)
	}

	spacing := op.LetterSpacing * pxPerPt
	best, bestDist := 0, math.Abs(dxPx)
	width := 0.0

	// Widths grow monotonically when spacing is not negative, so the scan
	// stops once past the target by more than the best gap. Skipped
	// iterations cannot beat best.
	monotonic := spacing >= 0
	for i := 1; i <= len(runes); i++ {
		if spacing != 0 {
			glyph, _ := text.Measure(string(runes[i-1]), face, 0)
			width += glyph + spacing
		} else {
			width, _ = text.Measure(string(runes[:i]), face, 0)
		}

		if d := math.Abs(width - dxPx); d < bestDist {
			best, bestDist = i, d
		} else if monotonic && width > dxPx+bestDist {
			break
		}
	}

	return best
}
