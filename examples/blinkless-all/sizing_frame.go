package main

import (
	"fmt"
	"math"
	"strings"
)

// This file draws frame-sizing. The sample element stands in for a replaced
// element, an iframe: the engine neither lays out an embedded document nor
// reads its size, so the case gives the size of the embedded document and the
// host works out the frame. A frame is 300 by 150 until a value says otherwise;
// content-width and content-height (and the block and inline forms, which depend
// on the writing mode) take that dimension from the embedded document's own
// size when it has one, and the other dimension is worked out as usual. An
// explicit width or height on the frame still wins over a size taken from the
// document, as it does over any intrinsic size.

const (
	frameScale = 0.4
	frameDefW  = 300.0
	frameDefH  = 150.0
	framePicW  = 420.0
	frameX     = 6.0
	frameY     = 30.0
)

// frameResult is the frame after the value is applied.
type frameResult struct {
	W, H float64
	Axis string // width, height or none: the dimension the document set
}

func frameResolve(value string, vertical bool, docW, docH, authW, authH float64) frameResult {
	axis := "none"

	switch value {
	case "content-width":
		axis = "width"
	case "content-height":
		axis = "height"
	case "content-block-size":
		axis = map[bool]string{true: "width", false: "height"}[vertical]
	case "content-inline-size":
		axis = map[bool]string{true: "height", false: "width"}[vertical]
	}

	r := frameResult{W: frameDefW, H: frameDefH, Axis: "none"}
	if authW > 0 {
		r.W = authW
	}

	if authH > 0 {
		r.H = authH
	}

	if docW > 0 && docH > 0 {
		if axis == "width" && authW == 0 {
			r.W, r.Axis = docW, "width"
		}

		if axis == "height" && authH == 0 {
			r.H, r.Axis = docH, "height"
		}
	}

	return r
}

func frameSample(c exCase) string {
	style := c.Style
	if wm := c.str("wm", ""); wm != "" {
		style += ";writing-mode:" + wm
	}

	return fmt.Sprintf(`<div id="%s" style="%s;width:90px;height:34px;background:#eff6ff;border:1px solid #93c5fd;font-size:10px">frame (stands in for an iframe)</div>`, c.ID, style)
}

func frameCard(c exCase, m navModel) string {
	i := m.ByID(c.ID)
	if i < 0 {
		return resLine("box %q missing", c.ID)
	}

	value := m.Items[i].Declared["frame-sizing"]
	if value == "" {
		value = "auto"
	}

	docW, docH := c.num("docW", 0), c.num("docH", 0)
	vertical := strings.HasPrefix(c.str("wm", ""), "vertical")
	authW, authH := c.num("w", 0), c.num("h", 0)
	r := frameResolve(value, vertical, docW, docH, authW, authH)

	w := math.Max(math.Max(docW, r.W), frameDefW)
	h := math.Max(math.Max(docH, r.H), frameDefH)

	var b strings.Builder

	b.WriteString(exText(frameX, 2, 400, "", "dashed grey: the default 300x150; green: the document; blue: the frame"))

	if docW > 0 && docH > 0 {
		b.WriteString(exAbs(c.ID+"-doc", frameX, frameY, docW*frameScale, docH*frameScale, "border:1px dashed #16a34a;background:#f0fdf4", ""))
		b.WriteString(exText(frameX+3, frameY+docH*frameScale-12, 120, "color:#15803d", fmt.Sprintf("document %.0fx%.0f", docW, docH)))
	}

	b.WriteString(exAbs(c.ID+"-default", frameX, frameY, frameDefW*frameScale, frameDefH*frameScale, "border:1px dashed #94a3b8", ""))
	b.WriteString(exAbs(c.ID+"-frame", frameX, frameY, r.W*frameScale, r.H*frameScale, "border:2px solid #2563eb;background:rgba(147,197,253,0.35)", ""))
	b.WriteString(exText(frameX+3, frameY+3, 120, "color:#1d4ed8", fmt.Sprintf("frame %.0fx%.0f", r.W, r.H)))

	pic := exPic(c.ID+"-pic", math.Max(framePicW, frameX+w*frameScale+10), frameY+h*frameScale+8, b.String())

	taken := "no dimension taken from the document"
	if r.Axis != "none" {
		taken = "the " + r.Axis + " comes from the document"
	}

	sum := exVal(c.ID+"-sum", "frame-sizing:%s%s -> %.0fx%.0f; %s", value, map[bool]string{true: " (vertical writing mode)", false: ""}[vertical], r.W, r.H, taken)

	return `<div>` + pic + sum + `</div>`
}

func fsc(id, title, style string, docW, docH float64, kv ...any) exCase {
	return exCase{ID: id, Title: title, Style: style, Num: exN(append([]any{"docW", docW, "docH", docH}, kv...)...), Str: exS()}
}

func fsw(c exCase, wm string) exCase {
	c.Str["wm"] = wm

	return c
}

// frameCases are the examples of frame-sizing.
func frameCases() []exCase {
	return []exCase{
		fsc("fr-0", "control: frame-sizing unset, document 300x500", "", 300, 500),
		fsc("fr-1", "frame-sizing:auto, document 300x500: ignored", "frame-sizing:auto", 300, 500),
		fsc("fr-2", "frame-sizing:content-height, document 300x500", "frame-sizing:content-height", 300, 500),
		fsc("fr-3", "frame-sizing:content-height, document 300x100: it shrinks", "frame-sizing:content-height", 300, 100),
		fsc("fr-4", "frame-sizing:content-height, a document with no size of its own", "frame-sizing:content-height", 0, 0),
		fsc("fr-5", "frame-sizing:content-width, document 600x100", "frame-sizing:content-width", 600, 100),
		fsc("fr-6", "frame-sizing:content-width, document 200x100", "frame-sizing:content-width", 200, 100),
		fsc("fr-7", "frame-sizing:content-block-size, horizontal text: the height", "frame-sizing:content-block-size", 300, 500),
		fsc("fr-8", "frame-sizing:content-inline-size, horizontal text: the width", "frame-sizing:content-inline-size", 600, 100),
		fsw(fsc("fr-9", "frame-sizing:content-block-size, vertical-rl: the width", "frame-sizing:content-block-size", 500, 300), "vertical-rl"),
		fsw(fsc("fr-10", "frame-sizing:content-inline-size, vertical-rl: the height", "frame-sizing:content-inline-size", 500, 300), "vertical-rl"),
		fsc("fr-11", "frame-sizing:content-height, width:200px on the frame", "frame-sizing:content-height", 300, 500, "w", 200.0),
		fsc("fr-12", "frame-sizing:content-height, height:80px on the frame: it wins", "frame-sizing:content-height", 300, 500, "h", 80.0),
		fsc("fr-13", "frame-sizing:content-size  (not a value: dropped)", "frame-sizing:content-size", 300, 500),
	}
}
