package main

import (
	"strings"
)

// This file turns a speechPlan into a script: the ordered things a listener
// hears. The script does not know which speech engine will say the words, so
// the same script plays through espeak-ng on Linux, SAPI on Windows and say on
// macOS. speech_mix.go and speech_backends.go play it.

// speechStepKind is what a script step makes the listener hear.
type speechStepKind int

const (
	stepGap  speechStepKind = iota // silence: a pause or a rest
	stepCue                        // a cue tone
	stepSay                        // spoken text
	stepTick                       // a short click that marks the start or the end of the clip
)

// speechStep is one step of a script.
type speechStep struct {
	Kind speechStepKind
	// Ms is the silence of a gap.
	Ms float64
	// Cue is the cue of a cue step.
	Cue speechCue
	// Text is the words of a say step, with speak-as already applied.
	Text string
	// Label names the step in logs and tests: pause-before, cue-after, text ...
	Label string
	// Voice replaces the voice of the script for this say step, when set.
	Voice *speechVoiceParams
	// PlanMs is how long the plan draws the step, which is not how long it
	// sounds: the plan says a character in 80 ms and a cue in 300. The playhead
	// maps the one onto the other.
	PlanMs float64
}

// speechVoiceParams is every voice property the engine or the mixer applies
// to the spoken text.
type speechVoiceParams struct {
	Rate     float64 // speed multiplier, 1 is normal
	PitchHz  float64
	PitchSet bool
	RangeHz  float64
	RangeSet bool
	Volume   float64 // percent of full scale, 0 is silent
	Balance  float64 // -100 left .. +100 right
	Stress   string  // none, reduced, normal, moderate or strong
	Voices   []speechVoice
	// DurationMs is the length voice-duration asks for; DurationSet is false
	// for auto.
	DurationMs  float64
	DurationSet bool
}

// speechScript is what one element sounds like.
type speechScript struct {
	Steps []speechStep
	Voice speechVoiceParams
	// Skipped is true for an element speak keeps out of the speech. A skipped
	// element has no steps at all, not even its pauses and cues.
	Skipped bool
}

// speechScriptOf orders a plan the way CSS Speech speaks it: pause-before,
// cue-before, rest-before, the text, rest-after, cue-after, pause-after. A
// pause is outside the cues and a rest inside.
func speechScriptOf(p speechPlan) speechScript {
	s := speechScript{Voice: speechVoiceOf(p)}

	if !p.Spoken {
		s.Skipped = true

		return s
	}

	gap := func(label string, g speechGap) {
		if g.Ms > 0 {
			s.Steps = append(s.Steps, speechStep{Kind: stepGap, Ms: g.Ms, Label: label, PlanMs: g.Ms})
		}
	}

	cue := func(label string, c speechCue) {
		if c.Set {
			s.Steps = append(s.Steps, speechStep{Kind: stepCue, Cue: c, Label: label, PlanMs: speechCueMs})
		}
	}

	// Silence at the edge of a clip cannot be heard, so a clip with a pause or
	// a rest is wrapped in two ticks: the pause-before is the time from the
	// first tick to the next sound, and the pause-after the time from the last
	// sound to the closing tick.
	ticks := p.PauseBefore.Ms > 0 || p.PauseAfter.Ms > 0 || p.RestBefore.Ms > 0 || p.RestAfter.Ms > 0
	if ticks {
		s.Steps = append(s.Steps, speechStep{Kind: stepTick, Label: "tick-start"})
	}

	gap("pause-before", p.PauseBefore)
	cue("cue-before", p.CueBefore)
	gap("rest-before", p.RestBefore)

	if text := speechSpokenText(p.Text, p.SpeakAs); text != "" {
		s.Steps = append(s.Steps, speechStep{Kind: stepSay, Text: text, Label: "text", PlanMs: p.TextMs})
	}

	gap("rest-after", p.RestAfter)
	cue("cue-after", p.CueAfter)
	gap("pause-after", p.PauseAfter)

	if ticks {
		s.Steps = append(s.Steps, speechStep{Kind: stepTick, Label: "tick-end"})
	}

	return s
}

func speechVoiceOf(p speechPlan) speechVoiceParams {
	return speechVoiceParams{
		Rate: p.Rate, PitchHz: p.Pitch, PitchSet: p.PitchSet, RangeHz: p.Range, RangeSet: p.RangeSet,
		Volume: p.Volume, Balance: p.Balance, Stress: p.Stress, Voices: p.Family,
		DurationMs: p.TextMs, DurationSet: p.DurationSet,
	}
}

// speechSpokenText is the sentence handed to the speech engine: the tokens of
// speak-as joined with the commas and spaces that make an engine read each of
// them on its own.
func speechSpokenText(text, speakAs string) string {
	tokens := speechTokens(text, speakAs)

	var b strings.Builder

	for i, tok := range tokens {
		if i > 0 && tok.Kind != "pause" {
			// Letters and digits are separated by commas, so the engine says
			// each one on its own; a comma that is already there is not doubled.
			single := tok.Kind == "letter" || tok.Kind == "digit" || tokens[i-1].Kind == "letter" || tokens[i-1].Kind == "digit"
			if single && !strings.HasSuffix(b.String(), ",") {
				b.WriteByte(',')
			}

			b.WriteByte(' ')
		}

		switch tok.Kind {
		case "pause":
			b.WriteByte(',')
		default:
			b.WriteString(tok.Text)
		}
	}

	return strings.TrimSpace(b.String())
}

// speechStereoScript says "Left" in the left speaker only and then "Right" in
// the right one, so a person can hear whether the machine plays in stereo
// before trusting what voice-balance sounds like.
func speechStereoScript() speechScript {
	base := speechVoiceParams{Rate: 1, Volume: speechStereoVolume, Stress: "normal"}
	left, right := base, base
	left.Balance, right.Balance = -speechBalanceLimit, speechBalanceLimit

	return speechScript{Voice: base, Steps: []speechStep{
		{Kind: stepSay, Text: "Left", Label: "left", Voice: &left},
		{Kind: stepGap, Ms: speechStereoGapMs, Label: "gap"},
		{Kind: stepSay, Text: "Right", Label: "right", Voice: &right},
	}}
}

// speechStereoVolume and speechStereoGapMs are the loudness of the stereo check
// and the silence between its two words.
const (
	speechStereoVolume = 80.0
	speechStereoGapMs  = 400.0
)

// has reports whether the script has a step of kind.
func (s speechScript) has(kind speechStepKind) bool {
	for _, st := range s.Steps {
		if st.Kind == kind {
			return true
		}
	}

	return false
}

// sayText is the text of the say step, empty when there is none.
func (s speechScript) sayText() string {
	for _, st := range s.Steps {
		if st.Kind == stepSay {
			return st.Text
		}
	}

	return ""
}
