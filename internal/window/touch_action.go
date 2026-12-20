package window

import (
	"strings"

	"github.com/chinmay-sawant/blinkless/layout"
)

// touchAllowed is what CSS touch-action leaves a finger on one box: which
// axes it may pan the page along and whether two fingers may pinch-zoom.
type touchAllowed struct {
	panX, panY, pinch bool
}

func touchAll() touchAllowed { return touchAllowed{panX: true, panY: true, pinch: true} }

// parseTouchAction reads the value blinkless exports as
// Box.Declared["touch-action"]. An empty value and auto allow everything.
func parseTouchAction(value string) touchAllowed {
	value = strings.ToLower(strings.TrimSpace(value))

	switch value {
	case "", "auto", "manipulation":
		return touchAll()
	case "none":
		return touchAllowed{}
	}

	var out touchAllowed

	for _, tok := range strings.Fields(value) {
		switch tok {
		case "pan-x", "pan-left", "pan-right":
			out.panX = true
		case "pan-y", "pan-up", "pan-down":
			out.panY = true
		case "pinch-zoom":
			out.pinch = true
		}
	}

	return out
}

// touchActionAt resolves touch-action for a finger at (x, y) in content
// pixels. The property does not inherit, but a gesture is only allowed when
// the innermost box and every ancestor allow it, so the result is the
// intersection along the parent chain.
func touchActionAt(boxes []layout.Box, x, y float64) touchAllowed {
	at := -1

	for i := range boxes {
		b := &boxes[i]
		if x >= b.X && y >= b.Y && x <= b.X+b.W && y <= b.Y+b.H {
			at = i
		}
	}

	out := touchAll()

	for steps := 0; at >= 0 && at < len(boxes) && steps < len(boxes); steps++ {
		if v := boxes[at].Declared["touch-action"]; v != "" {
			a := parseTouchAction(v)
			out.panX = out.panX && a.panX
			out.panY = out.panY && a.panY
			out.pinch = out.pinch && a.pinch
		}

		at = boxes[at].ParentIndex
	}

	return out
}

// lockTouchAction fixes touch-action where the first finger goes down and
// holds it until every finger lifts, as browsers do: a drag that starts in a
// touch-action: none box keeps that rule after the finger leaves the box.
func (s *shell) lockTouchAction(now []touchPos, frameW, frameH int) {
	if len(now) == 0 {
		s.touchActOn = false

		return
	}

	if s.touchActOn {
		return
	}

	px, py := s.contentAt(now[0].x, now[0].y, frameW, frameH)
	s.touchAct = touchActionAt(s.boxes(), px, py)
	s.touchActOn = true
}

// touchActionBlocksPinch reports that two or more fingers are down and the
// locked touch-action forbids pinch-zoom.
func (s *shell) touchActionBlocksPinch(now []touchPos) bool {
	return len(now) >= pinchFingerCount && s.touchActOn && !s.touchAct.pinch
}
