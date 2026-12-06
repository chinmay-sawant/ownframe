package main

import (
	"fmt"
	"html"
	"math"
	"strings"
)

// This file draws a speechPlan as HTML boxes. Every size and colour comes
// from the plan, so changing the style of the sample element changes the
// picture. Boxes carry ids so tests can read them from the display list.

const (
	// speechPxPerMs is the timeline scale: one second is 50px.
	speechPxPerMs    = 0.05
	speechTimelineW  = 320
	speechDurPxPerMs = 0.1 // scale of the spoken-length comparison: one second is 100px
	speechMeterW     = 200
	speechHzMax      = 400 // the pitch scale runs 0 to 400 Hz
	speechHzPx       = 0.6 // at 0.6px per Hz
	speechHzW        = 240 // speechHzMax * speechHzPx
	speechBarH       = 12
	speechBarSlot    = 16 // height of a bar row; a bar centers inside it
	speechCueMinH    = 3
	speechRateMax    = 2.0 // the rate meter is full at twice normal speed
	speechHzStep     = 100
	speechVolumeHot  = 90 // volume above this is drawn red
	speechVolumeWarm = 70 // volume above this is drawn amber
	speechKnobW      = 12 // width of the balance marker
	speechBalSpan    = 200
	speechCenterPad  = 2
	speechBalZones   = 3 // left, center, right
	speechStressBase = 4
	speechStressStep = 6

	speechColorPause = "#64748b"
	speechColorCue   = "#f59e0b"
	speechColorRest  = "#0ea5e9"
	speechColorText  = "#4f46e5"
	speechColorOff   = "#cbd5e1"
	speechColorPitch = "#7c3aed"
	speechColorBand  = "#c4b5fd"
)

// speechViewCSS is shared by every row of the tab.
const speechViewCSS = `<style>` +
	`.sp-case{position:relative;margin:0 0 8px 0;padding:6px 8px;border:1px solid #e2e8f0;border-radius:6px;background:#fff}` +
	`.sp-cap{display:flex;align-items:center;font-family:monospace;font-size:11px;color:#334155;margin:0 0 4px 0}` +
	`.sp-captxt{flex:1 1 auto;min-width:0}` +
	`.sp-on{border:1px solid #e11d48;background:#fff1f2}` +
	`.sp-head{position:absolute;left:109px;top:22px;bottom:4px;width:2px;background:#e11d48;visibility:hidden}` +
	`.sp-head-on{visibility:visible}` +
	`.sp-src{padding:3px 8px;background:#fefce8;border:1px solid #fde047;font-size:12px;margin:0 0 4px 0}` +
	`.sp-kid{margin:3px 0 0 18px;padding:2px 6px;background:#fef9c3;border:1px dashed #facc15;font-size:11px}` +
	`.sp-sub{display:flex;align-items:center;font-size:11px;color:#475569;margin:6px 0 2px 0}` +
	`.sp-row{display:flex;align-items:center;margin:1px 0;min-height:16px}` +
	`.sp-lbl{flex:0 0 auto;width:100px;font-family:monospace;font-size:11px;color:#334155}` +
	`.sp-track{flex:0 0 auto;height:16px;background:#f1f5f9;border-radius:3px;overflow:hidden}` +
	`.sp-val{flex:1 1 auto;min-width:0;margin-left:8px;font-family:monospace;font-size:11px;color:#0f5132}` +
	`.sp-tick{flex:0 0 auto;box-sizing:border-box;border-left:1px solid #94a3b8;padding-left:2px;font-size:9px;color:#64748b}` +
	`.sp-chip{display:inline-block;padding:2px 8px;margin:2px 4px 2px 0;border-radius:10px;font-family:monospace;font-size:11px}` +
	`.sp-off{color:#94a3b8;text-decoration:line-through}` +
	`.sp-status{display:flex;align-items:center;margin:0 0 6px 0;padding:3px 8px;background:#eef2ff;border:1px solid #c7d2fe;border-radius:6px}` +
	`.sp-engine{flex:1 1 auto;min-width:0;height:26px;overflow:hidden;font-size:11px;color:#312e81}` +
	`.sp-play{display:block;flex:0 0 auto;margin:0 0 0 8px;padding:0 10px;border-radius:3px;background:#4f46e5;color:#fff;font-size:10px;line-height:13px;font-weight:bold}` +
	`.sp-play-off{background:#cbd5e1;color:#64748b}` +
	`.sp-stop{margin:0 0 0 8px;background:#be123c}` +
	`</style>`

// speechView draws one aspect of a plan. id prefixes every box id.
type speechView func(id string, p speechPlan) string

func spRow(label string, trackW int, track, val string) string {
	return fmt.Sprintf(`<div class="sp-row"><div class="sp-lbl">%s</div>`+
		`<div class="sp-track" style="width:%dpx">%s</div><div class="sp-val">%s</div></div>`,
		html.EscapeString(label), trackW, track, html.EscapeString(val))
}

func spBar(id string, offset, w float64, color string, h int) string {
	return fmt.Sprintf(`<div id="%s" style="margin-left:%.1fpx;margin-top:%dpx;width:%.1fpx;height:%dpx;background:%s;border-radius:2px"></div>`,
		id, offset, (speechBarSlot-h)>>1, w, h, color)
}

// spMeter is one row with a bar filled to frac of the track.
func spMeter(id, label string, frac float64, color, val string, trackW int) string {
	frac = math.Min(math.Max(frac, 0), 1)

	return spRow(label, trackW, spBar(id, 0, frac*float64(trackW), color, speechBarH), val)
}

func speechMs(ms float64) string { return fmt.Sprintf("%.0f ms", ms) }

// speechGapText names a pause or rest value with its length.
func speechGapText(g speechGap) string {
	if !g.Set {
		return "unset, 0 ms"
	}

	if _, kw := speechStrengthMs[g.Raw]; kw {
		return fmt.Sprintf("%s = %s", g.Raw, speechMs(g.Ms))
	}

	return speechMs(g.Ms)
}

func speechCueText(c speechCue) string {
	if !c.Set {
		return "none"
	}

	if c.HasDB {
		return fmt.Sprintf("%s %+.0f dB", c.Name, c.DB)
	}

	return c.Name + " 0 dB"
}

// speechCueHeight is the bar height of a cue: 12px at 0 dB, 1px per dB.
func speechCueHeight(c speechCue) int {
	return int(math.Min(math.Max(float64(speechBarH)+c.DB, speechCueMinH), speechBarSlot))
}

// speechTimelineView lays the plan out in time, in the order CSS Speech
// speaks it: pause-before, cue-before, rest-before, the text, rest-after,
// cue-after, pause-after. A pause is outside the cues, a rest inside.
func speechTimelineView(id string, p speechPlan) string {
	type seg struct {
		key, label, val, color string
		ms                     float64
		h                      int
	}

	gap := func(key, label string, g speechGap, color string) seg {
		ms := g.Ms
		if !p.Spoken {
			ms = 0
		}

		val := speechGapText(g)
		if !p.Spoken {
			val = "skipped"
		}

		return seg{key: key, label: label, val: val, color: color, ms: ms, h: speechBarH}
	}

	cue := func(key, label string, c speechCue) seg {
		s := seg{key: key, label: label, val: speechCueText(c), color: speechColorCue, h: speechCueHeight(c)}
		if c.Set && p.Spoken {
			s.ms = speechCueMs
		}

		if !p.Spoken {
			s.val = "skipped"
		}

		return s
	}

	text := seg{key: "text", label: "spoken text", color: speechColorText, ms: p.TextMs, h: speechBarH,
		val: fmt.Sprintf("%s at rate x%.2f", speechMs(p.TextMs), p.Rate)}
	if !p.Spoken {
		text.val = "skipped (speak: " + p.Speak + ")"
	}

	segs := []seg{
		gap("pause-before", "pause-before", p.PauseBefore, speechColorPause),
		cue("cue-before", "cue-before", p.CueBefore),
		gap("rest-before", "rest-before", p.RestBefore, speechColorRest),
		text,
		gap("rest-after", "rest-after", p.RestAfter, speechColorRest),
		cue("cue-after", "cue-after", p.CueAfter),
		gap("pause-after", "pause-after", p.PauseAfter, speechColorPause),
	}

	total := 0.0
	for _, s := range segs {
		total += s.ms
	}

	var b strings.Builder

	b.WriteString(speechRuler(id, total))

	at := 0.0

	for _, s := range segs {
		w := s.ms * speechPxPerMs
		b.WriteString(spRow(s.label, speechTimelineW, spBar(id+"-seg-"+s.key, at, w, s.color, s.h), s.val))

		at += w
	}

	return b.String()
}

// speechRuler is the time axis, one tick per second, with the total length.
func speechRuler(id string, totalMs float64) string {
	var b strings.Builder

	for s := 0; s < 6; s++ {
		fmt.Fprintf(&b, `<div class="sp-tick" style="width:%.0fpx">%ds</div>`, speechMsPerSec*speechPxPerMs, s)
	}

	return fmt.Sprintf(`<div class="sp-row"><div class="sp-lbl">time</div><div style="display:flex;width:%dpx">%s</div>`+
		`<div id="%s-total" class="sp-val">total %.2f s</div></div>`,
		speechTimelineW, b.String(), id, totalMs/speechMsPerSec)
}

// speechLengthView compares the spoken text at normal rate with the plan:
// voice-rate and voice-duration change the second bar and not the first.
func speechLengthView(id string, p speechPlan) string {
	base := p.BaseMs
	if !p.Spoken {
		base = 0
	}

	durVal := "from rate"
	if p.DurationSet {
		durVal = "voice-duration"
	}

	return spRow("normal rate", speechTimelineW, spBar(id+"-len-base", 0, base*speechDurPxPerMs, speechColorOff, speechBarH), speechMs(base)) +
		spRow("this plan", speechTimelineW, spBar(id+"-len-plan", 0, p.TextMs*speechDurPxPerMs, speechColorText, speechBarH),
			fmt.Sprintf("%s, %s", speechMs(p.TextMs), durVal))
}

// speechRateView is the speed multiplier as a meter that tops out at x2.
func speechRateView(id string, p speechPlan) string {
	color := speechColorText
	if !p.RateSet {
		color = speechColorOff
	}

	val := fmt.Sprintf("x%.2f", p.Rate)
	if !p.RateSet {
		val += " (unset: normal)"
	}

	return spMeter(id+"-rate", "voice-rate", p.Rate/speechRateMax, color, val, speechMeterW)
}

// speechPitchView draws the pitch as a bar and the range as a band on the same
// 0 to 400 Hz scale, the band centred on the pitch.
func speechPitchView(id string, p speechPlan) string {
	pitchColor, bandColor := speechColorPitch, speechColorBand
	if !p.PitchSet {
		pitchColor = speechColorOff
	}

	if !p.RangeSet {
		bandColor = "#e2e8f0"
	}

	pitch := math.Min(p.Pitch, speechHzMax) * speechHzPx
	lo := math.Min(math.Max(p.Pitch-p.Range/2, 0), speechHzMax) * speechHzPx
	hi := math.Min(p.Pitch+p.Range/2, speechHzMax) * speechHzPx

	var ticks strings.Builder

	for hz := 0; hz < speechHzMax; hz += speechHzStep {
		fmt.Fprintf(&ticks, `<div class="sp-tick" style="width:%.0fpx">%d Hz</div>`, speechHzStep*speechHzPx, hz)
	}

	pv, rv := fmt.Sprintf("%.0f Hz", p.Pitch), fmt.Sprintf("%.0f Hz wide", p.Range)
	if !p.PitchSet {
		pv += " (unset: medium)"
	}

	if !p.RangeSet {
		rv += " (unset: medium)"
	}

	return fmt.Sprintf(`<div class="sp-row"><div class="sp-lbl">scale</div><div style="display:flex;width:%dpx">%s</div></div>`, speechHzW, ticks.String()) +
		spRow("voice-pitch", speechHzW, spBar(id+"-pitch", 0, pitch, pitchColor, speechBarH), pv) +
		spRow("voice-range", speechHzW, spBar(id+"-range", lo, hi-lo, bandColor, speechBarH), rv)
}

// speechVolumeView is the loudness as a meter with the keyword steps marked.
func speechVolumeView(id string, p speechPlan) string {
	color := "#16a34a"

	switch {
	case !p.VolumeSet:
		color = speechColorOff
	case p.Volume > speechVolumeHot:
		color = "#dc2626"
	case p.Volume > speechVolumeWarm:
		color = "#f59e0b"
	}

	var ticks strings.Builder

	keys := []string{"x-soft", "soft", "medium", "loud", "x-loud"}

	for _, k := range keys {
		fmt.Fprintf(&ticks, `<div class="sp-tick" style="width:%dpx;text-align:right;border-left:0;border-right:1px solid #94a3b8;padding-right:2px">%s</div>`, speechMeterW/len(keys), k)
	}

	val := fmt.Sprintf("%.0f%% of full scale", p.Volume)
	if !p.VolumeSet {
		val += " (unset: medium)"
	}

	return spMeter(id+"-vol", "voice-volume", p.Volume/speechPercent, color, val, speechMeterW) +
		fmt.Sprintf(`<div class="sp-row"><div class="sp-lbl"></div><div style="display:flex;width:%dpx">%s</div></div>`, speechMeterW, ticks.String())
}

// speechBalanceView puts a marker on a left to right track and shows the gain
// each stereo channel keeps.
func speechBalanceView(id string, p speechPlan) string {
	pos := (p.Balance + speechBalanceLimit) / speechBalSpan * (speechMeterW - speechKnobW)
	color := "#0d9488"

	if !p.BalanceSet {
		color = speechColorOff
	}

	left, right := 1.0, 1.0
	if p.Balance > 0 {
		left = 1 - p.Balance/speechBalanceLimit
	} else {
		right = 1 + p.Balance/speechBalanceLimit
	}

	val := fmt.Sprintf("%+.0f", p.Balance)
	if !p.BalanceSet {
		val += " (unset: center)"
	}

	third := speechMeterW / speechBalZones

	axis := fmt.Sprintf(`<div class="sp-row"><div class="sp-lbl"></div><div style="display:flex;width:%dpx;font-size:9px;color:#64748b">`+
		`<div style="width:%dpx">left</div><div style="width:%dpx;text-align:center">center</div>`+
		`<div style="width:%dpx;text-align:right">right</div></div></div>`, speechMeterW, third, third+speechCenterPad, third-speechCenterPad)

	return spRow("voice-balance", speechMeterW, spBar(id+"-bal", pos, speechKnobW, color, speechBarH), val) + axis +
		spMeter(id+"-bal-left", "left channel", left, "#0ea5e9", fmt.Sprintf("%.0f%%", left*speechPercent), speechMeterW) +
		spMeter(id+"-bal-right", "right channel", right, "#f97316", fmt.Sprintf("%.0f%%", right*speechPercent), speechMeterW)
}

// speechStressView shows the accent height of voice-stress and a word styled
// by it.
func speechStressView(id string, p speechPlan) string {
	level := speechStressLevel[p.Stress]
	h := speechStressBase + level*speechStressStep

	size, weight, color := 12, "normal", "#0f172a"

	switch p.Stress {
	case "none":
		color = "#94a3b8"
	case "reduced":
		size, color = 11, "#64748b"
	case "moderate":
		weight = "bold"
	case "strong":
		size, weight = 16, "bold"
	}

	accent := speechColorPitch
	if !p.StressSet {
		accent = speechColorOff
	}

	val := p.Stress
	if !p.StressSet {
		val += " (unset)"
	}

	return fmt.Sprintf(`<div class="sp-row" style="align-items:flex-end;min-height:30px"><div class="sp-lbl">voice-stress</div>`+
		`<div id="%s-accent" style="width:22px;height:%dpx;background:%s;border-radius:2px"></div>`+
		`<div id="%s-word" style="margin-left:10px;font-size:%dpx;font-weight:%s;color:%s">%s</div>`+
		`<div class="sp-val">%s, accent %d of 4</div></div>`,
		id, h, accent, id, size, weight, color, html.EscapeString(speechStressWord(p.Text)), html.EscapeString(val), level)
}

// speechStressWord is the word the stress view draws: the longest word of the
// sample, which for "I never said that" is "never".
func speechStressWord(text string) string {
	best := ""

	for _, w := range strings.Fields(text) {
		w = strings.Trim(w, ".,!?;:")
		if len([]rune(w)) > len([]rune(best)) {
			best = w
		}
	}

	return best
}

// speechFamilyView draws each voice-family entry as a chip. The first entry
// is the voice a host tries first; the rest are fallbacks.
func speechFamilyView(id string, p speechPlan) string {
	if len(p.Family) == 0 {
		return `<div class="sp-row"><div class="sp-lbl">voice-family</div>` +
			fmt.Sprintf(`<span id="%s-voice-0" class="sp-chip" style="background:#e2e8f0;color:#64748b">unset: host default voice</span></div>`, id)
	}

	colors := map[string]string{
		"named": "#c7d2fe", "male": "#bfdbfe", "female": "#fbcfe8", "neutral": "#e5e7eb", "preserve": "#fde68a",
	}

	var b strings.Builder

	b.WriteString(`<div class="sp-row"><div class="sp-lbl">voice-family</div>`)

	for i, v := range p.Family {
		role, text := "fallback", html.EscapeString(v.Text)
		border := "1px solid #cbd5e1"

		if i == 0 {
			role, border = "first choice", "2px solid #1e293b"
		}

		fmt.Fprintf(&b, `<span id="%s-voice-%d" class="sp-chip" style="background:%s;border:%s">%d. %s (%s, %s)</span>`,
			id, i, colors[v.Kind], border, i+1, text, v.Kind, role)
	}

	b.WriteString(`</div>`)

	return b.String()
}

// speechSpeakView shows whether the sample is spoken. speak: auto follows
// the screen (a hidden box is silent), always speaks it anyway, never skips it.
func speechSpeakView(id string, p speechPlan) string {
	chip, class := "spoken", "background:#bbf7d0;color:#14532d"
	textClass := ""

	if !p.Spoken {
		chip, class, textClass = "skipped", "background:#fecaca;color:#7f1d1d", ` class="sp-off"`
	}

	why := fmt.Sprintf("speak: %s", p.Speak)
	if p.Hidden {
		why += ", box hidden on screen"
	}

	return fmt.Sprintf(`<div class="sp-row"><div class="sp-lbl">speak</div>`+
		`<span id="%s-speak-state" class="sp-chip" style="%s">%s</span>`+
		`<span id="%s-speak-text"%s style="font-size:12px">%s</span><div class="sp-val">%s</div></div>`,
		id, class, chip, id, textClass, html.EscapeString(p.Text), html.EscapeString(why))
}

// speechSpeakAsView lists what the engine would say for the speak-as sentence.
func speechSpeakAsView(id string, p speechPlan) string {
	colors := map[string]string{
		"word": "#dbeafe", "letter": "#fde68a", "number": "#bbf7d0", "digit": "#fbcfe8",
		"punct": "#e9d5ff", "pause": "#e2e8f0",
	}

	var b strings.Builder

	fmt.Fprintf(&b, `<div class="sp-row"><div class="sp-lbl">says</div><div style="display:flex;flex-wrap:wrap;width:480px">`)

	for i, t := range speechTokens(speechSpeakAsText, p.SpeakAs) {
		fmt.Fprintf(&b, `<span id="%s-tok-%d" class="sp-chip" style="background:%s" data-kind="%s">%s</span>`,
			id, i, colors[t.Kind], t.Kind, html.EscapeString(t.Text))
	}

	b.WriteString(`</div></div>`)

	return b.String()
}
