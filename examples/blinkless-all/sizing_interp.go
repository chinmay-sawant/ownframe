package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// This file draws interpolate-size. A transition between a length and a size
// keyword such as auto can only be animated when interpolate-size says
// allow-keywords; with numeric-only (the initial value) the two cannot be mixed,
// so the transition does not start and the box jumps to its new size at once.
// The engine exports the value, and passes it to the boxes inside, and runs no
// size-keyword transition, so each case plots the height the host works out
// against time: the box opening from 0 to auto, or closing from auto to 0.

const (
	interpW      = 240.0
	interpH      = 100.0
	interpX      = 30.0
	interpY      = 12.0
	interpPoints = 40
	interpPicW   = 420.0
	interpAuto   = 120.0 // the content height auto stands for, px
)

// interpEase is the progress at time t, 0 to 1, of a timing function.
func interpEase(name string, t float64) float64 {
	t = math.Min(math.Max(t, 0), 1)
	name = strings.TrimSpace(name)

	switch {
	case name == "linear":
		return t
	case name == "ease", name == "":
		return interpBezier(0.25, 0.1, 0.25, 1, t)
	case name == "ease-in":
		return interpBezier(0.42, 0, 1, 1, t)
	case name == "ease-out":
		return interpBezier(0, 0, 0.58, 1, t)
	case name == "ease-in-out":
		return interpBezier(0.42, 0, 0.58, 1, t)
	case strings.HasPrefix(name, "steps("):
		n, _ := strconv.Atoi(strings.TrimSuffix(strings.Fields(strings.TrimPrefix(strings.ReplaceAll(name, ",", " "), "steps("))[0], ")"))
		if n < 1 {
			n = 1
		}

		return math.Min(math.Floor(t*float64(n))/float64(n), 1)
	}

	return t
}

// interpBezier solves a CSS cubic-bezier timing function for t on the x axis.
func interpBezier(x1, y1, x2, y2, t float64) float64 {
	at := func(a, b, u float64) float64 { return 3*a*u*(1-u)*(1-u) + 3*b*u*u*(1-u) + u*u*u }

	lo, hi := 0.0, 1.0
	for i := 0; i < 30; i++ {
		mid := (lo + hi) / 2
		if at(x1, x2, mid) < t {
			lo = mid
		} else {
			hi = mid
		}
	}

	return at(y1, y2, (lo+hi)/2)
}

// interpHeight is the height at time t (0 to 1 of the duration) of a transition
// that opens (0 to auto) or closes (auto to 0), with keywords allowed or not.
func interpHeight(allow, open, keyword bool, easing string, t float64) float64 {
	from, to := 0.0, interpAuto
	if !open {
		from, to = interpAuto, 0
	}

	if keyword && !allow {
		return to // the transition does not start: the new value at once
	}

	e := interpEase(easing, t)

	return from + (to-from)*e
}

func interpSample(c exCase) string {
	kid := ""
	if c.Child {
		kid = fmt.Sprintf(`<div id="%s-child" style="%s;margin-top:3px;padding:1px 6px;background:#fef9c3;border:1px dashed #facc15;font-size:11px">nested child</div>`, c.ID, html2(c.ChildStyle))
	}

	return fmt.Sprintf(`<div id="%s" style="%s;transition:height %gms %s;padding:3px 8px;background:#ecfeff;border:1px solid #67e8f9;font-size:11px">box that opens or closes%s</div>`,
		c.ID, c.Style, c.num("ms", 300), c.str("easing", "ease"), kid)
}

func html2(s string) string { return strings.ReplaceAll(s, `"`, "&quot;") }

func interpCard(c exCase, m navModel) string {
	// The box that transitions is the child when the case has one: it inherits the value.
	id := c.ID
	if c.Child {
		id += "-child"
	}

	i := m.ByID(id)
	if i < 0 {
		return resLine("box %q missing", id)
	}

	value := m.Items[i].Declared["interpolate-size"]
	if value == "" {
		value = "numeric-only"
	}

	allow := value == "allow-keywords"
	open := c.str("dir", "open") == "open"
	keyword := c.str("kind", "keyword") == "keyword"
	easing := c.str("easing", "ease")

	var b strings.Builder

	b.WriteString(exAbs(c.ID+"-axes", interpX, interpY, interpW, interpH, "border-left:1px solid #64748b;border-bottom:1px solid #64748b", ""))
	b.WriteString(exText(0, interpY-4, 28, "text-align:right", "auto"))
	b.WriteString(exText(0, interpY+interpH-8, 28, "text-align:right", "0"))
	b.WriteString(exText(interpX, interpY+interpH+3, 60, "", "0 ms"))
	b.WriteString(exText(interpX+interpW-60, interpY+interpH+3, 60, "text-align:right", fmt.Sprintf("%.0f ms", c.num("ms", 300))))

	// The smooth curve the box would follow, in grey, for comparison.
	for k := 0; k <= interpPoints; k++ {
		t := float64(k) / interpPoints
		ref := interpHeight(true, open, keyword, easing, t)
		b.WriteString(exAbs("", interpX+t*interpW-1, interpY+interpH-ref/interpAuto*interpH-1, 2, 2, "background:#cbd5e1", ""))
	}

	var last float64

	for k := 0; k <= interpPoints; k++ {
		t := float64(k) / interpPoints
		hgt := interpHeight(allow, open, keyword, easing, t)
		last = hgt
		b.WriteString(exAbs(fmt.Sprintf("%s-pt-%d", c.ID, k), interpX+t*interpW-2, interpY+interpH-hgt/interpAuto*interpH-2, 4, 4, "background:#0891b2", ""))
	}

	pic := exPic(c.ID+"-pic", interpPicW, interpY+interpH+22, b.String())

	what := "animates smoothly"
	if keyword && !allow {
		what = "jumps at once (no transition)"
	}

	sum := exVal(c.ID+"-sum", "%s %s, interpolate-size:%s: %s; ends at %.0fpx", map[bool]string{true: "open", false: "close"}[open],
		map[bool]string{true: "0 <-> auto", false: "0 <-> 120px"}[keyword], value, what, last)

	return `<div>` + pic + sum + `</div>`
}

func ic(id, title, style string, kv ...any) exCase {
	return exCase{ID: id, Title: title, Style: style, Num: exN(), Str: exS()}.with(kv...)
}

// with sets the numbers (ms) and strings (easing, dir, kind) of a case from a
// list of pairs.
func (c exCase) with(kv ...any) exCase {
	for i := 0; i+1 < len(kv); i += 2 {
		key, _ := kv[i].(string)

		switch v := kv[i+1].(type) {
		case string:
			c.Str[key] = v
		case int:
			c.Num[key] = float64(v)
		case bool:
			c.Child = v
		}
	}

	return c
}

// interpCases are the examples of interpolate-size.
func interpCases() []exCase {
	allow, numeric := "interpolate-size:allow-keywords", "interpolate-size:numeric-only"

	return []exCase{
		ic("is-0", "control: interpolate-size unset, 0 to auto", ""),
		ic("is-1", "interpolate-size:numeric-only, 0 to auto", numeric),
		ic("is-2", "interpolate-size:allow-keywords, 0 to auto, ease", allow),
		ic("is-3", "allow-keywords, linear", allow, "easing", "linear"),
		ic("is-4", "allow-keywords, ease-in", allow, "easing", "ease-in"),
		ic("is-5", "allow-keywords, ease-out", allow, "easing", "ease-out"),
		ic("is-6", "allow-keywords, ease-in-out", allow, "easing", "ease-in-out"),
		ic("is-7", "allow-keywords, steps(4)", allow, "easing", "steps(4,end)"),
		ic("is-8", "allow-keywords, closing: auto to 0", allow, "dir", "close"),
		ic("is-9", "numeric-only, closing: auto to 0 (it is gone at once)", numeric, "dir", "close"),
		ic("is-10", "allow-keywords, a slow 800ms transition", allow, "ms", 800),
		ic("is-11", "allow-keywords on the parent, the child that transitions inherits it", allow, "child", true),
		ic("is-12", "allow-keywords on the parent, the child says numeric-only", allow, "child", true).withChild("interpolate-size:numeric-only"),
		ic("is-13", "numeric-only, 0px to 120px: lengths always interpolate", numeric, "kind", "length"),
		ic("is-14", "interpolate-size:always  (not a value: dropped, like the control)", "interpolate-size:always"),
	}
}

func (c exCase) withChild(style string) exCase {
	c.Child, c.ChildStyle = true, style

	return c
}
