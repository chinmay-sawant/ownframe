package window

import (
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
)

func TestParseTouchAction(t *testing.T) {
	t.Parallel()

	cases := map[string]touchAllowed{
		"":                  touchAll(),
		"auto":              touchAll(),
		"manipulation":      touchAll(),
		"none":              {},
		"pan-x":             {panX: true},
		"pan-y pinch-zoom":  {panY: true, pinch: true},
		"pan-left pan-down": {panX: true, panY: true},
		"pinch-zoom":        {pinch: true},
	}

	for in, want := range cases {
		if got := parseTouchAction(in); got != want {
			t.Errorf("%q = %+v, want %+v", in, got, want)
		}
	}
}

func TestTouchActionAtIntersectsAncestors(t *testing.T) {
	t.Parallel()

	boxes := []layout.Box{
		{X: 0, Y: 0, W: 100, H: 100, ParentIndex: -1, Declared: map[string]string{"touch-action": "pan-y"}},
		{X: 10, Y: 10, W: 50, H: 50, ParentIndex: 0},
		{X: 20, Y: 20, W: 10, H: 10, ParentIndex: 1, Declared: map[string]string{"touch-action": "pan-x pan-y"}},
	}

	if got := touchActionAt(boxes, 90, 90); got != (touchAllowed{panY: true}) {
		t.Errorf("outer = %+v", got)
	}

	if got := touchActionAt(boxes, 25, 25); got != (touchAllowed{panY: true}) {
		t.Errorf("inner box cannot widen what its parent forbids, got %+v", got)
	}

	if got := touchActionAt(nil, 1, 1); got != touchAll() {
		t.Errorf("no boxes = %+v", got)
	}
}
