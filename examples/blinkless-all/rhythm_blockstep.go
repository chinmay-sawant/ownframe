package main

import (
	"fmt"
	"math"
	"strings"
)

// This file draws block-step-size, block-step-insert, block-step-align,
// block-step-round and the block-step shorthand. The engine exports the four
// longhands (the shorthand already expanded) but leaves the block as tall as it
// was, so the host works out the rounded size from the exported values and the
// measured height, and draws the box before and after.
//
// The rules are those of CSS Rhythmic Sizing: the box's outer height, which is
// its border box plus its margins, goes to a multiple of the step by the round
// mode (up, down, or the nearest, a tie going up). The extra space, or the
// space taken away when it is negative, goes before the box, after it or half
// on each side by block-step-align, and is margin, padding or extra content
// height by block-step-insert.

const (
	bsLaneW   = 130.0
	bsNatX    = 34.0
	bsOutX    = 190.0
	bsTop     = 24.0
	bsPicW    = 330.0
	bsPad     = 4.0 // padding of a sample, top and bottom
	bsBorder  = 1.0
	bsLineH   = 16.0
	bsColMar  = "#fdba74"
	bsColBox  = "#86efac"
	bsColCont = "#dcfce7"
	bsColAdd  = "#f97316"
	bsColCut  = "#dc2626"
)

// bsValues are the four longhands as the engine exported them, with their
// initial values for what it did not export.
type bsValues struct {
	Size    float64 // 0 for none
	Insert  string
	Align   string // auto is resolved to center
	Round   string
	Invalid bool // a size was written that the engine did not keep
}

func bsRead(d map[string]string) bsValues {
	v := bsValues{Insert: "margin-box", Align: "center", Round: "up"}

	if px, ok := exLen(d["block-step-size"], 12); ok && d["block-step-size"] != "none" {
		v.Size = px
	}

	if s := d["block-step-insert"]; s != "" {
		v.Insert = s
	}

	if s := d["block-step-align"]; s != "" && s != "auto" {
		v.Align = s
	}

	if s := d["block-step-round"]; s != "" {
		v.Round = s
	}

	return v
}

// bsRound is the outer height after the step is applied.
func bsRound(outer, step float64, mode string) float64 {
	if step <= 0 {
		return outer
	}

	const eps = 1e-6

	r := outer / step
	lo, hi := math.Floor(r+eps)*step, math.Ceil(r-eps)*step

	switch mode {
	case "down":
		return lo
	case "nearest":
		if outer-lo < hi-outer-eps {
			return lo
		}

		return hi
	}

	return hi
}

// bsSplit is how much of the extra space goes before and after the box.
func bsSplit(extra float64, align string) (before, after float64) {
	switch align {
	case "start":
		return 0, extra // start: the extra space is on the end side
	case "end":
		return extra, 0 // end: the extra space is on the start side
	}

	return extra / 2, extra / 2
}

// bsGeom is the boxes of a block after the step: positions relative to the top
// of its outer box.
type bsGeom struct {
	Outer, Target, Extra, Before, After float64
	BoxTop, BoxH                        float64 // border box
	ContTop, ContH                      float64 // content box
	MarTop, MarBot                      float64 // margins after the step
}

// bsLayoutOf works out the stepped block of a sample whose border box is h tall
// with margins mt and mb and padding pad.
func bsLayoutOf(v bsValues, h, mt, mb, pad float64) bsGeom {
	g := bsGeom{Outer: mt + h + mb}
	g.Target = bsRound(g.Outer, v.Size, v.Round)
	g.Extra = g.Target - g.Outer
	g.Before, g.After = bsSplit(g.Extra, v.Align)
	g.MarTop, g.MarBot = mt, mb
	g.BoxTop, g.BoxH = mt, h
	g.ContTop, g.ContH = mt+bsBorder+pad, h-2*bsBorder-2*pad

	switch v.Insert {
	case "padding-box":
		g.BoxH = h + g.Extra
		g.ContTop = mt + bsBorder + pad + g.Before
	case "content-box":
		// The content area grows by the whole amount, at its end, whatever the
		// align value says: it is a change of height, not of position.
		g.Before, g.After = 0, g.Extra
		g.BoxH = h + g.Extra
		g.ContH += g.Extra
	default:
		g.MarTop, g.MarBot = mt+g.Before, mb+g.After
		g.BoxTop = g.MarTop
	}

	return g
}

func bsLook(c exCase) string {
	return fmt.Sprintf("margin:%gpx 0 %gpx 0;padding:%gpx 8px;border:1px solid #16a34a;background:#f0fdf4;font-size:12px;line-height:16px;width:160px",
		c.num("mt", 6), c.num("mb", 6), bsPad)
}

func bsSample(c exCase) string {
	n := int(c.num("lines", 3))
	lines := make([]string, n)

	for i := range lines {
		lines[i] = fmt.Sprintf("line %d", i+1)
	}

	return exSource(c, bsLook(c), strings.Join(lines, "<br>"))
}

// bsCard draws a case: the grid of steps, the block as laid out, and the block
// as the step makes it.
func bsCard(c exCase, m navModel) string {
	i := m.ByID(c.ID)
	if i < 0 {
		return resLine("box %q missing", c.ID)
	}

	v := bsRead(m.Items[i].Declared)
	h := m.Items[i].H
	mt, mb := c.num("mt", 6), c.num("mb", 6)
	g := bsLayoutOf(v, h, mt, mb, bsPad)
	nat := bsLayoutOf(bsValues{Insert: "margin-box", Align: "center", Round: "up"}, h, mt, mb, bsPad)

	// A negative margin pulls the box above the top of its outer box; leave room.
	over := math.Max(0, -math.Min(g.BoxTop, 0))
	top := bsTop + over
	reach := math.Max(math.Max(g.Outer, g.Target), g.BoxTop+g.BoxH)
	picH := top + reach + 26

	var b strings.Builder

	// Step lines across both lanes.
	if v.Size > 0 {
		every := int(math.Ceil(exLabelGap / v.Size))

		for k := 0; float64(k)*v.Size <= reach+0.5; k++ {
			y := top + float64(k)*v.Size
			b.WriteString(exHLine(fmt.Sprintf("%s-step-%d", c.ID, k), bsNatX-4, y, bsOutX+bsLaneW-bsNatX+4, "#cbd5e1"))

			if k%every == 0 {
				b.WriteString(exText(0, y-6, 30, "text-align:right", fmt.Sprintf("%.0f", float64(k)*v.Size)))
			}
		}
	}

	b.WriteString(exText(bsNatX, 2, bsLaneW, "", "as laid out"))
	b.WriteString(exText(bsOutX, 2, bsLaneW, "", "after the step"))
	b.WriteString(bsLane(c.ID+"-nat", bsNatX, top, nat, bsPad, false, g.Outer))
	b.WriteString(bsLane(c.ID+"-out", bsOutX, top, g, bsPad, true, g.Target))

	// The value line goes under the picture, in the flow of the card's right column.
	pic := exPic(c.ID+"-pic", bsPicW, picH, b.String())

	return `<div>` + pic + exVal(c.ID+"-sum", "%s", bsSummary(v, g)) + `</div>`
}

// bsLane draws one outer box: a dashed frame of its outer height, the margins,
// the border box and the content box. stepped marks the lane that shows the
// extra space.
func bsLane(id string, x, top float64, g bsGeom, pad float64, stepped bool, frameH float64) string {
	var b strings.Builder

	b.WriteString(exAbs(id+"-frame", x, top, bsLaneW, frameH, "border:1px dashed #64748b", ""))

	if g.MarTop > 0 {
		b.WriteString(exAbs(id+"-mt", x+1, top, bsLaneW-2, g.MarTop, "background:"+bsColMar, ""))
	}

	botH := math.Max(g.MarBot, 0)
	b.WriteString(exAbs(id+"-mb", x+1, top+g.BoxTop+g.BoxH, bsLaneW-2, botH, "background:"+bsColMar, ""))

	b.WriteString(exAbs(id+"-box", x+8, top+g.BoxTop, bsLaneW-16, g.BoxH, "border:1px solid #16a34a;background:"+bsColBox, ""))
	b.WriteString(exAbs(id+"-content", x+8+bsBorder+8, top+g.ContTop, bsLaneW-16-2*(bsBorder+8), g.ContH, "background:"+bsColCont+";border:1px solid #4ade80", ""))

	if stepped {
		b.WriteString(bsExtraMark(id, x, top, g))
	}

	return b.String()
}

// bsExtraMark marks the added space orange and the taken space red.
func bsExtraMark(id string, x, top float64, g bsGeom) string {
	var b strings.Builder

	mark := func(name string, y, h float64) {
		if h == 0 {
			return
		}

		col := bsColAdd

		if h < 0 {
			col = bsColCut
			y, h = y+h, -h
		}

		b.WriteString(exAbs(id+"-"+name, x+bsLaneW-6, y, 5, h, "background:"+col, ""))
	}

	mark("add-before", top, g.Before)
	mark("add-after", top+g.Target-g.After, g.After)

	return b.String()
}

func bsSummary(v bsValues, g bsGeom) string {
	if v.Size <= 0 {
		return fmt.Sprintf("no step: outer %.0fpx stays", g.Outer)
	}

	where := map[string]string{"margin-box": "margin", "padding-box": "padding", "content-box": "content height"}[v.Insert]

	return fmt.Sprintf("outer %.0fpx -> %.0fpx (step %.0f, %s): %s%.0fpx, %.1fpx before and %.1fpx after, as %s",
		g.Outer, g.Target, v.Size, v.Round, map[bool]string{true: "+", false: ""}[g.Extra >= 0], g.Extra, g.Before, g.After, where)
}
