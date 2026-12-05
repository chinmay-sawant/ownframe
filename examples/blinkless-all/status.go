package main

import "strings"

// painterDeclines lists the properties the engine parses and lays out but the
// window painter does not draw, so the page shows the row as partial: the
// catalog says implemented for the engine, and the picture cannot show it. A
// demo whose picture is identical to its control belongs here, not under an
// implemented badge.
//
//nolint:gochecknoglobals // read-only property lookup table
var painterDeclines = map[string]bool{}

// opOnly lists the properties that change the engine's operation list while
// the window picture stays the same as the control, so the readout says
// "differs" for a picture that does not.
//
//nolint:gochecknoglobals // read-only property lookup table
var opOnly = map[string]bool{}

// StatusExported marks properties that blinkless parses, cascades, inherits,
// and exports on the layout box, but ownframe does not yet act on at runtime
// (no custom painting, scroll physics, animation, or speech playback).
const StatusExported = "exported"

// StatusExperimentalLearning marks the properties whose rows are still being
// worked out: each draws its picture from the exported values, and the picture
// follows the spec where the engine does not yet. They wear this badge instead
// of implemented or exported until the examples are settled.
const StatusExperimentalLearning = "experimental learning"

// experimentalLearning lists the properties of the rhythm and line grid, draft
// sizing and MathML tabs. The badge replaces implemented and exported for them.
//
//nolint:gochecknoglobals // read-only property lookup table
var experimentalLearning = map[string]bool{
	// Rhythm & line grid (tab_rhythm.go)
	"block-step": true, "block-step-size": true, "block-step-insert": true, "block-step-align": true,
	"block-step-round": true, "line-height-step": true, "line-grid": true, "line-snap": true, "box-snap": true,

	// Draft sizing & values (tab_sizing.go)
	"flex-line-count": true, "frame-sizing": true, "min-intrinsic-sizing": true, "interpolate-size": true,

	// MathML layout (tab_mathml.go)
	"math-depth": true, "math-shift": true, "math-style": true,
}

// exportedOnly lists properties that the engine exports to hosts without
// ownframe consuming them yet. They wear the exported badge instead of
// implemented so the validation window stays honest about runtime support.
//
//nolint:gochecknoglobals // read-only property lookup table
var exportedOnly = map[string]bool{
	// Scroll & scrollbars (tab_scroll.go; scrollbars, smooth scroll, snap, and overscroll are implemented)
	"overflow-anchor":       true,
	"scroll-axis-lock":      true,
	"scroll-initial-target": true,
	"scroll-marker-group":   true,
	"scroll-target-group":   true,

	// SVG fill & stroke extensions (tab_svg_paint.go): all 20 properties are
	// painted and wear the implemented badge. fill-break and stroke-break paint
	// on an SVG text with several lines (svg_paint_break_test.go), and fill-image
	// and stroke-image paint a gradient on wrapped HTML text (html_text_fill_test.go).

	// Rhythm, draft sizing and MathML rows wear the experimental learning badge
	// (experimentalLearning above) rather than exported.

	// Speech & aural (tab_speech.go): all 19 properties are drawn as a visual
	// speech plan from the exported values, and each box has a Play button that
	// says the plan through the machine's own voice (speech_session.go). They
	// wear the implemented badge because speech_test.go asserts each painted bar,
	// marker and chip and speech_play_test.go asserts what each Play button plays.
}

// rowStatus is the badge of a row: experimental learning for the rows in
// experimentalLearning, otherwise the catalog status, lowered to exported when
// the engine only exports the property without host behavior, or to partial
// when the window painter does not draw the property.
func (a *App) rowStatus(name string) string {
	if experimentalLearning[name] {
		return StatusExperimentalLearning
	}

	st, _ := a.cat.Status(name)
	if st == StatusImplemented {
		if exportedOnly[name] {
			return StatusExported
		}

		if declines(name) {
			return StatusPartial
		}
	}

	return st
}

// declines reports whether the window painter leaves the property out.
func declines(name string) bool {
	return noPaint[name] || painterDeclines[name] || painterDeclines[trimWebkit(name)] || opOnly[name] || pictureMatchesControl(name)
}

// pictureMatchesControl reports whether the row's own readout found the demo
// identical to the control, with nothing exported to the host. Such a row
// shows no effect in the picture, so it cannot wear the implemented badge.
func pictureMatchesControl(name string) bool {
	v, ok := readoutCache.Load(name)
	out, _ := v.(string)

	return ok && strings.HasSuffix(out, "=> same layout and paint as the control")
}

func trimWebkit(name string) string {
	const prefix = "-webkit-"
	if len(name) > len(prefix) && name[:len(prefix)] == prefix {
		return name[len(prefix):]
	}

	return name
}
