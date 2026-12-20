package form

import (
	"math"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
)

func TestCaretColorOp(t *testing.T) {
	t.Parallel()

	cases := []struct {
		declared string
		changed  bool
		r, g, b  float64
	}{
		{"#ff0000", true, 1, 0, 0},
		{"#0f0", true, 0, 1, 0},
		{"blue", true, 0, 0, 1},
		{"rgb(255, 0, 0)", true, 1, 0, 0},
		{"red auto", true, 1, 0, 0},
		{"rgb(0, 0, 255) red", true, 0, 0, 1},
		{"auto", false, 0.2, 0.3, 0.4},
		{"", false, 0.2, 0.3, 0.4},
		{"notacolor", false, 0.2, 0.3, 0.4},
	}

	for _, tc := range cases {
		op := layout.DisplayOp{R: 0.2, G: 0.3, B: 0.4, Alpha: 1}
		box := layout.Box{Declared: map[string]string{"caret-color": tc.declared}}
		caretColorOp(&op, box)

		if math.Abs(op.R-tc.r) > 1e-9 || math.Abs(op.G-tc.g) > 1e-9 || math.Abs(op.B-tc.b) > 1e-9 {
			t.Errorf("%q: got %v %v %v, want %v %v %v", tc.declared, op.R, op.G, op.B, tc.r, tc.g, tc.b)
		}
	}
}
