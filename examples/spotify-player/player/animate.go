package player

import (
	"github.com/chinmay-sawant/ownframe"
)

var accent = [3]float64{29.0 / 255, 185.0 / 255, 84.0 / 255}

// animate paints the seek fill, the time labels, and the credit. Audio
// position, not CSS motion: the player's clock, not a timeline. The
// equalizer and the hover motion are CSS declarations in motion.css.
func (a *App) animate() {
	d := a.page.Probe().Display()
	if d == nil {
		return
	}

	pos, dur, _ := a.clock()

	if dur > 0 {
		if seekBox, hasSeek := a.page.BoxByID("seek"); hasSeek {
			fill := accentFill(d, seekBox)
			if fill != nil {
				_, _, w, _ := ownframe.BoxUnits(d, seekBox)
				fraction := float64(pos) / float64(dur)
				if fraction < 0 {
					fraction = 0
				}

				if fraction > 1 {
					fraction = 1
				}

				oldW := fill.W
				fill.W = w * fraction
				if fill.W != oldW {
					a.page.Probe().Invalidate("seek")
				}
			}
		}

		a.animateTimes(d, pos, dur)
	}

	a.animateCredit(d)
}

// accentFill finds the seek fill by its accent colour. The stylesheet must
// not recolour that operation on hover, or the tick would stop finding it;
// motion.css keeps the seek and volume bars out of the hover surface.
func accentFill(d *ownframe.Display, box ownframe.Box) *ownframe.DisplayOp {
	if d == nil {
		return nil
	}

	x, y, w, h := ownframe.BoxUnits(d, box)
	var best *ownframe.DisplayOp

	for i := range d.Ops {
		op := &d.Ops[i]
		if op.Kind != ownframe.DisplayOpFillRect {
			continue
		}

		cx, cy := op.X+op.W/centerDiv, op.Y+op.H/centerDiv
		if !(cx >= x-0.5 && cx <= x+w+0.5 && cy >= y-0.5 && cy <= y+h+0.5) {
			continue
		}

		const tolerance = 0.02
		if !(op.Alpha > 0.5 &&
			numAbs(op.R-accent[0]) < tolerance &&
			numAbs(op.G-accent[1]) < tolerance &&
			numAbs(op.B-accent[2]) < tolerance) {
			continue
		}

		if best == nil || op.X < best.X {
			best = op
		}
	}

	return best
}

func numAbs(v float64) float64 {
	if v < 0 {
		return -v
	}

	return v
}
