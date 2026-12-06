package main

// This file holds the text that tells a person what each Speech and aural row
// sounds like and how to check it by ear. speechTab appends it to the
// Description and the Validate text of the row of the same name. The text is
// kept short on purpose: the whole tab is painted to one picture, and a page
// taller than the software painter allows (16 million pixels) paints nothing.

// listenNote ends every Note of the tab.
const listenNote = " Press Play to hear it; a red line follows the sound across the picture of the plan."

// speechHeard says what the Play button makes of the property.
//
//nolint:gochecknoglobals // read-only text table of the demo
var speechHeard = map[string]string{
	"cue": " Heard as: a tone before and after the words. The engine does not load the file, so a tone stands in: " +
		"its pitch comes from the file name and its loudness from the decibels.",
	"pause": " Heard as: silence outside the cues. A tick marks the start and the end of the clip, so the gaps can be heard as time between ticks.",
	"rest":  " Heard as: silence between the cues and the words. It sounds like a pause on its own; the last box shows the order.",
	"speak": " Heard as: the words, or nothing. A skipped element plays nothing, not even its pauses and cues.",
	"speak-as": " Heard as: the chips are the words the voice is given: letters one by one, digits one by one, " +
		"the names of the marks, or no pauses at them.",
	"voice-family":  " Heard as: the first voice in the list that the machine has; a quoted name needs that voice installed, otherwise the next entry or the default speaks. The status line names the voice.",
	"voice-balance": " Heard as: the voice moves between the left and right speaker. The demo pans it, so it works on every machine.",
	"voice-duration": " Heard as: the same words spoken faster or slower until the clip is that long (within about 60 ms, " +
		"as far as the engine can speak that fast or slow).",
	"voice-pitch": " Heard as: a higher or lower voice; how far a keyword moves it depends on the voice.",
	"voice-range": " Heard as: a livelier or flatter voice, but only on engines with a range control (macOS say). " +
		"espeak-ng and Windows SAPI have none, so there only the picture changes.",
	"voice-rate":   " Heard as: the same words at another speed.",
	"voice-stress": " Heard as: stronger or weaker accents; the change is subtle and depends on the engine.",
	"voice-volume": " Heard as: louder or softer. The demo applies it, so it works on every machine; silent plays nothing.",
}

// speechListen says how to check a row by ear.
//
//nolint:gochecknoglobals // read-only text table of the demo
var speechListen = map[string]string{
	"cue": " To listen: Play cue:url(in.wav) -6dB url(out.wav): a quiet tone, the words, a louder tone of another pitch. " +
		"cue-before and cue-after play one side only; the nested child has no cue.",
	"pause": " To listen: Play pause:200ms strong: tick, a short gap, the words, a 1 second gap, tick. " +
		"pause-before:x-strong waits 1.25 seconds first. The control has no ticks.",
	"rest": " To listen: Play rest:100ms weak: tick, 0.1 s of silence, the words, 0.5 s, tick. " +
		"The last box gives tick, 0.3 s, a tone, 0.3 s, the words.",
	"speak": " To listen: the control and speak:always on the hidden box say \"The door is open.\"; speak:never and speak:auto on the hidden box are silent. " +
		"The last box's child button says \"Nested child\".",
	"speak-as": " To listen: normal says the number as a whole, spell-out spells C, A, L, L, O, K, digits reads 5, 5, 5, 0, 1, 4, 2, " +
		"and literal-punctuation says \"comma\" and \"exclamation mark\". The status line shows the words.",
	"voice-family": " To listen: the control is the default voice; female should sound different from it when the machine has a voice of each gender. " +
		"'Announcer' is not installed, so its box falls to female. The status line shows which voice spoke.",
	"voice-balance": " To listen: wear headphones and press Check L/R: \"Left\" must come from the left ear, \"Right\" from the right; if not, the machine plays mono. " +
		"Then left is only in the left ear, 70 mostly in the right, the control in the middle.",
	"voice-duration": " To listen: time it. voice-duration:2s lasts about 2 seconds, 400ms about 0.4, " +
		"and 1s with voice-rate:fast is still 1 second.",
	"voice-pitch": " To listen: x-low is deep, high is high, 220Hz absolute is close to the control. Play the control between two boxes.",
	"voice-range": " To listen: on macOS x-low is nearly monotone and high is lively. On Linux and Windows every box sounds the same; " +
		"voice-pitch:high does move the voice there.",
	"voice-rate":   " To listen: x-slow is half speed, fast one and a half times, x-fast twice, 80% a little slower than normal.",
	"voice-stress": " To listen: compare none with strong; strong leans on the words, none reads them flat.",
	"voice-volume": " To listen: silent plays nothing, x-soft is quiet, x-loud the loudest. Keep the system volume fixed.",
}
