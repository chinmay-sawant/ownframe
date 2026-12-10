package page

import (
	"context"

	"github.com/chinmay-sawant/ownframe/internal/motion"
)

// SetElementOverrides lays the element id out again with the given layout
// property values applied on top of its cascade, through the engine's
// one-element relayout, the path a CSS width or height animation takes. Two
// calls for two elements of one container cannot both hold: use
// SetElementsOverrides.
// Siblings reflow around the new size. It is for steppers such as spring motion
// that move layout properties every frame.
//
// The engine applies overrides to the cascade each call and does not keep them
// between calls, so a caller that animates several properties of one element
// passes all of them every time, or the ones it leaves out go back to their
// declared values.
//
// It reports false, with no error, when the call could not apply yet: there is
// no display, or the page has not turned on the retained layout state a patch
// needs. The first such call turns the state on and owes one redraw, which the
// tick pays, so the caller tries again on the next frame. An engine failure
// returns the error and keeps the display the page already draws.
func (p *Page) SetElementOverrides(ctx context.Context, id string, overrides []motion.LayoutOverride) (bool, error) {
	if id == "" || len(overrides) == 0 || p.draw.Display == nil || p.cache == nil {
		return false, nil
	}
	if !p.retainState || p.restampRedraw {
		p.retainState = true
		p.restampRedraw = true

		return false, nil
	}
	if err := applyLayoutRequest(p, ctx, motion.LayoutRequest{ElementID: id, Overrides: overrides}); err != nil {
		return false, err
	}

	return true, nil
}

// SetElementsOverrides is SetElementOverrides for several elements in one
// engine pass. Every request's overrides are applied to the cascade together and
// each containing block is placed once, so elements that share a block (sprung
// siblings) all keep their size, which a call per element cannot do: the engine
// keeps no override between calls.
//
// Like SetElementOverrides, a request must carry every layout property its
// element is driving, and the batch must carry every element whose size is
// still held, or the ones left out go back to their declared values.
//
// It reports false, with no error, when the call could not apply yet. On an
// engine failure it returns the error; the applied result is true when the page
// nevertheless adopted a display, which happens when the engine had patched
// some blocks before one failed. The caller then treats its sizes as unknown
// and sends them again.
func (p *Page) SetElementsOverrides(ctx context.Context, requests []motion.LayoutRequest) (bool, error) {
	if len(requests) == 0 || p.draw.Display == nil || p.cache == nil {
		return false, nil
	}
	if !p.retainState || p.restampRedraw {
		p.retainState = true
		p.restampRedraw = true

		return false, nil
	}

	return applyLayoutRequests(p, ctx, requests)
}
