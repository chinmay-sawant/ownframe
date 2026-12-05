package main

import (
	"context"
	"fmt"
	"html"
	"math"
	"strconv"
	"strings"
)

// This file is the part the rhythm, sizing and MathML tabs share. Their
// properties are only exported by the engine: it does not round a block, snap a
// line or shrink a script. So every example lays the real sample element out,
// reads the values the engine exported for it, and the host draws what the
// property asks for next to it, in boxes that carry ids so tests can read their
// sizes from the display list. A row says so in its Description.

// exCardCSS is the style of the cards, shared by the three tabs.
const exCardCSS = `<style>` +
	`.ex-card{display:flex;align-items:flex-start;margin:0 0 8px 0;padding:6px 8px;border:1px solid #e2e8f0;border-radius:6px;background:#fff}` +
	`.ex-src{flex:0 0 auto;width:214px;margin:0 10px 0 0}` +
	`.ex-cap{font-family:monospace;font-size:11px;color:#334155;margin:0 0 3px 0}` +
	`.ex-pic{position:relative;flex:0 0 auto}` +
	`.ex-val{font-family:monospace;font-size:11px;color:#0f5132;margin:1px 0}` +
	`.ex-lbl{font-family:monospace;font-size:10px;color:#64748b}` +
	`.ex-bad{color:#b91c1c}` +
	`</style>`

// exLabelGap is the least distance, in px, between two labels of a ruler.
const exLabelGap = 14.0

// exCase is one example of a row. Most fields are the sample element's own
// style; Num holds numbers a view needs that the engine does not export, such as
// how many lines the sample has.
type exCase struct {
	ID    string
	Title string
	Style string
	// Child adds a nested element with ChildStyle, to show inheritance.
	Child      bool
	ChildStyle string
	Num        map[string]float64
	Str        map[string]string
	// Blocks are the blocks of a grid example, inside its sample element.
	Blocks []gridBlock
	// Items are the items of a flex example.
	Items []flexItem
	// Kids are the boxes of a min-intrinsic-sizing example.
	Kids []misKid
	// Chain is the style written at each level of a MathML example, outermost first.
	Chain []string
}

func (c exCase) num(k string, def float64) float64 {
	if v, ok := c.Num[k]; ok {
		return v
	}

	return def
}

func (c exCase) str(k, def string) string {
	if v, ok := c.Str[k]; ok {
		return v
	}

	return def
}

// exN and exS make the maps of a case short to write.
func exN(kv ...any) map[string]float64 {
	m := map[string]float64{}

	for i := 0; i+1 < len(kv); i += 2 {
		switch v := kv[i+1].(type) {
		case int:
			m[kv[i].(string)] = float64(v)
		case float64:
			m[kv[i].(string)] = v
		}
	}

	return m
}

func exS(kv ...string) map[string]string {
	m := map[string]string{}

	for i := 0; i+1 < len(kv); i += 2 {
		m[kv[i]] = kv[i+1]
	}

	return m
}

// exCardFn draws the card of one case from the model of the row's samples.
type exCardFn func(c exCase, m navModel) string

// exSource is the sample element of a case in the left column of its card. style
// is the case's own style plus the look every sample shares.
func exSource(c exCase, look string, text string) string {
	kid := ""
	if c.Child {
		kid = fmt.Sprintf(`<div id="%s-child" style="%s;margin:3px 0 0 14px;padding:1px 6px;background:#fef9c3;border:1px dashed #facc15;font-size:11px">nested child</div>`,
			c.ID, html.EscapeString(c.ChildStyle))
	}

	return fmt.Sprintf(`<div id="%s" style="%s;%s">%s%s</div>`, c.ID, html.EscapeString(c.Style), look, text, kid)
}

// exRowHTML lays the samples of a row out once to measure them, draws every
// card from those measurements, and ends with the exported values of each
// sample as the engine says them. samples gives the HTML of one case's sample;
// the card puts it in its left column.
func exRowHTML(cases []exCase, sample func(c exCase) string, card exCardFn, props []string) string {
	var src strings.Builder

	for _, c := range cases {
		src.WriteString(`<div style="width:214px;border:1px solid transparent">` + sample(c) + `</div>`)
	}

	m0, err := navLayout(context.Background(), `<!DOCTYPE html><html><body style="margin:0;font-size:14px">`+src.String()+`</body></html>`, navDemoWidth)
	if err != nil {
		return "<p>layout failed: " + html.EscapeString(err.Error()) + "</p>"
	}

	var b strings.Builder

	for _, c := range cases {
		fmt.Fprintf(&b, `<div id="%s-card" class="ex-card"><div class="ex-src"><div class="ex-cap">%s</div>%s</div>%s</div>`,
			c.ID, html.EscapeString(c.Title), sample(c), card(c, m0))
	}

	return navShow(b.String(), func(m navModel) string {
		var out strings.Builder

		for _, c := range cases {
			out.WriteString(exReadout(c, m, props))
		}

		return out.String()
	})
}

// exReadout lists what the engine exported for a case and its child.
func exReadout(c exCase, m navModel, props []string) string {
	i := m.ByID(c.ID)
	if i < 0 {
		return resLine("box %q missing", c.ID)
	}

	list := func(d map[string]string) string {
		parts := make([]string, 0, len(props))

		for _, p := range props {
			if v, ok := d[p]; ok {
				parts = append(parts, fmt.Sprintf("%s=%s", p, v))
			}
		}

		if len(parts) == 0 {
			return "nothing exported"
		}

		return strings.Join(parts, ", ")
	}

	out := resLine("%s: %s", c.ID, list(m.Items[i].Declared))
	if j := m.ByID(c.ID + "-child"); j >= 0 {
		out += resLine("%s-child: %s", c.ID, list(m.Items[j].Declared))
	}

	return out
}

// exAbs is one absolutely placed box of a picture. Ids are optional.
func exAbs(id string, x, y, w, h float64, style, inner string) string {
	idAttr := ""
	if id != "" {
		idAttr = fmt.Sprintf(` id="%s"`, id)
	}

	return fmt.Sprintf(`<div%s style="position:absolute;left:%.1fpx;top:%.1fpx;width:%.1fpx;height:%.1fpx;box-sizing:border-box;%s">%s</div>`,
		idAttr, x, y, w, math.Max(h, 0), style, inner)
}

// exText is a small label at x,y.
func exText(x, y, w float64, style, text string) string {
	return fmt.Sprintf(`<div style="position:absolute;left:%.1fpx;top:%.1fpx;width:%.1fpx;font-family:monospace;font-size:10px;color:#64748b;%s">%s</div>`,
		x, y, w, style, html.EscapeString(text))
}

// exHLine is a one pixel horizontal line across a picture.
func exHLine(id string, x, y, w float64, color string) string {
	return exAbs(id, x, y, w, 1, "background:"+color, "")
}

// exPic wraps the boxes of a picture in a box of the given size.
func exPic(id string, w, h float64, inner string) string {
	return fmt.Sprintf(`<div id="%s" class="ex-pic" style="width:%.0fpx;height:%.0fpx">%s</div>`, id, w, h, inner)
}

// exLen reads a length the engine exported as it was written: 24px, 1.5em, 18pt,
// 0. em is the font size, in px, that an em stands for.
func exLen(s string, em float64) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "0" {
		return 0, true
	}

	units := []struct {
		suffix string
		scale  float64
	}{{"px", 1}, {"pt", 96.0 / 72}, {"rem", 16}, {"em", em}, {"in", 96}, {"cm", 96 / 2.54}, {"mm", 96 / 25.4}}

	for _, u := range units {
		if num, ok := strings.CutSuffix(s, u.suffix); ok {
			v, err := strconv.ParseFloat(strings.TrimSpace(num), 64)

			return v * u.scale, err == nil
		}
	}

	return 0, false
}

// exPx reads a length with the usual 16px em.
func exPx(s string) (float64, bool) { return exLen(s, 16) }

// exValues are a row's lines: what to say under a picture.
func exVal(id, format string, args ...any) string {
	return fmt.Sprintf(`<div id="%s" class="ex-val">%s</div>`, id, html.EscapeString(fmt.Sprintf(format, args...)))
}

func exSigned(v float64) string {
	if v >= 0 {
		return fmt.Sprintf("+%.0f", v)
	}

	return fmt.Sprintf("%.0f", v)
}
