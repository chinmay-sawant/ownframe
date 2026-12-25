package textrun_test

import (
	"math"
	"testing"

	"github.com/chinmay-sawant/ownframe/internal/textrun"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Caret and selection math shape with these faces, so they must advance like
// layout does at fractional sizes too.
func TestFaceAdvancesAtFractionalSizes(t *testing.T) {
	op := *textOp(t, `<body><p style="font-family:monospace">@@@@@@@@@@@@@</p></body>`)

	for _, px := range []float64{7.5, 8.5, 9, 9.5, 10.5, 12} {
		op.Size = px
		width, _ := text.Measure("@@@@@@@@@@@@@", textrun.FaceFor(&op, 1), 0)
		// Liberation Mono advances 1229 units of 2048.
		if want := 13 * px * 1229 / 2048; math.Abs(width-want) > 0.2 {
			t.Errorf("%vpx: face advances %.2f, layout %.2f", px, width, want)
		}
	}
}
