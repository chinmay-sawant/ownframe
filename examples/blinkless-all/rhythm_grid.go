package main

import (
	"fmt"
	"math"
	"strings"
)

// This file draws line-grid, line-snap and box-snap. The engine exports them
// and lays every line and block where it always did, so the host runs the
// snapping of CSS Line Grid over the sample's blocks and draws the lines before
// and after, on the grid they snap to.
//
// The model is the demo's own and deliberately small:
//   - a grid line is one line box of the pitch G; its text-over edge and
//     text-under edge are at multiples of G from the top of the element that
//     made the grid, and its baseline sits gridBase of the way down;
//   - line-snap moves each line box down until its baseline (baseline) or its
//     centre (contain) fits the grid, and the next lines stack from there;
//   - box-snap moves a block down until the edge or baseline it names fits.
//
// Inheritance follows the spec: line-snap and box-snap inherit, line-grid does
// not. The readout still lists what the engine exported on the children.

const (
	gridBase   = 0.7 // where a baseline sits in a line box, as a fraction of its height
	gridLaneW  = 150.0
	gridNatX   = 40.0
	gridOutX   = 210.0
	gridTop    = 22.0
	gridPicW   = 372.0
	gridKidInd = 12.0
	gridEps    = 1e-6
)

// gridBlock is a block of the sample: its lines, then its child blocks.
type gridBlock struct {
	Name  string // id suffix
	Lines int
	LH    float64 // line-height of its lines, px
	Style string  // authored declarations: line-grid, line-snap, box-snap
	Kids  []gridBlock
}

func gridUp(v, origin, pitch float64) float64 {
	return origin + math.Ceil((v-origin)/pitch-gridEps)*pitch
}

// gridSettings are the three properties of a block after inheritance.
type gridSettings struct {
	Grid     string // create or match-parent
	LineSnap string
	BoxSnap  string
}

func gridOwn(style, prop string) bool {
	return strings.HasPrefix(style, prop+":") || strings.Contains(";"+style, ";"+prop+":")
}

// gridResolve is a block's settings from its authored style, the settings of its
// parent, and the values the engine exported for it (a declaration the engine
// refused is not exported, and so counts as not written).
func gridResolve(b gridBlock, parent gridSettings, exported map[string]string) gridSettings {
	s := gridSettings{Grid: "match-parent", LineSnap: parent.LineSnap, BoxSnap: parent.BoxSnap}

	if gridOwn(b.Style, "line-grid") && exported["line-grid"] == "create" {
		s.Grid = "create"
	}

	if gridOwn(b.Style, "line-snap") {
		s.LineSnap = exported["line-snap"]
	}

	if gridOwn(b.Style, "box-snap") {
		s.BoxSnap = exported["box-snap"]
	}

	if s.LineSnap == "" {
		s.LineSnap = "none"
	}

	if s.BoxSnap == "" {
		s.BoxSnap = "none"
	}

	return s
}

// gridLine is one placed line box.
type gridLine struct {
	Path  string
	Y, H  float64
	Moved float64
	Depth int
	Tone  int // the block it belongs to, for its colour
}

// gridBox is one placed block.
type gridBox struct {
	Path  string
	Y, H  float64
	Moved float64
	Depth int
	Tone  int
	Set   gridSettings
}

// gridPlan is a whole sample placed.
type gridPlan struct {
	Lines  []gridLine
	Boxes  []gridBox
	Grids  []gridRegion
	Bottom float64
}

// gridRegion is the extent of one line grid.
type gridRegion struct {
	Owner  string
	Pitch  float64
	Origin float64
	From   float64
	To     float64
}

// gridSpec carries what placing needs from the engine.
type gridSpec struct {
	exported func(path string) map[string]string
	snap     bool // apply line-snap and box-snap; false is the layout as the engine does it
}

// gridPlace lays blocks out from y inside a grid of the given pitch and origin.
func gridPlace(sp gridSpec, blocks []gridBlock, path string, y float64, depth int, parent gridSettings, pitch, origin float64, plan *gridPlan) float64 {
	for _, b := range blocks {
		p := path + b.Name
		set := gridResolve(b, parent, sp.exported(p))

		gp, go0 := pitch, origin

		natural := b.height()
		top := y

		// box-snap moves the block before its lines are placed.
		if sp.snap {
			top = gridBoxShift(set.BoxSnap, y, natural, b, pitch, origin)
		}

		if set.Grid == "create" && sp.snap {
			gp, go0 = b.LH, top
		}

		bi := len(plan.Boxes)
		plan.Boxes = append(plan.Boxes, gridBox{Path: p, Y: top, Moved: top - y, Depth: depth, Tone: bi, Set: set})

		if set.Grid == "create" && sp.snap {
			plan.Grids = append(plan.Grids, gridRegion{Owner: p, Pitch: gp, Origin: go0, From: top})
		}

		cur := top

		for i := 0; i < b.Lines; i++ {
			ly := cur

			if sp.snap {
				ly = gridLineShift(set.LineSnap, cur, b.LH, gp, go0)
			}

			plan.Lines = append(plan.Lines, gridLine{Path: fmt.Sprintf("%s-l%d", p, i), Y: ly, H: b.LH, Moved: ly - cur, Depth: depth, Tone: bi})
			cur = ly + b.LH
		}

		cur = gridPlace(sp, b.Kids, p+"-", cur, depth+1, set, gp, go0, plan)
		plan.Boxes[bi].H = cur - top

		if set.Grid == "create" && sp.snap {
			plan.Grids[len(plan.Grids)-1].To = cur
		}

		y = cur
	}

	return y
}

func (b gridBlock) height() float64 {
	h := float64(b.Lines) * b.LH
	for _, k := range b.Kids {
		h += k.height()
	}

	return h
}

// gridLineShift is where a line box that would start at y goes.
func gridLineShift(snap string, y, lh, pitch, origin float64) float64 {
	switch snap {
	case "baseline":
		base := origin + gridBase*pitch

		return y + (gridUp(y+gridBase*lh, base, pitch) - (y + gridBase*lh))
	case "contain":
		m := math.Max(math.Ceil(lh/pitch-gridEps), 1)

		return gridUp(y-(m*pitch-lh)/2, origin, pitch) + (m*pitch-lh)/2
	}

	return y
}

// gridBoxShift is where a block that would start at y, with n lines of its own,
// goes.
func gridBoxShift(snap string, y, h float64, b gridBlock, pitch, origin float64) float64 {
	switch snap {
	case "block-start":
		return gridUp(y, origin, pitch)
	case "block-end":
		return gridUp(y+h, origin, pitch) - h
	case "center":
		m := math.Max(math.Ceil(h/pitch-gridEps), 1)

		return gridUp(y-(m*pitch-h)/2, origin, pitch) + (m*pitch-h)/2
	case "baseline":
		first := gridBase * b.LH

		return gridUp(y+first, origin+gridBase*pitch, pitch) - first
	case "last-baseline":
		last := gridBase * b.LH
		if b.Lines > 0 {
			last += float64(b.Lines-1) * b.LH
		}

		return gridUp(y+last, origin+gridBase*pitch, pitch) - last
	}

	return y
}

// gridPalette gives every nesting depth its colour.
//
//nolint:gochecknoglobals // read-only colours
var gridPalette = []string{"#93c5fd", "#fcd34d", "#f9a8d4", "#a7f3d0"}

func gridColor(depth int) string { return gridPalette[depth%len(gridPalette)] }

// gridSample is the sample of a grid case: one element that makes or matches a
// line grid, with the blocks of the case inside it.
func gridSample(c exCase) string {
	var kids strings.Builder

	for _, b := range c.Blocks {
		gridHTML(&kids, b, c.ID+"-")
	}

	return fmt.Sprintf(`<div id="%s" style="%s;line-height:%gpx;font-size:10px;background:#f8fafc">%s</div>`,
		c.ID, c.Style, c.num("pitch", 30), kids.String())
}

func gridHTML(w *strings.Builder, b gridBlock, prefix string) {
	id := prefix + b.Name
	style := b.Style

	if style != "" {
		style += ";"
	}

	fmt.Fprintf(w, `<div id="%s" style="%sline-height:%gpx;background:%s">`, id, style, b.LH, "#ffffff")

	lines := make([]string, b.Lines)
	for i := range lines {
		lines[i] = fmt.Sprintf("line %d", i+1)
	}

	w.WriteString(strings.Join(lines, "<br>"))

	for _, k := range b.Kids {
		gridHTML(w, k, id+"-")
	}

	w.WriteString(`</div>`)
}

// gridCard draws a case: the sample's blocks as the engine lays them out, and
// after snapping, on their grids.
func gridCard(c exCase, m navModel) string {
	pitch := c.num("pitch", 30)

	exported := func(path string) map[string]string {
		id := c.ID
		if path != "" {
			id += "-" + path
		}

		if i := m.ByID(id); i >= 0 {
			return m.Items[i].Declared
		}

		return nil
	}

	root := gridResolve(gridBlock{Style: c.Style}, gridSettings{}, exported(""))

	var nat, snapped gridPlan

	bottomNat := gridPlace(gridSpec{exported: exported, snap: false}, c.Blocks, "", 0, 0, root, pitch, 0, &nat)
	bottomSnap := gridPlace(gridSpec{exported: exported, snap: true}, c.Blocks, "", 0, 0, root, pitch, 0, &snapped)

	reach := math.Max(bottomNat, bottomSnap) + pitch

	var b strings.Builder

	b.WriteString(exText(gridNatX, 2, gridLaneW, "", "as laid out"))
	b.WriteString(exText(gridOutX, 2, gridLaneW, "", "after snapping"))

	rootRegion := gridRegion{Owner: "root", Pitch: pitch, From: 0, To: reach}
	b.WriteString(gridLane(c.ID, "n", gridNatX, nat, []gridRegion{rootRegion}))
	b.WriteString(gridLane(c.ID, "s", gridOutX, snapped, append([]gridRegion{rootRegion}, snapped.Grids...)))

	moved, total := 0, 0.0

	for _, l := range snapped.Lines {
		if l.Moved > gridEps {
			moved++
			total += l.Moved
		}
	}

	boxes := 0

	for _, bx := range snapped.Boxes {
		if bx.Moved > gridEps {
			boxes++
		}
	}

	pic := exPic(c.ID+"-pic", gridPicW, gridTop+reach+8, b.String())
	sum := exVal(c.ID+"-sum", "grid %.0fpx; %d of %d lines and %d of %d blocks moved down; lines %.0fpx in all; %.0fpx -> %.0fpx tall",
		pitch, moved, len(snapped.Lines), boxes, len(snapped.Boxes), total, bottomNat, bottomSnap)

	return `<div>` + pic + sum + `</div>`
}

// gridLane draws the grid lines of its regions and the blocks and lines of a plan.
func gridLane(id, lane string, x float64, plan gridPlan, regions []gridRegion) string {
	var b strings.Builder

	for ri, r := range regions {
		col := gridColor(ri)
		over := fmt.Sprintf("%s-%s-grid%d", id, lane, ri)

		for k := 0; r.Origin+float64(k)*r.Pitch <= r.To+gridEps; k++ {
			y := gridTop + r.Origin + float64(k)*r.Pitch
			b.WriteString(exHLine(fmt.Sprintf("%s-over%d", over, k), x-6, y, gridLaneW+12, col))
			b.WriteString(exAbs(fmt.Sprintf("%s-base%d", over, k), x-6, gridTop+r.Origin+float64(k)*r.Pitch+gridBase*r.Pitch, gridLaneW+12, 1,
				"border-top:1px dashed "+col, ""))
		}
	}

	for _, bx := range plan.Boxes {
		ind := float64(bx.Depth) * gridKidInd
		b.WriteString(exAbs(fmt.Sprintf("%s-%s-box-%s", id, lane, bx.Path), x+ind-2, gridTop+bx.Y, gridLaneW-ind+4, bx.H,
			"border:1px solid "+gridColor(bx.Tone)+";border-radius:2px", ""))
	}

	for _, l := range plan.Lines {
		ind := float64(l.Depth) * gridKidInd
		col := gridColor(l.Tone)

		b.WriteString(exAbs(fmt.Sprintf("%s-%s-line-%s", id, lane, l.Path), x+ind+2, gridTop+l.Y+1, gridLaneW-ind-4, l.H-2, "background:"+col+";opacity:0.85", ""))
		b.WriteString(exAbs("", x+ind+2, gridTop+l.Y+gridBase*l.H, gridLaneW-ind-4, 2, "background:#1e293b", ""))

		if l.Moved > gridEps {
			b.WriteString(exAbs(fmt.Sprintf("%s-%s-moved-%s", id, lane, l.Path), x+ind-3, gridTop+l.Y-l.Moved, 3, l.Moved, "background:#f97316", ""))
		}
	}

	return b.String()
}
