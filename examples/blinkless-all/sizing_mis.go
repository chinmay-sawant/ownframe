package main

import (
	"fmt"
	"math"
	"strings"
)

// This file draws min-intrinsic-sizing. The value changes the min-content
// contribution of a box to its parent: with zero-if-scroll a scroll container
// contributes nothing, and with zero-if-extrinsic a box with a width or a
// max-width of its own does. The engine exports the value and lays the boxes out
// as before, so the host works the contributions out and sums them for a row
// (a flex container sums its items) or takes the largest for a block.

const (
	misScale = 0.55
	misPicW  = 420.0
	misLblW  = 70.0
	misRowH  = 18.0
)

// misKid is one box inside the parent.
type misKid struct {
	Name     string
	Word     float64 // min-content width of its content: the longest word
	Width    float64 // width written on it, 0 for none
	MaxWidth float64
	Overflow string // overflow written on it
	Value    string // min-intrinsic-sizing written on it
}

func (k misKid) scroll() bool {
	return k.Overflow == "auto" || k.Overflow == "scroll" || k.Overflow == "hidden"
}

func (k misKid) extrinsic() bool { return k.Width > 0 || k.MaxWidth > 0 }

func (k misKid) style() string {
	var s []string

	if k.Width > 0 {
		s = append(s, fmt.Sprintf("width:%gpx", k.Width))
	}

	if k.MaxWidth > 0 {
		s = append(s, fmt.Sprintf("max-width:%gpx", k.MaxWidth))
	}

	if k.Overflow != "" {
		s = append(s, "overflow:"+k.Overflow)
	}

	if k.Value != "" {
		s = append(s, "min-intrinsic-sizing:"+k.Value)
	}

	return strings.Join(s, ";")
}

// legacy is the min-content contribution without the property.
func (k misKid) legacy() float64 {
	switch {
	case k.Width > 0:
		return k.Width
	case k.MaxWidth > 0:
		return math.Min(k.Word, k.MaxWidth)
	}

	return k.Word
}

// contribution is the contribution after the value the engine exported.
func (k misKid) contribution(value string) float64 {
	tokens := strings.Fields(value)
	has := func(t string) bool {
		for _, x := range tokens {
			if x == t {
				return true
			}
		}

		return false
	}

	if (has("zero-if-scroll") && k.scroll()) || (has("zero-if-extrinsic") && k.extrinsic()) {
		return 0
	}

	return k.legacy()
}

func misSample(c exCase) string {
	var b strings.Builder

	for i, k := range c.Kids {
		fmt.Fprintf(&b, `<div id="%s-k%d" style="%s;background:#f3e8ff;border:1px solid #c084fc;font-size:10px">%s</div>`,
			c.ID, i, k.style(), strings.Repeat("w", int(k.Word/6)))
	}

	mode := "display:flex"
	if c.str("mode", "row") == "block" {
		mode = "display:block"
	}

	return fmt.Sprintf(`<div id="%s" style="%s;overflow:hidden;width:210px">%s</div>`, c.ID, mode, b.String())
}

func misCard(c exCase, m navModel) string {
	row := c.str("mode", "row") == "row"

	var (
		b      strings.Builder
		sum    float64
		maxC   float64
		legSum float64
		legMax float64
	)

	for i, k := range c.Kids {
		value := ""
		if j := m.ByID(fmt.Sprintf("%s-k%d", c.ID, i)); j >= 0 {
			value = m.Items[j].Declared["min-intrinsic-sizing"]
		}

		got, was := k.contribution(value), k.legacy()
		y := 4 + float64(i)*(misRowH+4)

		b.WriteString(exText(0, y+3, misLblW, "text-align:right", k.Name))
		b.WriteString(exAbs(fmt.Sprintf("%s-k%d-was", c.ID, i), misLblW+6, y, was*misScale, 6, "background:#cbd5e1", ""))
		b.WriteString(exAbs(fmt.Sprintf("%s-k%d-now", c.ID, i), misLblW+6, y+7, got*misScale, 9, "background:#9333ea", ""))
		b.WriteString(exText(misLblW+10+math.Max(was, got)*misScale, y+2, 90, "", fmt.Sprintf("%.0f -> %.0f", was, got)))

		sum += got
		legSum += was
		maxC = math.Max(maxC, got)
		legMax = math.Max(legMax, was)
	}

	total, legacy := maxC, legMax
	if row {
		total, legacy = sum, legSum
	}

	y := 4 + float64(len(c.Kids))*(misRowH+4) + 2
	b.WriteString(exText(0, y+3, misLblW, "text-align:right", map[bool]string{true: "row total", false: "block max"}[row]))
	b.WriteString(exAbs(c.ID+"-total-was", misLblW+6, y, legacy*misScale, 6, "background:#cbd5e1", ""))
	b.WriteString(exAbs(c.ID+"-total", misLblW+6, y+7, total*misScale, 9, "background:#7e22ce", ""))
	b.WriteString(exText(misLblW+10+math.Max(legacy, total)*misScale, y+2, 90, "", fmt.Sprintf("%.0f -> %.0f", legacy, total)))

	pic := exPic(c.ID+"-pic", misPicW, y+22, b.String())
	line := exVal(c.ID+"-sum", "the parent's min-content width: %.0fpx without the property, %.0fpx with it", legacy, total)

	return `<div>` + pic + line + `</div>`
}

// mk is a box of a min-intrinsic-sizing example.
func mk(name string, word, width, maxw float64, overflow, value string) misKid {
	return misKid{Name: name, Word: word, Width: width, MaxWidth: maxw, Overflow: overflow, Value: value}
}

func mc(id, title, mode string, kids ...misKid) exCase {
	return exCase{ID: id, Title: title, Str: exS("mode", mode), Kids: kids}
}

// misCases are the examples of min-intrinsic-sizing. The three boxes of most are
// a plain one with a 90px word, a scroll container whose content is 160px wide,
// and one with a width of 200px.
func misCases() []exCase {
	trio := func(v1, v2, v3 string) []misKid {
		return []misKid{
			mk("plain, word 90", 90, 0, 0, "", v1),
			mk("overflow:auto, 160", 160, 0, 0, "auto", v2),
			mk("width:200px", 70, 200, 0, "", v3),
		}
	}

	same := func(v string) []misKid { return trio(v, v, v) }

	return []exCase{
		mc("mi-0", "control: min-intrinsic-sizing unset", "row", same("")...),
		mc("mi-1", "legacy on every box (the initial value)", "row", same("legacy")...),
		mc("mi-2", "zero-if-scroll on every box", "row", same("zero-if-scroll")...),
		mc("mi-3", "zero-if-extrinsic on every box", "row", same("zero-if-extrinsic")...),
		mc("mi-4", "zero-if-scroll zero-if-extrinsic on every box", "row", same("zero-if-scroll zero-if-extrinsic")...),
		mc("mi-5", "zero-if-extrinsic zero-if-scroll (the other order: the same)", "row", same("zero-if-extrinsic zero-if-scroll")...),
		mc("mi-6", "zero-if-scroll only on the scroll container", "row", trio("", "zero-if-scroll", "")...),
		mc("mi-7", "zero-if-extrinsic only on the box with a width", "row", trio("", "", "zero-if-extrinsic")...),
		mc("mi-8", "zero-if-scroll on the plain box only: nothing to compress", "row", trio("zero-if-scroll", "", "")...),
		mc("mi-9", "zero-if-scroll zero-if-extrinsic in a block: the largest contribution", "block", same("zero-if-scroll zero-if-extrinsic")...),
		mc("mi-10", "zero-if-scroll in a block, all legacy otherwise", "block", same("zero-if-scroll")...),
		mc("mi-11", "overflow:hidden is a scroll container too", "row",
			mk("plain, word 90", 90, 0, 0, "", "zero-if-scroll"), mk("overflow:hidden, 160", 160, 0, 0, "hidden", "zero-if-scroll"), mk("overflow:visible, 120", 120, 0, 0, "visible", "zero-if-scroll")),
		mc("mi-12", "a max-width is an extrinsic size too", "row",
			mk("plain, word 90", 90, 0, 0, "", "zero-if-extrinsic"), mk("max-width:120px, word 160", 160, 0, 120, "", "zero-if-extrinsic"), mk("width:200px", 70, 200, 0, "", "zero-if-extrinsic")),
		mc("mi-13", "a scroll container with a width, both rules", "row",
			mk("auto + width:150px", 160, 150, 0, "auto", "zero-if-scroll zero-if-extrinsic"), mk("plain, word 90", 90, 0, 0, "", "zero-if-scroll zero-if-extrinsic")),
		mc("mi-14", "zero-if-always  (not a value: dropped, like the control)", "row", same("zero-if-always")...),
	}
}
