package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// This file draws flex-line-count. The engine lays it out: a flex container
// with flex-line-count:N keeps at most N lines. Every case puts the capped
// container and an uncapped control of the same items one under the other, and
// the card redraws the measured items of both as a small map, coloured by line,
// so the number of lines and the height can be read at a glance.

const (
	flexScale = 0.55
	flexMapX  = 8.0
	flexMapW  = 190.0
	flexPicW  = 330.0
)

// flexSpec is one example: the container's style, and the items.
type flexSpec struct {
	Items  []flexItem
	Cap    string // value of flex-line-count written on the capped container
	Common string // style both containers share
}

type flexItem struct{ W, H float64 }

// flexItems is n items of one size.
func flexItems(n int, w, h float64) []flexItem {
	out := make([]flexItem, n)
	for i := range out {
		out[i] = flexItem{w, h}
	}

	return out
}

func flexContainer(id, style string, items []flexItem) string {
	var b strings.Builder

	for i, it := range items {
		fmt.Fprintf(&b, `<div id="%s-i%d" style="width:%gpx;height:%gpx;background:#93c5fd;border:1px solid #2563eb;box-sizing:border-box;font-size:9px">%d</div>`, id, i, it.W, it.H, i+1)
	}

	return fmt.Sprintf(`<div id="%s" style="%s">%s</div>`, id, style, b.String())
}

func flexSample(c exCase) string {
	sp := c.flex()
	capped := sp.Common
	if sp.Cap != "" {
		capped += ";flex-line-count:" + sp.Cap
	}

	return `<div class="ex-lbl">capped</div>` + flexContainer(c.ID+"-cap", "display:flex;flex-wrap:wrap;border:1px solid #2563eb;"+capped, sp.Items) +
		`<div class="ex-lbl">control, no flex-line-count</div>` + flexContainer(c.ID+"-ctl", "display:flex;flex-wrap:wrap;border:1px solid #94a3b8;"+sp.Common, sp.Items)
}

// flexLines groups the items of a measured container into lines: by their top for
// a row container and by their left for a column one.
func flexLines(m navModel, id string, n int, column bool) (lines [][]int, h float64) {
	if i := m.ByID(id); i >= 0 {
		h = m.Items[i].H
	}

	keys := map[int][]int{}

	for k := 0; k < n; k++ {
		i := m.ByID(fmt.Sprintf("%s-i%d", id, k))
		if i < 0 {
			continue
		}

		key := int(math.Round(m.Items[i].Y))
		if column {
			key = int(math.Round(m.Items[i].X))
		}

		keys[key] = append(keys[key], k)
	}

	order := make([]int, 0, len(keys))
	for k := range keys {
		order = append(order, k)
	}

	sort.Ints(order)

	for _, k := range order {
		lines = append(lines, keys[k])
	}

	return lines, h
}

//nolint:gochecknoglobals // read-only colours of the lines
var flexLineColors = []string{"#93c5fd", "#fcd34d", "#f9a8d4", "#86efac", "#c4b5fd", "#fdba74", "#67e8f9"}

func flexMap(m navModel, c exCase, id, title string, y0 float64, n int, column bool) (string, float64, int, float64) {
	ci := m.ByID(id)
	if ci < 0 {
		return "", 0, 0, 0
	}

	box := m.Items[ci]
	lines, h := flexLines(m, id, n, column)

	var b strings.Builder

	b.WriteString(exText(flexMapX, y0, flexMapW, "", title))
	top := y0 + 14
	b.WriteString(exAbs(id+"-map", flexMapX, top, math.Min(box.W, 360)*flexScale, h*flexScale, "border:1px solid #64748b", ""))

	for li, ln := range lines {
		for _, k := range ln {
			ii := m.ByID(fmt.Sprintf("%s-i%d", id, k))
			it := m.Items[ii]
			b.WriteString(exAbs(fmt.Sprintf("%s-map-i%d", id, k), flexMapX+(it.X-box.X)*flexScale, top+(it.Y-box.Y)*flexScale,
				it.W*flexScale, it.H*flexScale, "background:"+flexLineColors[li%len(flexLineColors)]+";border:1px solid #1e3a8a", ""))
		}
	}

	return b.String(), top + h*flexScale + 6, len(lines), h
}

func flexCard(c exCase, m navModel) string {
	sp := c.flex()
	column := strings.Contains(sp.Common, "flex-direction:column")

	capMap, y1, capLines, capH := flexMap(m, c, c.ID+"-cap", "capped: "+flexCapText(sp), 2, len(sp.Items), column)
	ctlMap, y2, ctlLines, ctlH := flexMap(m, c, c.ID+"-ctl", "control: no flex-line-count", y1, len(sp.Items), column)

	pic := exPic(c.ID+"-pic", flexPicW, y2, capMap+ctlMap)
	sum := exVal(c.ID+"-sum", "control %d lines, %.0fpx; capped %d lines, %.0fpx; items in the last line %d",
		ctlLines, ctlH, capLines, capH, flexLast(m, c.ID+"-cap", len(sp.Items), column))

	return `<div>` + pic + sum + `</div>`
}

func flexCapText(sp flexSpec) string {
	if sp.Cap == "" {
		return "no cap"
	}

	return "flex-line-count:" + sp.Cap
}

func flexLast(m navModel, id string, n int, column bool) int {
	lines, _ := flexLines(m, id, n, column)
	if len(lines) == 0 {
		return 0
	}

	return len(lines[len(lines)-1])
}

func (c exCase) flex() flexSpec {
	return flexSpec{Items: c.Items, Cap: c.str("cap", ""), Common: c.str("common", "width:180px")}
}

func fc(id, title, capv, common string, items []flexItem) exCase {
	return exCase{ID: id, Title: title, Str: exS("cap", capv, "common", common), Items: items}
}

// flexCases are the examples of flex-line-count.
func flexCases() []exCase {
	seven := flexItems(7, 80, 20)

	return []exCase{
		fc("fl-0", "control: no flex-line-count, 7 items of 80px in 180px", "", "width:180px", seven),
		fc("fl-1", "flex-line-count:1", "1", "width:180px", seven),
		fc("fl-2", "flex-line-count:2", "2", "width:180px", seven),
		fc("fl-3", "flex-line-count:3", "3", "width:180px", seven),
		fc("fl-4", "flex-line-count:4  (as many as the items need)", "4", "width:180px", seven),
		fc("fl-5", "flex-line-count:10  (more than the items need)", "10", "width:180px", seven),
		fc("fl-6", "flex-line-count:2, 7 items of 50px in 120px", "2", "width:120px", flexItems(7, 50, 30)),
		fc("fl-7", "flex-line-count:2 with a 6px gap", "2", "width:180px;gap:6px", seven),
		fc("fl-8", "flex-line-count:2, items of different widths", "2", "width:200px", []flexItem{{40, 20}, {100, 20}, {60, 20}, {90, 20}, {30, 20}, {80, 20}, {70, 20}, {50, 20}}),
		fc("fl-9", "flex-line-count:2, items of different heights", "2", "width:180px", []flexItem{{80, 20}, {80, 40}, {80, 20}, {80, 30}, {80, 20}, {80, 50}, {80, 20}}),
		fc("fl-10", "flex-line-count:2 in a column container (lines are columns)", "2", "height:100px;flex-direction:column;width:180px", flexItems(7, 50, 30)),
		fc("fl-11", "flex-line-count:2, flex-direction:row-reverse", "2", "width:180px;flex-direction:row-reverse", seven),
		fc("fl-12", "flex-line-count:2, flex-wrap:wrap-reverse", "2", "width:180px;flex-wrap:wrap-reverse", seven),
		fc("fl-13", "flex-line-count:2 with justify-content:space-between", "2", "width:180px;justify-content:space-between", seven),
		fc("fl-14", "flex-line-count:2, three items (fewer than two lines need)", "2", "width:180px", flexItems(3, 80, 20)),
		fc("fl-15", "flex-line-count:0  (not a value: dropped, no cap)", "0", "width:180px", seven),
	}
}
