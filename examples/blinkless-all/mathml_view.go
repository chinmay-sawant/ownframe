package main

import (
	"fmt"
	"html"
	"math"
	"strconv"
	"strings"
)

// This file draws math-depth, math-style and math-shift. The engine exports the
// computed value of each on every element, passing it down the way the spec
// says, but it has no math layout: nothing gets smaller and no limit moves. So
// every example is a chain of nested boxes, and the host draws each level from
// the values the engine exported for it, with the rules of MathML Core:
//
//   - math-depth changes the font size when the font-size is math, as the
//     user-agent sheet makes it for MathML: a level A to B changes the size by
//     0.71 for every step, so depth d is 0.71^d of the size at depth 0;
//   - math-style compact makes layout use less height: auto-add adds one to the
//     depth, a large operator is not enlarged, the limits of a sum sit beside it
//     and a fraction uses smaller gaps;
//   - math-shift compact puts a superscript at the cramped height, lower than the
//     normal one.
//
// The sizes and gaps the spec leaves to the font's MATH table are the demo's own
// and are labelled where they are drawn.

const (
	mmBase     = 26.0 // font size at math-depth 0, px
	mmScale    = 0.71 // the script scale factor of MathML Core
	mmLevelH   = 54.0
	mmStyleH   = 84.0
	mmPicW     = 420.0
	mmTop      = 20.0
	mmLabelX   = 4.0
	mmShiftUp  = 0.36 // superscript shift as a fraction of the font size: the demo's value
	mmShiftCmp = 0.27 // and the cramped one
)

// mmLevel is what the engine exported for one level of the chain.
type mmLevel struct {
	Depth int
	Style string
	Shift string
}

func mmRead(m navModel, id string) mmLevel {
	l := mmLevel{Style: "normal", Shift: "normal"}

	i := m.ByID(id)
	if i < 0 {
		return l
	}

	d := m.Items[i].Declared

	if v, err := strconv.Atoi(strings.TrimSpace(d["math-depth"])); err == nil {
		l.Depth = v
	}

	if d["math-style"] != "" {
		l.Style = d["math-style"]
	}

	if d["math-shift"] != "" {
		l.Shift = d["math-shift"]
	}

	return l
}

// mmSize is the font size at depth d.
func mmSize(d int) float64 { return mmBase * math.Pow(mmScale, float64(d)) }

// mmSample is the chain of boxes: level i holds level i+1 and has its own style.
func mmSample(c exCase) string {
	var open, closeTags strings.Builder

	for i, st := range c.Chain {
		fmt.Fprintf(&open, `<div id="%s-%d" style="%s;margin:2px 0 0 10px;padding:1px 4px;background:#faf5ff;border:1px solid #d8b4fe;font-size:11px">%s`,
			c.ID, i, html.EscapeString(st), html.EscapeString(mmLevelText(st, i)))
		closeTags.WriteString(`</div>`)
	}

	return open.String() + closeTags.String()
}

func mmLevelText(style string, i int) string {
	if style == "" {
		return fmt.Sprintf("level %d: nothing written", i)
	}

	return fmt.Sprintf("level %d: %s", i, style)
}

// mmLevels reads every level of a case.
func mmLevels(c exCase, m navModel) []mmLevel {
	out := make([]mmLevel, len(c.Chain))
	for i := range c.Chain {
		out[i] = mmRead(m, fmt.Sprintf("%s-%d", c.ID, i))
	}

	return out
}

func mmGlyph(id string, x, base, fs float64, text, color string) string {
	return exAbs(id, x, base-fs, fs*0.8*math.Max(float64(len([]rune(text))), 1), fs, fmt.Sprintf("font-size:%.1fpx;line-height:%.1fpx;color:%s;font-family:serif", fs, fs, color), html.EscapeString(text))
}

// mmDepthCard draws a glyph per level at the size its depth gives.
func mmDepthCard(c exCase, m navModel) string {
	levels := mmLevels(c, m)

	var b strings.Builder

	b.WriteString(exText(mmLabelX, 2, 400, "", fmt.Sprintf("x at font-size:math; size at depth 0 is %.0fpx; every depth step multiplies it by %.2f", mmBase, mmScale)))

	for i, l := range levels {
		fs := math.Min(mmSize(l.Depth), mmBase*2)
		x := 8 + float64(i)*96
		base := mmTop + mmBase*1.3

		b.WriteString(mmGlyph(fmt.Sprintf("%s-g%d", c.ID, i), x, base, fs, "x", "#6b21a8"))
		b.WriteString(exHLine("", x-2, base, 40, "#c084fc"))
		b.WriteString(exText(x-2, base+4, 92, "", fmt.Sprintf("L%d depth %d", i, l.Depth)))
		b.WriteString(exText(x-2, base+15, 92, "", fmt.Sprintf("%.1fpx", fs)))
	}

	pic := exPic(c.ID+"-pic", mmPicW, mmTop+mmBase*1.3+32, b.String())
	parts := make([]string, len(levels))

	for i, l := range levels {
		parts[i] = strconv.Itoa(l.Depth)
	}

	return `<div>` + pic + exVal(c.ID+"-sum", "math-depth by level: %s", strings.Join(parts, ", ")) + `</div>`
}

// mmStyleCard draws a sum with limits and a fraction at each level, in the
// style and at the depth the engine exported.
func mmStyleCard(c exCase, m navModel) string {
	levels := mmLevels(c, m)

	var b strings.Builder

	b.WriteString(exText(mmLabelX, 2, 400, "", "sum and fraction by level; sizes and gaps are the demo's own (a font's MATH table gives the real ones)"))

	for i, l := range levels {
		y := mmTop + float64(i)*mmStyleH
		compact := l.Style == "compact"
		fs := math.Min(mmSize(l.Depth), mmBase*1.6)

		// The large operator is bigger in a normal style, and its limits go over and under it;
		// in a compact one it is not enlarged and the limits sit beside it.
		sumFs := fs * 1.3
		limFs := fs * mmScale * 0.8
		sumX := 70.0

		b.WriteString(exText(mmLabelX, y+14, 62, "", fmt.Sprintf("L%d %s", i, l.Style)))

		if compact {
			sumFs = fs
			b.WriteString(mmGlyph(fmt.Sprintf("%s-sum%d", c.ID, i), sumX, y+fs+4, sumFs, "∑", "#6b21a8"))
			b.WriteString(mmGlyph(fmt.Sprintf("%s-up%d", c.ID, i), sumX+sumFs*0.7, y+limFs*0.9, limFs, "n", "#9333ea"))
			b.WriteString(mmGlyph(fmt.Sprintf("%s-low%d", c.ID, i), sumX+sumFs*0.7, y+fs+limFs, limFs, "0", "#9333ea"))
		} else {
			b.WriteString(mmGlyph(fmt.Sprintf("%s-up%d", c.ID, i), sumX+sumFs*0.2, y+limFs, limFs, "n", "#9333ea"))
			b.WriteString(mmGlyph(fmt.Sprintf("%s-sum%d", c.ID, i), sumX, y+limFs+sumFs, sumFs, "∑", "#6b21a8"))
			b.WriteString(mmGlyph(fmt.Sprintf("%s-low%d", c.ID, i), sumX+sumFs*0.2, y+limFs+sumFs+limFs, limFs, "0", "#9333ea"))
		}

		// A fraction: numerator, a bar, denominator. The compact one uses a smaller gap.
		gap := 7.0
		if compact {
			gap = 2.0
		}

		fx := 190.0
		numH := fs * 0.8
		b.WriteString(mmGlyph(fmt.Sprintf("%s-num%d", c.ID, i), fx+6, y+4+numH, numH, "a", "#6b21a8"))
		b.WriteString(exAbs(fmt.Sprintf("%s-bar%d", c.ID, i), fx, y+6+numH+gap, 30, 1, "background:#6b21a8", ""))
		b.WriteString(mmGlyph(fmt.Sprintf("%s-den%d", c.ID, i), fx+6, y+7+numH+gap*2+numH, numH, "b", "#6b21a8"))
		b.WriteString(exText(fx+40, y+14, 190, "", fmt.Sprintf("depth %d, %.1fpx, gap %.0fpx", l.Depth, fs, gap)))
	}

	pic := exPic(c.ID+"-pic", mmPicW, mmTop+float64(len(levels))*mmStyleH+4, b.String())
	parts := make([]string, len(levels))

	for i, l := range levels {
		parts[i] = l.Style
	}

	return `<div>` + pic + exVal(c.ID+"-sum", "math-style by level: %s", strings.Join(parts, ", ")) + `</div>`
}

// mmShiftCard draws x squared at each level with the superscript raised to the
// normal or the cramped height.
func mmShiftCard(c exCase, m navModel) string {
	levels := mmLevels(c, m)

	var b strings.Builder

	fs := 34.0
	b.WriteString(exText(mmLabelX, 2, 400, "", fmt.Sprintf("x squared at %.0fpx; the shift up is the demo's %.0f%% (normal) and %.0f%% (compact) of it", fs, mmShiftUp*100, mmShiftCmp*100)))

	for i, l := range levels {
		y := mmTop + float64(i)*mmLevelH + fs
		shift := mmShiftUp * fs
		if l.Shift == "compact" {
			shift = mmShiftCmp * fs
		}

		sup := fs * mmScale

		b.WriteString(exText(mmLabelX, y-22, 80, "", fmt.Sprintf("L%d %s", i, l.Shift)))
		b.WriteString(exHLine(fmt.Sprintf("%s-base%d", c.ID, i), 90, y, 200, "#c084fc"))
		b.WriteString(mmGlyph(fmt.Sprintf("%s-x%d", c.ID, i), 110, y+fs*0.22, fs, "x", "#6b21a8"))
		b.WriteString(mmGlyph(fmt.Sprintf("%s-sup%d", c.ID, i), 110+fs*0.55, y-shift+sup*0.22, sup, "2", "#9333ea"))
		b.WriteString(exHLine(fmt.Sprintf("%s-raised%d", c.ID, i), 90, y-shift, 200, "#fda4af"))
		b.WriteString(exText(300, y-shift-6, 120, "", fmt.Sprintf("raised %.1fpx", shift)))
	}

	pic := exPic(c.ID+"-pic", mmPicW, mmTop+float64(len(levels))*mmLevelH+10, b.String())
	parts := make([]string, len(levels))

	for i, l := range levels {
		parts[i] = l.Shift
	}

	return `<div>` + pic + exVal(c.ID+"-sum", "math-shift by level: %s", strings.Join(parts, ", ")) + `</div>`
}

// mmc is one example: the style written at each level of the chain, outermost first.
func mmc(id, title string, chain ...string) exCase {
	return exCase{ID: id, Title: title, Chain: chain}
}
