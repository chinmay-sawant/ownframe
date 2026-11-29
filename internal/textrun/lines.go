package textrun

import (
	"sort"
	"strings"

	"github.com/chinmay-sawant/blinkless/layout"
)

// collect gathers the text runs inside box, grouped by baseline.
func collect(d *layout.Display, box layout.Box) []line {
	pt := d.PointsPerPixel
	left, right := box.X*pt, (box.X+box.W)*pt
	top, bottom := box.Y*pt, (box.Y+box.H)*pt
	owner := -1
	if box.ID != "" && len(d.OpOwners) > 0 {
		for i := range d.Boxes {
			if d.Boxes[i].ID == box.ID {
				owner = i
				break
			}
		}
	}

	var lines []line
	for i := range d.Ops {
		op := &d.Ops[i]
		if owner >= 0 && (i >= len(d.OpOwners) || !ownedBy(d, d.OpOwners[i], owner)) {
			continue
		}
		if op.Kind != layout.DisplayOpText || op.Text == "" || op.Font == nil {
			continue
		}
		// An op the field owns is the field's text wherever it was laid out:
		// a line wrapped below the box, or a run that starts past its right
		// edge, still belongs to the value and must be found, or the caret
		// would clamp to the last line that happens to fit. Geometry only
		// decides when no owner is known.
		if owner < 0 {
			if op.Y < top-1 || op.Y > bottom+1 {
				continue
			}
			if op.X+op.W < left-1 || op.X > right+1 {
				continue
			}
		}

		lines = addRun(lines, op)
	}

	// One stable pass per line: sorting only the final set matches
	// sorting after every insert, without the repeated work.
	for i := range lines {
		runs := lines[i].runs
		sort.SliceStable(runs, func(a, b int) bool {
			return runs[a].op.X < runs[b].op.X
		})
	}
	sort.SliceStable(lines, func(i, j int) bool {
		return lines[i].baseline < lines[j].baseline
	})

	return lines
}

func ownedBy(d *layout.Display, child, ancestor int) bool {
	for steps := 0; child >= 0 && child < len(d.Boxes) && steps < len(d.Boxes); steps++ {
		if child == ancestor {
			return true
		}
		child = d.Boxes[child].ParentIndex
	}
	return false
}

func addRun(lines []line, op *layout.DisplayOp) []line {
	for i := range lines {
		if lines[i].baseline < op.Y-0.6 || lines[i].baseline > op.Y+0.6 {
			continue
		}

		lines[i].runs = append(lines[i].runs, run{op: op})

		return lines
	}

	return append(lines, line{baseline: op.Y, runs: []run{{op: op}}})
}

// lineText joins the drawn text of a line's runs in reading order.
func lineText(ln line) string {
	var b strings.Builder
	for _, r := range ln.runs {
		b.WriteString(drawn(r.op))
	}

	return b.String()
}

func drawn(op *layout.DisplayOp) string {
	return layout.DisplayTransformText(op.Text, op.TextTransformValue())
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}

	return v
}
