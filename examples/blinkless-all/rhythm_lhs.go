package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// This file draws line-height-step. The engine exports the length, passes it to
// the blocks inside, and leaves every line as tall as its line-height says. The
// host rounds each line box up to a multiple of the step, as CSS Rhythmic Sizing
// asks, and puts the extra space half over and half under the line, so the
// original line box sits in the middle of the steps it now takes.

const (
	lhLaneW = 130.0
	lhNatX  = 36.0
	lhOutX  = 190.0
	lhTop   = 22.0
	lhPicW  = 330.0
	lhFont  = 12.0 // font-size of the sample element, which the em of a step is
)

// lhLine is one line of the sample: its line-height, and the step it ends up with.
type lhLine struct {
	LH      float64
	StepOwn string // a step written on this line's block, empty when it inherits
}

// lhParse reads "18,18/0,24" into lines: a number is the line-height and what
// follows a slash is that line's own line-height-step.
func lhParse(spec string) []lhLine {
	var out []lhLine

	for _, f := range strings.Split(spec, ",") {
		lh, own, _ := strings.Cut(strings.TrimSpace(f), "/")

		v, err := strconv.ParseFloat(lh, 64)
		if err != nil {
			continue
		}

		out = append(out, lhLine{LH: v, StepOwn: own})
	}

	return out
}

func lhSample(c exCase) string {
	var b strings.Builder

	for i, l := range lhParse(c.str("lines", "18,18,18")) {
		own := ""
		if l.StepOwn != "" {
			own = ";line-height-step:" + l.StepOwn
			if _, err := strconv.ParseFloat(l.StepOwn, 64); err == nil {
				own = ";line-height-step:" + l.StepOwn + "px"
			}
		}

		fmt.Fprintf(&b, `<div id="%s-l%d" style="line-height:%gpx;font-size:%.0fpx%s;background:#f0f9ff">line %d</div>`,
			c.ID, i, l.LH, math.Min(math.Max(l.LH*0.55, 9), 24), own, i+1)
	}

	return fmt.Sprintf(`<div id="%s" style="%s;font-size:%.0fpx">%s</div>`, c.ID, c.Style, lhFont, b.String())
}

// lhRound is the line box height after the step.
func lhRound(lh, step float64) float64 {
	if step <= 0 {
		return lh
	}

	return math.Ceil(lh/step-gridEps) * step
}

// lhStepOf is the step of line i as the engine exported it for that line's block.
func lhStepOf(m navModel, id string) float64 {
	i := m.ByID(id)
	if i < 0 {
		return 0
	}

	v, ok := exLen(m.Items[i].Declared["line-height-step"], lhFont)
	if !ok {
		return 0
	}

	return v
}

func lhCard(c exCase, m navModel) string {
	lines := lhParse(c.str("lines", "18,18,18"))

	var (
		b           strings.Builder
		natY, outY  float64
		firstStep   float64
		moved       int
		extraTotal  float64
		steps, outs = make([]float64, len(lines)), make([]float64, len(lines))
	)

	for i, l := range lines {
		steps[i] = lhStepOf(m, fmt.Sprintf("%s-l%d", c.ID, i))
		outs[i] = lhRound(l.LH, steps[i])

		if firstStep == 0 {
			firstStep = steps[i]
		}

		natY += l.LH
		outY += outs[i]
	}

	reach := math.Max(natY, outY)

	if firstStep > 0 {
		every := int(math.Ceil(exLabelGap / firstStep))

		for k := 0; float64(k)*firstStep <= reach+0.5; k++ {
			y := lhTop + float64(k)*firstStep
			b.WriteString(exHLine(fmt.Sprintf("%s-step-%d", c.ID, k), lhNatX-4, y, lhOutX+lhLaneW-lhNatX+4, "#cbd5e1"))

			if k%every == 0 {
				b.WriteString(exText(0, y-6, 30, "text-align:right", fmt.Sprintf("%.0f", float64(k)*firstStep)))
			}
		}
	}

	b.WriteString(exText(lhNatX, 2, lhLaneW, "", "as laid out"))
	b.WriteString(exText(lhOutX, 2, lhLaneW, "", "rounded to the step"))

	nat, out := 0.0, 0.0

	for i, l := range lines {
		fs := math.Min(math.Max(l.LH*0.55, 9), 24)

		// As laid out: the line box.
		b.WriteString(exAbs(fmt.Sprintf("%s-n-l%d", c.ID, i), lhNatX, lhTop+nat, lhLaneW, l.LH, "background:#bfdbfe;border:1px solid #60a5fa", ""))
		b.WriteString(exAbs("", lhNatX+8, lhTop+nat+(l.LH-fs)/2, lhLaneW-16, fs, "background:#1e293b;opacity:0.75", ""))

		// Rounded: the stepped line box, with the original one in the middle of it.
		extra := outs[i] - l.LH
		b.WriteString(exAbs(fmt.Sprintf("%s-s-l%d", c.ID, i), lhOutX, lhTop+out, lhLaneW, outs[i], "background:#fed7aa;border:1px solid #fb923c", ""))
		b.WriteString(exAbs(fmt.Sprintf("%s-s-line%d", c.ID, i), lhOutX, lhTop+out+extra/2, lhLaneW, l.LH, "background:#bfdbfe;border:1px solid #60a5fa", ""))
		b.WriteString(exAbs("", lhOutX+8, lhTop+out+extra/2+(l.LH-fs)/2, lhLaneW-16, fs, "background:#1e293b;opacity:0.75", ""))

		if extra > gridEps {
			moved++
			extraTotal += extra
		}

		nat += l.LH
		out += outs[i]
	}

	pic := exPic(c.ID+"-pic", lhPicW, lhTop+reach+8, b.String())
	sum := exVal(c.ID+"-sum", "%d lines: %.0fpx -> %.0fpx tall; %d got extra space, %.0fpx in all, half over and half under each line",
		len(lines), natY, outY, moved, extraTotal)

	return `<div>` + pic + sum + `</div>`
}

func lhc(id, title, style, lines string) exCase {
	return exCase{ID: id, Title: title, Style: style, Str: exS("lines", lines)}
}

// lhCases are the examples of line-height-step.
func lhCases() []exCase {
	return []exCase{
		lhc("lh-0", "control: no line-height-step, 18px lines", "", "18,18,18"),
		lhc("lh-1", "line-height-step:20px, 14px lines (6px short of a step)", "line-height-step:20px", "14,14,14"),
		lhc("lh-2", "line-height-step:20px, 18px lines", "line-height-step:20px", "18,18,18"),
		lhc("lh-3", "line-height-step:20px, 20px lines: already a step", "line-height-step:20px", "20,20,20"),
		lhc("lh-4", "line-height-step:20px, 21px lines: one over, so two steps", "line-height-step:20px", "21,21,21"),
		lhc("lh-5", "line-height-step:20px, 24px lines", "line-height-step:20px", "24,24,24"),
		lhc("lh-6", "line-height-step:20px, text with a 40px heading", "line-height-step:20px", "18,18,40,18"),
		lhc("lh-7", "line-height-step:18px, text with a 30px heading (two steps, 36px)", "line-height-step:18px", "18,18,30,18"),
		lhc("lh-8", "line-height-step:24px, 16px lines", "line-height-step:24px", "16,16,16"),
		lhc("lh-9", "line-height-step:8px, 18px lines (three steps)", "line-height-step:8px", "18,18,18"),
		lhc("lh-10", "line-height-step:1.5em on a 12px font = 18px", "line-height-step:1.5em", "14,14,14"),
		lhc("lh-11", "line-height-step:15pt = 20px", "line-height-step:15pt", "16,16,16"),
		lhc("lh-12", "inherited by every line; the middle line says 0", "line-height-step:20px", "18,18/0,18"),
		lhc("lh-13", "inherited, but two lines set their own step (30px and 12px)", "line-height-step:20px", "18/30,18,18/12"),
		lhc("lh-14", "line-height-step:0  (off, like the control)", "line-height-step:0", "18,18,18"),
		lhc("lh-15", "line-height-step:100px: every line takes a whole step", "line-height-step:100px", "18,18"),
		lhc("lh-16", "line-height-step:-4px  (negative is invalid: dropped)", "line-height-step:-4px", "18,18,18"),
	}
}
