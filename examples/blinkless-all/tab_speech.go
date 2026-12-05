package main

import (
	"context"
	"fmt"
	"html"
	"strings"
)

// speechCase is one example in a row: a sample element with a style, the
// views of its plan, and optionally a nested child.
type speechCase struct {
	ID    string
	Title string
	Style string
	// Text is the spoken sample, speechSampleText when empty.
	Text string
	// Child adds a nested element. ChildStyle is its own style, empty to
	// inherit only.
	Child      bool
	ChildStyle string
	// Hidden draws the sample with visibility:hidden, so speak: auto stays
	// silent for it and speak: always speaks it anyway.
	Hidden bool
	Views  []speechView
	// Scale is how many pixels one millisecond of sound is wide in the views,
	// so the playhead moves with the bars. Zero is the timeline's speechPxPerMs.
	Scale float64
}

// speechTab is the "Speech and aural CSS" tab: 19 properties. The engine
// exports their values; this tab draws them as a visual speech plan and its
// Play buttons say the plan through the voice of the machine (sp).
func speechTab(sp *speechSession) Tab {
	t := Tab{ID: "speech", Title: "Speech and aural", Props: []Prop{
		{Name: "cue",
			Covers: []string{"cue-before", "cue-after"},
			Note: "Plays an audio file before and after the element; the shorthand sets cue-before and cue-after, and one value is used for both. Neither inherits." +
				listenNote,
			Description: "cue: <'cue-before'> <'cue-after'>?  with each cue as url(...) [decibels] or none. The bar height shows the cue volume: 1 px per dB around a 12 px bar.",
			Validate: "In each box the amber bar is a cue. Control: no cue, no bar. cue:url(in.wav) -6dB url(out.wav): a short low bar before the text and a full bar after. The cue-before and cue-after boxes light only their own side. " +
				"cue:url(beep.wav) puts the same cue on both sides. In the last box the nested child has no cue because cue does not inherit.",
			Demo: demoSpeechRow(sp, "cue", []string{"cue", "cue-before", "cue-after"})},
		{Name: "pause",
			Covers: []string{"pause-before", "pause-after"},
			Note: "Silence outside the cues, before and after the element; the shorthand sets pause-before and pause-after. Neither inherits." +
				listenNote,
			Description: "pause: <'pause-before'> <'pause-after'>?  with each value a time, or none, x-weak, weak, medium, strong, x-strong. Keywords are drawn as 0, 250, 500, 750, 1000 and 1250 ms.",
			Validate: "Grey bars are pauses. Control: no gap. pause:200ms strong: a 10 px bar before (200 ms) and a 50 px bar after (strong = 1000 ms; the ruler is 50 px per second). " +
				"pause-before:x-strong and pause-after:weak each draw one side. pause:1s gives the same 50 px on both sides. The nested child in the second box keeps no pause, since pause does not inherit.",
			Demo: demoSpeechRow(sp, "pause", []string{"pause", "pause-before", "pause-after"})},
		{Name: "rest",
			Covers: []string{"rest-before", "rest-after"},
			Note: "Silence inside the cues, hugging the spoken text; the shorthand sets rest-before and rest-after. Neither inherits." +
				listenNote,
			Description: "rest: <'rest-before'> <'rest-after'>?  with the same values as pause. Blue bars are rests.",
			Validate: "Blue bars are rests. rest:100ms weak: a 5 px bar before and a 25 px bar after. rest-before:medium and rest-after:500ms draw one side. " +
				"The last box sets pause, cue and rest together so you can read the speaking order: pause (grey) outside, cue (amber) next, rest (blue) closest to the text. The nested child has no rest.",
			Demo: demoSpeechRow(sp, "rest", []string{"rest", "rest-before", "rest-after"})},
		{Name: "speak",
			Note: "Chooses whether the element is spoken at all: auto follows the screen, never skips it and its descendants, always speaks it even when it is hidden. Inherits." +
				listenNote,
			Description: "speak: auto | never | always. A skipped element also drops its pauses, rests and cues from the plan.",
			Validate: "Green chip with a dark text = spoken; red chip with struck-through grey text = skipped. Control (auto, visible): spoken. speak:never: skipped, and the timeline has no bars. " +
				"Two boxes are hidden on screen with visibility:hidden: auto stays silent, always still speaks. In the last box the parent is never but the nested child sets always, so the child is spoken.",
			Demo: demoSpeechRow(sp, "speak", []string{"speak"})},
		{Name: "speak-as",
			Note: "Chooses how text is pronounced: spell words out letter by letter, read numbers digit by digit, and name or drop punctuation. Inherits." +
				listenNote,
			Description: "speak-as: normal | spell-out || digits || [ literal-punctuation | no-punctuation ]. The chips are what a speech engine would say for the sentence \"" + speechSpeakAsText + "\".",
			Validate: "Read the chips left to right. normal: words, the number as one value (5,550,142) and a grey pause chip for each mark. spell-out: yellow letters C A L L and O K. digits: pink digits 5 5 5 0 1 4 2. " +
				"literal-punctuation: purple chips name the comma and exclamation mark. no-punctuation: no pause chips at all. The last box inherits spell-out digits into its nested child.",
			Demo: demoSpeechRow(sp, "speak-as", []string{"speak-as"})},
		{Name: "voice-family",
			Note: "Lists the voices to try, first choice first: quoted names, or generic voices such as female or old male 2; preserve keeps the voice in use. Inherits." +
				listenNote,
			Description: "voice-family: [ <name> | <generic-voice> ]# | preserve. Each chip is one entry; the first has the heavy outline.",
			Validate: "One chip per entry, numbered in order. 'Announcer', female 2: an indigo named voice first, a pink generic voice as fallback. old male 3 is blue. preserve is a single yellow chip. " +
				"Control shows the host default. The nested child in the last box shows the same chips because voice-family inherits.",
			Demo: demoSpeechRow(sp, "voice-family", []string{"voice-family"})},
		{Name: "voice-balance",
			Note: "Places the voice between the left and right speaker: -100 is all left, 0 centre, 100 all right; leftwards and rightwards shift 20 from the inherited value. Inherits." +
				listenNote,
			Description: "voice-balance: <number> | left | center | right | leftwards | rightwards. The marker sits on a left to right track; the two meters are the gain each channel keeps.",
			Validate: "Control: marker in the middle, both channels 100%. left: marker at the far left, right channel 0%. -40: marker left of centre, right channel 60%. 70: marker right, left channel 30%. " +
				"leftwards and rightwards sit 20 either side of centre. The nested child in the last box has the same marker: it inherits.",
			Demo: demoSpeechRow(sp, "voice-balance", []string{"voice-balance"})},
		{Name: "voice-duration",
			Note: "Sets how long the element's text takes to speak, whatever the voice-rate. auto leaves the length to the rate. Does not inherit." +
				listenNote,
			Description: "voice-duration: auto | <time>. The grey bar is the text at normal rate; the blue bar is this plan, both at 100 px per second.",
			Validate: "Control (auto): both bars are 1360 ms (17 characters at 80 ms). voice-duration:2s stretches the blue bar to 200 px; 400ms shrinks it to 40 px; the grey bar never moves. " +
				"voice-duration:1s with voice-rate:fast still ends at 1000 ms, because the duration wins over the rate. The nested child of the last box is back to auto: it does not inherit.",
			Demo: demoSpeechRow(sp, "voice-duration", []string{"voice-duration"})},
		{Name: "voice-pitch",
			Note: "Sets the base pitch of the voice, as a keyword, an offset in Hz, semitones or percent, or an absolute frequency. Inherits." +
				listenNote,
			Description: "voice-pitch: <frequency> && absolute | [ x-low | low | medium | high | x-high ] || [ <frequency> | <semitones> | <percentage> ]. Keywords are 100, 150, 200, 260 and 340 Hz; +2st multiplies by 2^(2/12); 20% scales by 1.2.",
			Validate: "The violet bar ends at the pitch on a 0 to 400 Hz scale. Control: grey 200 Hz (medium). x-low 100 Hz, high 260 Hz, 220Hz absolute 220 Hz, medium +4st about 252 Hz, low 50% 225 Hz. " +
				"The nested child in the last box has the same bar: it inherits.",
			Demo: demoSpeechRow(sp, "voice-pitch", []string{"voice-pitch"})},
		{Name: "voice-range",
			Note: "Sets how far the pitch may wander around voice-pitch: a wide range is lively, a narrow one monotone. Inherits." +
				listenNote,
			Description: "voice-range: same grammar as voice-pitch. Keywords are 20, 50, 100, 150 and 200 Hz of spread. The pale band is the range, centred on the pitch bar's end.",
			Validate: "The pale violet band is the range. Control: grey 100 Hz band. voice-range:x-low is a narrow 20 Hz band, high is 150 Hz wide, 60Hz absolute is 60 Hz, medium +50% is 150 Hz. " +
				"With voice-pitch:high the band sits further right. The nested child in the last box has the same band: it inherits.",
			Demo: demoSpeechRow(sp, "voice-range", []string{"voice-range", "voice-pitch"})},
		{Name: "voice-rate",
			Note: "Sets the speaking speed; the text takes less time at a higher rate. Inherits." +
				listenNote,
			Description: "voice-rate: [ normal | x-slow | slow | medium | fast | x-fast ] || <percentage>. Keywords are x0.5, x0.75, x1, x1.5 and x2; a percentage scales the keyword, so fast 120% is x1.8.",
			Validate: "The meter shows the speed multiplier and the blue bar is how long the 17 character text takes (1360 ms at x1). x-slow doubles the bar to 2720 ms, fast cuts it to 907 ms, x-fast to 680 ms, " +
				"fast 120% to 756 ms, 80% grows it to 1700 ms. The grey bar never moves. The nested child in the last box has the same rate and the same bar length for its own text.",
			Demo: demoSpeechRow(sp, "voice-rate", []string{"voice-rate"})},
		{Name: "voice-stress",
			Note: "Sets how strongly accents are placed in the speech: none flat, reduced soft, normal, moderate or strong emphasis. Inherits." +
				listenNote,
			Description: "voice-stress: normal | strong | moderate | none | reduced. The bar is the accent height (none 0 to strong 4) and the word is styled to match.",
			Validate: "The bar grows with the stress: none 4 px, reduced 10, normal 16, moderate 22, strong 28. The word turns pale grey for none, small grey for reduced, bold for moderate and large bold for strong. " +
				"The control (unset) draws a grey normal bar. The nested child in the last box has the same bar: it inherits.",
			Demo: demoSpeechRow(sp, "voice-stress", []string{"voice-stress"})},
		{Name: "voice-volume",
			Note: "Sets how loud the voice is: silent, a keyword from x-soft to x-loud, and an optional decibel offset. Inherits." +
				listenNote,
			Description: "voice-volume: silent | [ x-soft | soft | medium | loud | x-loud ] || <decibel>. Keywords are 20, 40, 60, 80 and 100 percent of full scale; every dB adds or removes 2 percent.",
			Validate: "The meter fills to the volume: silent 0, x-soft 40 px of the 200 px track, loud 160 px (amber), x-loud full width (red), medium -6dB 96 px, +6dB alone 144 px. The control is a grey medium meter at 120 px. " +
				"The nested child in the last box has the same meter: it inherits.",
			Demo: demoSpeechRow(sp, "voice-volume", []string{"voice-volume"})},
	}, Head: func() string { return navHeadCSS + speechViewCSS }}

	// Every row says what its Play button makes of the property and how to
	// check it by ear, after what the picture shows.
	for i := range t.Props {
		name := t.Props[i].Name
		t.Props[i].Description += speechHeard[name]
		t.Props[i].Validate += speechListen[name]
	}

	return t
}

// scale is the width of a millisecond of sound in the views of the case.
func (c speechCase) scale() float64 {
	if c.Scale > 0 {
		return c.Scale
	}

	return speechPxPerMs
}

func (c speechCase) text() string {
	if c.Text != "" {
		return c.Text
	}

	return speechSampleText
}

// speechSource is the sample element of a case, with its nested child.
func speechSource(c speechCase) string {
	style := c.Style
	if c.Hidden {
		style += ";visibility:hidden"
	}

	kid := ""
	if c.Child {
		kid = fmt.Sprintf(`<div id="%s-child" class="sp-kid" style="%s">%s</div>`, c.ID, html.EscapeString(c.ChildStyle), speechChildText)
	}

	return fmt.Sprintf(`<div id="%s" class="sp-src" style="%s">%s%s</div>`, c.ID, html.EscapeString(style), c.text(), kid)
}

// speechPlans reads the exported values of a case's elements: the sample
// element and, when there is one, the nested child.
func speechPlans(c speechCase, m navModel) (plan speechPlan, child *speechPlan, ok bool) {
	i := m.ByID(c.ID)
	if i < 0 {
		return speechPlan{}, nil, false
	}

	d := m.Items[i].Declared
	plan = speechPlanOf(d, nil, c.Hidden, c.text())

	if c.Child {
		if j := m.ByID(c.ID + "-child"); j >= 0 {
			kid := speechPlanOf(m.Items[j].Declared, d, c.Hidden, speechChildText)
			child = &kid
		}
	}

	return plan, child, true
}

// speechCaseHTML is one case's caption, sample and views, drawn from the
// plans the engine exported for it.
func speechCaseHTML(c speechCase, m navModel, sp *speechSession) string {
	plan, child, ok := speechPlans(c, m)
	if !ok {
		return resLine("box %q missing", c.ID)
	}

	var b strings.Builder

	fmt.Fprintf(&b, `<div id="%s-case" class="sp-case"><div class="sp-cap"><div class="sp-captxt">%s</div>%s</div>%s`,
		c.ID, html.EscapeString(c.Title), speechPlayButton(c.ID, "Play", sp), speechSource(c))

	for _, v := range c.Views {
		b.WriteString(v(c.ID, plan))
	}

	if child != nil {
		b.WriteString(`<div class="sp-sub"><div class="sp-captxt">The nested child, from its own exported values:</div>` +
			speechPlayButton(c.ID+"-child", "Play child", sp) + `</div>`)

		for _, v := range c.Views {
			b.WriteString(v(c.ID+"-child", *child))
		}
	}

	// The playhead: a red line that sweeps across the case while its sound plays.
	fmt.Fprintf(&b, `<div id="%s-head" class="sp-head"></div></div>`, c.ID)

	return b.String()
}

// speechLayout lays the sources of cases out and returns the model the views
// are drawn from.
func speechLayout(ctx context.Context, cases []speechCase) (navModel, error) {
	var b strings.Builder

	for _, c := range cases {
		b.WriteString(speechSource(c))
	}

	return navLayout(ctx,
		`<!DOCTYPE html><html><body style="margin:0;font-size:14px">`+b.String()+`</body></html>`, navDemoWidth)
}

// speechRowHTML is a whole row: every case, then one readout of the exported
// values the cases were drawn from.
func speechRowHTML(cases []speechCase, props []string, sp *speechSession) string {
	m0, err := speechLayout(context.Background(), cases)
	if err != nil {
		return "<p>layout failed: " + html.EscapeString(err.Error()) + "</p>"
	}

	var b strings.Builder

	b.WriteString(speechStatusHTML(cases[0].ID, sp))

	for _, c := range cases {
		b.WriteString(speechCaseHTML(c, m0, sp))
	}

	return navShow(b.String(), func(m navModel) string {
		var out strings.Builder

		for _, c := range cases {
			out.WriteString(speechReadout(c, m, props))
		}

		return out.String()
	})
}

// speechReadout lists the exported values of a case under the row.
func speechReadout(c speechCase, m navModel, props []string) string {
	i := m.ByID(c.ID)
	if i < 0 {
		return resLine("box %q missing", c.ID)
	}

	list := func(d map[string]string) string {
		parts := make([]string, 0, len(props))
		for _, p := range props {
			parts = append(parts, fmt.Sprintf("%s=%q", p, d[p]))
		}

		return strings.Join(parts, ", ")
	}

	out := resLine("%s exported: %s", c.ID, list(m.Items[i].Declared))
	if j := m.ByID(c.ID + "-child"); j >= 0 {
		out += resLine("%s-child exported: %s", c.ID, list(m.Items[j].Declared))
	}

	return out
}

func demoSpeechRow(sp *speechSession, row string, props []string) func() string {
	return func() string { return speechRowHTML(speechCases()[row], props, sp) }
}

// speechPlayButton is the Play button of the sample element or nested child
// with that id. It is grey when the machine has no voice.
func speechPlayButton(id, label string, sp *speechSession) string {
	class := "sp-play"
	if !sp.Ready() {
		class += " sp-play-off"
	}

	return fmt.Sprintf(`<div id="%s-play" class="%s" data-action="%s%s">%s</div>`, id, class, speechPrefix, id, label)
}

// speechBalanceFirst is the first example of the voice-balance row, which also
// carries the stereo check button.
const speechBalanceFirst = "sp-bal-0"

// speechStatusHTML is the line above the first box of a row: the voice found
// on this machine and the button that stops it. id is the first box of the row.
func speechStatusHTML(id string, sp *speechSession) string {
	stereo := ""
	if id == speechBalanceFirst {
		stereo = fmt.Sprintf(`<div id="%s-stereo" class="sp-play" data-action="%s:%s">Check L/R</div>`, id, speechStereoAction, id)
	}

	return fmt.Sprintf(`<div class="sp-status"><div id="%s-engine" class="sp-engine">%s</div>%s`+
		`<div id="%s-stop" class="sp-play sp-stop" data-action="%s:%s">Stop</div></div>`,
		id, html.EscapeString(sp.Status()), stereo, id, speechStopAction, id)
}

// speechCases are the examples of every row, by property name. The first case
// of a row is the control, with the property unset.
func speechCases() map[string][]speechCase {
	rows := speechCaseTable()

	for row, cases := range rows {
		for i := range cases {
			if cases[i].Text == "" {
				cases[i].Text = speechPhrase(row)
			}
		}
	}

	return rows
}

// speechPhrases is the short sample every row says, by property name. Each is
// 17 characters, like speechSampleText, so every row keeps the 1360 ms of text
// its numbers and descriptions are written for. A row says one phrase in all its
// boxes, so the boxes differ only in the property under test.
//
//nolint:gochecknoglobals // read-only text table of the demo
var speechPhrases = map[string]string{
	"cue":            "Dinner is served.",
	"pause":          "On your marks, go",
	"rest":           "Breathe in, relax",
	"speak":          "The door is open.",
	"voice-family":   "Good morning, all",
	"voice-balance":  "Hello, over here!",
	"voice-duration": "Time waits for us",
	"voice-pitch":    "How high can I go",
	"voice-range":    "Up and down again",
	"voice-rate":     "The fox ran away.",
	"voice-stress":   "I never said that",
	"voice-volume":   "Is this loud now?",
}

// speechPhrase is the sample of a row, speechSampleText for a row with no phrase of its own.
func speechPhrase(row string) string {
	if p, ok := speechPhrases[row]; ok {
		return p
	}

	return speechSampleText
}

func speechCaseTable() map[string][]speechCase {
	tl := []speechView{speechTimelineView}

	return map[string][]speechCase{
		"cue": {
			{ID: "sp-cue-0", Title: "control: no cue", Views: tl},
			{ID: "sp-cue-1", Title: "cue:url(in.wav) -6dB url(out.wav)", Style: "cue:url(in.wav) -6dB url(out.wav)", Views: tl},
			{ID: "sp-cue-2", Title: "cue-before:url(ding.wav) 3dB  (before only, louder)", Style: "cue-before:url(ding.wav) 3dB", Views: tl},
			{ID: "sp-cue-3", Title: "cue-after:url(done.wav)  (after only)", Style: "cue-after:url(done.wav)", Views: tl},
			{ID: "sp-cue-4", Title: "cue:url(beep.wav)  (one value, both sides) with a nested child", Style: "cue:url(beep.wav)", Child: true, Views: tl},
		},
		"pause": {
			{ID: "sp-pause-0", Title: "control: no pause", Views: tl},
			{ID: "sp-pause-1", Title: "pause:200ms strong  (two values) with a nested child", Style: "pause:200ms strong", Child: true, Views: tl},
			{ID: "sp-pause-2", Title: "pause-before:x-strong", Style: "pause-before:x-strong", Views: tl},
			{ID: "sp-pause-3", Title: "pause-after:weak", Style: "pause-after:weak", Views: tl},
			{ID: "sp-pause-4", Title: "pause:1s  (one value, both sides)", Style: "pause:1s", Views: tl},
		},
		"rest": {
			{ID: "sp-rest-0", Title: "control: no rest", Views: tl},
			{ID: "sp-rest-1", Title: "rest:100ms weak  with a nested child", Style: "rest:100ms weak", Child: true, Views: tl},
			{ID: "sp-rest-2", Title: "rest-before:medium", Style: "rest-before:medium", Views: tl},
			{ID: "sp-rest-3", Title: "rest-after:500ms", Style: "rest-after:500ms", Views: tl},
			{ID: "sp-rest-4", Title: "pause:300ms; cue:url(a.wav); rest:300ms  (the order of all three)", Style: "pause:300ms;cue:url(a.wav);rest:300ms", Views: tl},
		},
		"speak": {
			{ID: "sp-speak-0", Title: "control: speak unset (auto), visible", Views: []speechView{speechSpeakView}},
			{ID: "sp-speak-1", Title: "speak:never with pause:300ms; the whole element is skipped", Style: "speak:never;pause:300ms",
				Views: []speechView{speechSpeakView, speechTimelineView}},
			{ID: "sp-speak-2", Title: "speak:auto on a box hidden with visibility:hidden", Style: "speak:auto", Hidden: true,
				Views: []speechView{speechSpeakView}},
			{ID: "sp-speak-3", Title: "speak:always on the same hidden box", Style: "speak:always", Hidden: true,
				Views: []speechView{speechSpeakView, speechTimelineView}},
			{ID: "sp-speak-4", Title: "speak:never on the parent, speak:always on the nested child (inherits, then overrides)", Style: "speak:never",
				Child: true, ChildStyle: "speak:always", Views: []speechView{speechSpeakView}},
		},
		"speak-as": {
			{ID: "sp-as-0", Text: speechSpeakAsText, Title: "control: speak-as unset (normal)", Views: []speechView{speechSpeakAsView}},
			{ID: "sp-as-1", Text: speechSpeakAsText, Title: "speak-as:spell-out", Style: "speak-as:spell-out", Views: []speechView{speechSpeakAsView}},
			{ID: "sp-as-2", Text: speechSpeakAsText, Title: "speak-as:digits", Style: "speak-as:digits", Views: []speechView{speechSpeakAsView}},
			{ID: "sp-as-3", Text: speechSpeakAsText, Title: "speak-as:literal-punctuation", Style: "speak-as:literal-punctuation", Views: []speechView{speechSpeakAsView}},
			{ID: "sp-as-4", Text: speechSpeakAsText, Title: "speak-as:no-punctuation", Style: "speak-as:no-punctuation", Views: []speechView{speechSpeakAsView}},
			{ID: "sp-as-5", Text: speechSpeakAsText, Title: "speak-as:spell-out digits no-punctuation with a nested child", Style: "speak-as:spell-out digits no-punctuation",
				Child: true, Views: []speechView{speechSpeakAsView}},
		},
		"voice-family": {
			{ID: "sp-fam-0", Title: "control: voice-family unset", Views: []speechView{speechFamilyView}},
			{ID: "sp-fam-1", Title: "voice-family:'Announcer', female 2", Style: "voice-family:'Announcer', female 2", Views: []speechView{speechFamilyView}},
			{ID: "sp-fam-2", Title: "voice-family:old male 3, neutral", Style: "voice-family:old male 3, neutral", Views: []speechView{speechFamilyView}},
			{ID: "sp-fam-3", Title: "voice-family:preserve", Style: "voice-family:preserve", Views: []speechView{speechFamilyView}},
			{ID: "sp-fam-4", Title: "voice-family:'Narrator', male with a nested child", Style: "voice-family:'Narrator', male", Child: true,
				Views: []speechView{speechFamilyView}},
		},
		"voice-balance": {
			{ID: "sp-bal-0", Title: "control: voice-balance unset", Views: []speechView{speechBalanceView}},
			{ID: "sp-bal-1", Title: "voice-balance:left", Style: "voice-balance:left", Views: []speechView{speechBalanceView}},
			{ID: "sp-bal-2", Title: "voice-balance:-40", Style: "voice-balance:-40", Views: []speechView{speechBalanceView}},
			{ID: "sp-bal-3", Title: "voice-balance:70", Style: "voice-balance:70", Views: []speechView{speechBalanceView}},
			{ID: "sp-bal-4", Title: "voice-balance:leftwards", Style: "voice-balance:leftwards", Views: []speechView{speechBalanceView}},
			{ID: "sp-bal-5", Title: "voice-balance:rightwards with a nested child", Style: "voice-balance:rightwards", Child: true,
				Views: []speechView{speechBalanceView}},
		},
		"voice-duration": {
			{ID: "sp-dur-0", Title: "control: voice-duration unset (auto)", Scale: speechDurPxPerMs, Views: []speechView{speechLengthView}},
			{ID: "sp-dur-1", Title: "voice-duration:2s", Style: "voice-duration:2s", Scale: speechDurPxPerMs, Views: []speechView{speechLengthView}},
			{ID: "sp-dur-2", Title: "voice-duration:400ms", Style: "voice-duration:400ms", Scale: speechDurPxPerMs, Views: []speechView{speechLengthView}},
			{ID: "sp-dur-3", Title: "voice-duration:1s; voice-rate:fast  (duration wins)", Style: "voice-duration:1s;voice-rate:fast", Scale: speechDurPxPerMs, Views: []speechView{speechLengthView}},
			{ID: "sp-dur-4", Title: "voice-duration:2s with a nested child (not inherited)", Style: "voice-duration:2s", Child: true, Scale: speechDurPxPerMs, Views: []speechView{speechLengthView}},
		},
		"voice-pitch": {
			{ID: "sp-pitch-0", Title: "control: voice-pitch unset", Views: []speechView{speechPitchView}},
			{ID: "sp-pitch-1", Title: "voice-pitch:x-low", Style: "voice-pitch:x-low", Views: []speechView{speechPitchView}},
			{ID: "sp-pitch-2", Title: "voice-pitch:high", Style: "voice-pitch:high", Views: []speechView{speechPitchView}},
			{ID: "sp-pitch-3", Title: "voice-pitch:220Hz absolute", Style: "voice-pitch:220Hz absolute", Views: []speechView{speechPitchView}},
			{ID: "sp-pitch-4", Title: "voice-pitch:medium +4st", Style: "voice-pitch:medium +4st", Views: []speechView{speechPitchView}},
			{ID: "sp-pitch-5", Title: "voice-pitch:low 50% with a nested child", Style: "voice-pitch:low 50%", Child: true, Views: []speechView{speechPitchView}},
		},
		"voice-range": {
			{ID: "sp-range-0", Title: "control: voice-range unset", Views: []speechView{speechPitchView}},
			{ID: "sp-range-1", Title: "voice-range:x-low", Style: "voice-range:x-low", Views: []speechView{speechPitchView}},
			{ID: "sp-range-2", Title: "voice-range:high", Style: "voice-range:high", Views: []speechView{speechPitchView}},
			{ID: "sp-range-3", Title: "voice-range:60Hz absolute", Style: "voice-range:60Hz absolute", Views: []speechView{speechPitchView}},
			{ID: "sp-range-4", Title: "voice-range:medium +50%; voice-pitch:high  (band moves with the pitch)", Style: "voice-range:medium +50%;voice-pitch:high",
				Views: []speechView{speechPitchView}},
			{ID: "sp-range-5", Title: "voice-range:low with a nested child", Style: "voice-range:low", Child: true, Views: []speechView{speechPitchView}},
		},
		"voice-rate": {
			{ID: "sp-rate-0", Title: "control: voice-rate unset", Scale: speechDurPxPerMs, Views: []speechView{speechRateView, speechLengthView}},
			{ID: "sp-rate-1", Title: "voice-rate:x-slow", Style: "voice-rate:x-slow", Scale: speechDurPxPerMs, Views: []speechView{speechRateView, speechLengthView}},
			{ID: "sp-rate-2", Title: "voice-rate:fast", Style: "voice-rate:fast", Scale: speechDurPxPerMs, Views: []speechView{speechRateView, speechLengthView}},
			{ID: "sp-rate-3", Title: "voice-rate:x-fast", Style: "voice-rate:x-fast", Scale: speechDurPxPerMs, Views: []speechView{speechRateView, speechLengthView}},
			{ID: "sp-rate-4", Title: "voice-rate:fast 120%", Style: "voice-rate:fast 120%", Scale: speechDurPxPerMs, Views: []speechView{speechRateView, speechLengthView}},
			{ID: "sp-rate-5", Title: "voice-rate:80% with a nested child", Style: "voice-rate:80%", Child: true, Scale: speechDurPxPerMs, Views: []speechView{speechRateView, speechLengthView}},
		},
		"voice-stress": {
			{ID: "sp-stress-0", Title: "control: voice-stress unset", Views: []speechView{speechStressView}},
			{ID: "sp-stress-1", Title: "voice-stress:none", Style: "voice-stress:none", Views: []speechView{speechStressView}},
			{ID: "sp-stress-2", Title: "voice-stress:reduced", Style: "voice-stress:reduced", Views: []speechView{speechStressView}},
			{ID: "sp-stress-3", Title: "voice-stress:moderate", Style: "voice-stress:moderate", Views: []speechView{speechStressView}},
			{ID: "sp-stress-4", Title: "voice-stress:strong with a nested child", Style: "voice-stress:strong", Child: true, Views: []speechView{speechStressView}},
		},
		"voice-volume": {
			{ID: "sp-volume-0", Title: "control: voice-volume unset", Views: []speechView{speechVolumeView}},
			{ID: "sp-volume-1", Title: "voice-volume:silent", Style: "voice-volume:silent", Views: []speechView{speechVolumeView}},
			{ID: "sp-volume-2", Title: "voice-volume:x-soft", Style: "voice-volume:x-soft", Views: []speechView{speechVolumeView}},
			{ID: "sp-volume-3", Title: "voice-volume:loud", Style: "voice-volume:loud", Views: []speechView{speechVolumeView}},
			{ID: "sp-volume-4", Title: "voice-volume:x-loud", Style: "voice-volume:x-loud", Views: []speechView{speechVolumeView}},
			{ID: "sp-volume-5", Title: "voice-volume:medium -6dB", Style: "voice-volume:medium -6dB", Views: []speechView{speechVolumeView}},
			{ID: "sp-volume-6", Title: "voice-volume:+6dB with a nested child", Style: "voice-volume:+6dB", Child: true, Views: []speechView{speechVolumeView}},
		},
	}
}
