package page

import (
	"context"
	"strconv"

	"github.com/chinmay-sawant/ownframe/internal/motion"
)

// SetElementWidth lays the element id out again at a width of px CSS pixels
// through the engine's one-element relayout, the path a CSS width animation
// takes. Siblings reflow around the new width. It is for steppers such as
// spring motion that move a layout property every frame.
//
// It reports false, with no error, when the call could not apply yet: there is
// no display, or the page has not turned on the retained layout state a patch
// needs. The first such call turns the state on and owes one redraw, which the
// tick pays, so the caller tries again on the next frame. An engine failure
// returns the error and keeps the display the page already draws.
func (p *Page) SetElementWidth(ctx context.Context, id string, px float64) (bool, error) {
	if id == "" || p.draw.Display == nil || p.cache == nil {
		return false, nil
	}
	if !p.retainState || p.restampRedraw {
		p.retainState = true
		p.restampRedraw = true

		return false, nil
	}
	request := motion.LayoutRequest{
		ElementID: id,
		Overrides: []motion.LayoutOverride{{
			Property: "width",
			Value:    strconv.FormatFloat(max(px, 0), 'f', 3, 64) + "px",
		}},
	}
	if err := applyLayoutRequest(p, ctx, request); err != nil {
		return false, err
	}

	return true, nil
}
