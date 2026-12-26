package page

import "slices"

// cleanList is the committed display's operations as layout produced them,
// before the field painter scrolled them and appended the caret and grips.
// A subtree patch splices into these and paints the result again; splicing
// into the painted operations would carry the old caret and scroll along.
type cleanList struct {
	of   *Display // the display these belong to
	ops  *Display // of, with its own unpainted Ops and Order
	seen uint64   // p.generation once of was committed
}

// paintOverlays keeps the clean operations when d has anything to paint over
// them, then paints. The caller commits d next, which bumps the generation.
func paintOverlays(p *Page, d *Display) {
	p.clean = cleanList{}
	if p.retainState && hasOverlays(p, d) {
		clone := *d
		clone.Ops = slices.Clone(d.Ops)
		clone.Order = slices.Clone(d.Order)
		p.clean = cleanList{of: d, ops: &clone, seen: p.generation + 1}
	}
	paintCaret(p, d)
	paintGrips(p, d)
}

// keepClean carries the clean operations over a commit of the same display.
func keepClean(p *Page, d *Display) {
	if p.clean.of == d && p.clean.seen == p.generation {
		p.clean.seen++
	}
}

func hasOverlays(p *Page, d *Display) bool {
	if fs := formState(p); fs != nil && len(fs.ByID) > 0 {
		return true
	}
	for _, b := range d.Boxes {
		if h, v := resizableAxes(b); h || v {
			return true
		}
	}
	return false
}

// spliceBase returns the display a subtree patch may splice into. ok is false
// when the committed operations are painted and no clean copy of them is
// current, for example after PatchElements committed in between.
func spliceBase(p *Page) (*Display, bool) {
	d := p.draw.Display
	if d == nil {
		return nil, false
	}
	if p.clean.of == d && p.clean.seen == p.generation {
		return p.clean.ops, true
	}
	if hasOverlays(p, d) {
		return nil, false
	}
	return d, true
}
