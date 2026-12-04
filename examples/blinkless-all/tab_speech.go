package main

import (
	"fmt"
	"strings"
)

// speechTab is the "Speech and aural CSS" tab: 19 properties.
func speechTab() Tab {
	return Tab{ID: "speech", Title: "Speech and aural", Props: []Prop{
		{Name: "cue",
			Covers: []string{"cue-before", "cue-after"},
			Note:   "Audio cues around an element; shorthand expands to cue-before and cue-after.",
			Demo: demoSpeechMulti("sp-cue", "cue:url(in.wav) -6dB url(out.wav)",
				[]string{"cue", "cue-before", "cue-after"})},
		{Name: "pause",
			Covers: []string{"pause-before", "pause-after"},
			Note:   "Outer silence around cues; shorthand expands to pause-before and pause-after.",
			Demo: demoSpeechMulti("sp-pause", "pause:200ms strong",
				[]string{"pause", "pause-before", "pause-after"})},
		{Name: "rest",
			Covers: []string{"rest-before", "rest-after"},
			Note:   "Inner silence around spoken content; shorthand expands to rest-before and rest-after.",
			Demo: demoSpeechMulti("sp-rest", "rest:100ms weak",
				[]string{"rest", "rest-before", "rest-after"})},
		{Name: "speak",
			Covers: []string{"speak-as"},
			Note:   "Controls aural rendering and pronunciation mode; both inherit to descendants.",
			Demo: demoSpeechMulti("sp-spk", "speak:always;speak-as:spell-out digits no-punctuation",
				[]string{"speak", "speak-as"})},
		{Name: "voice-family",
			Covers: []string{
				"voice-balance", "voice-duration", "voice-pitch",
				"voice-range", "voice-rate", "voice-stress", "voice-volume",
			},
			Note: "Voice selection and prosody parameters exported for speech/a11y hosts; all except voice-duration inherit.",
			Demo: demoSpeechMulti("sp-vox",
				`voice-family:"Announcer", female 2;voice-balance:-40;voice-duration:1.5s;voice-pitch:220Hz absolute;voice-range:high +2st;voice-rate:fast 120%;voice-stress:strong;voice-volume:loud +3dB`,
				[]string{
					"voice-family", "voice-balance", "voice-duration", "voice-pitch",
					"voice-range", "voice-rate", "voice-stress", "voice-volume",
				})},
	}, Head: func() string { return navHeadCSS }}
}

func demoSpeechMulti(id, style string, props []string) func() string {
	return func() string {
		snip := fmt.Sprintf(`<div id="%s" style="%s;padding:6px 10px;background:#fefce8;border:1px solid #fde047;font-size:12px">Spoken sample (%s)</div>`,
			id, style, id)

		return navShow(snip, func(m navModel) string {
			idx := m.ByID(id)
			if idx < 0 {
				return resLine("box %q missing", id)
			}

			parts := make([]string, 0, len(props))
			for _, p := range props {
				parts = append(parts, fmt.Sprintf("%s=%q", p, m.Items[idx].Declared[p]))
			}

			return resLine("speech plan: %s", strings.Join(parts, ", "))
		})
	}
}
