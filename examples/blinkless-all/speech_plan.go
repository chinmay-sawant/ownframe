package main

import (
	"math"
	"strconv"
	"strings"
	"unicode"
)

// This file turns the speech values the engine exports on Box.Declared into a
// speech plan: numbers a host could hand to a speech engine. Nothing here is
// played. The Speech and aural tab draws the plan so a person can see it.
//
// CSS Speech Level 1 leaves the sizes of its keywords to the implementation.
// The tables below are this demo's own documented choices, shown in the rows.

const (
	speechSampleText = "Chapter 12 begins"
	speechChildText  = "Nested child"

	// speechMsPerChar is how long one character takes at voice-rate normal.
	speechMsPerChar = 80.0
	// speechCueMs is the nominal length drawn for a cue; the engine does not
	// load the audio file, so its true length is unknown.
	speechCueMs = 300.0

	speechPitchMedium = 200.0 // Hz, the pitch keywords are offsets from this
	speechRangeMedium = 100.0 // Hz of spread around the pitch
	speechVolumeStep  = 2.0   // percent of full scale per dB
	speechBalanceStep = 20.0  // leftwards and rightwards shift

	speechMsPerSec     = 1000.0 // milliseconds in a second
	speechHzPerKHz     = 1000.0
	speechPercent      = 100.0 // a percentage is a hundredth
	speechMinRate      = 0.1   // voice-rate never drops below a tenth of normal
	speechOctave       = 2.0   // one octave doubles the frequency
	speechSemitones    = 12.0  // semitones in an octave
	speechBalanceLimit = 100.0 // voice-balance runs from -100 (left) to 100 (right)
)

//nolint:gochecknoglobals,mnd // read-only keyword tables of the demo; the numbers are its documented choices
var (
	// speechStrengthMs is the length of the pause and rest strength keywords.
	speechStrengthMs = map[string]float64{
		"none": 0, "x-weak": 250, "weak": 500, "medium": 750, "strong": 1000, "x-strong": 1250,
	}
	speechRateKeyword = map[string]float64{
		"normal": 1, "medium": 1, "x-slow": 0.5, "slow": 0.75, "fast": 1.5, "x-fast": 2,
	}
	speechPitchKeyword = map[string]float64{
		"x-low": 100, "low": 150, "medium": speechPitchMedium, "high": 260, "x-high": 340,
	}
	speechRangeKeyword = map[string]float64{
		"x-low": 20, "low": 50, "medium": speechRangeMedium, "high": 150, "x-high": 200,
	}
	speechVolumeKeyword = map[string]float64{
		"x-soft": 20, "soft": 40, "medium": 60, "loud": 80, "x-loud": 100,
	}
	speechStressLevel = map[string]int{
		"none": 0, "reduced": 1, "normal": 2, "moderate": 3, "strong": 4,
	}
)

// speechGap is one pause or rest.
type speechGap struct {
	Raw string
	Ms  float64
	Set bool
}

// speechCue is one audio cue.
type speechCue struct {
	Name  string
	DB    float64
	HasDB bool
	Set   bool
}

// speechVoice is one voice-family entry.
type speechVoice struct {
	Text string
	Kind string // named, male, female, neutral or preserve
	// Age is child, young or old when a generic voice says so, else empty.
	Age string
}

// speechPlan is every speech value of one element, resolved to numbers.
type speechPlan struct {
	Text string

	PauseBefore, RestBefore, RestAfter, PauseAfter speechGap
	CueBefore, CueAfter                            speechCue

	Speak   string
	Hidden  bool
	Spoken  bool
	SpeakAs string

	Rate    float64
	RateRaw string
	RateSet bool

	DurationRaw string
	DurationSet bool // an explicit time, not auto
	BaseMs      float64
	TextMs      float64

	Pitch    float64
	PitchRaw string
	PitchSet bool

	Range    float64
	RangeRaw string
	RangeSet bool

	Volume    float64 // percent of full scale
	VolumeRaw string
	VolumeSet bool

	Balance    float64 // -100 left .. +100 right
	BalanceRaw string
	BalanceSet bool

	Stress    string
	StressSet bool

	Family    []speechVoice
	FamilyRaw string
}

// speechPlanOf reads the exported values d of one element. parent is the
// exported map of its parent, used to resolve leftwards and rightwards.
func speechPlanOf(d, parent map[string]string, hidden bool, text string) speechPlan {
	p := speechPlan{Text: text, Hidden: hidden}

	p.PauseBefore, p.PauseAfter = speechGapOf(d["pause-before"]), speechGapOf(d["pause-after"])
	p.RestBefore, p.RestAfter = speechGapOf(d["rest-before"]), speechGapOf(d["rest-after"])
	p.CueBefore, p.CueAfter = speechCueOf(d["cue-before"]), speechCueOf(d["cue-after"])

	p.Speak = d["speak"]
	if p.Speak == "" {
		p.Speak = "auto"
	}

	p.Spoken = p.Speak == "always" || (p.Speak == "auto" && !hidden)
	p.SpeakAs = d["speak-as"]

	p.RateRaw = d["voice-rate"]
	p.Rate, p.RateSet = speechRate(p.RateRaw), p.RateRaw != ""

	p.BaseMs = float64(len([]rune(text))) * speechMsPerChar
	p.DurationRaw = d["voice-duration"]

	p.TextMs = p.BaseMs / p.Rate
	if ms, ok := speechTimeMs(p.DurationRaw); ok {
		p.TextMs, p.DurationSet = ms, true
	}

	p.PitchRaw = d["voice-pitch"]
	p.Pitch, p.PitchSet = speechHz(p.PitchRaw, speechPitchMedium, speechPitchKeyword), p.PitchRaw != ""

	p.RangeRaw = d["voice-range"]
	p.Range, p.RangeSet = speechHz(p.RangeRaw, speechRangeMedium, speechRangeKeyword), p.RangeRaw != ""

	p.VolumeRaw = d["voice-volume"]
	p.Volume, p.VolumeSet = speechVolume(p.VolumeRaw), p.VolumeRaw != ""

	p.BalanceRaw = d["voice-balance"]
	p.Balance, p.BalanceSet = speechBalance(p.BalanceRaw, parent["voice-balance"]), p.BalanceRaw != ""

	p.Stress, p.StressSet = d["voice-stress"], d["voice-stress"] != ""
	if p.Stress == "" {
		p.Stress = "normal"
	}

	p.FamilyRaw = d["voice-family"]
	p.Family = speechFamily(p.FamilyRaw)

	if !p.Spoken {
		p.TextMs = 0
	}

	return p
}

// speechTimeMs parses a <time> such as 200ms or 1.5s.
func speechTimeMs(tok string) (float64, bool) {
	t := strings.ToLower(strings.TrimSpace(tok))

	if n, ok := speechNumber(t, "ms"); ok {
		return n, true
	}

	if n, ok := speechNumber(t, "s"); ok {
		return n * speechMsPerSec, true
	}

	return 0, false
}

// speechNumber parses a number followed by unit, which must be lower case.
func speechNumber(tok, unit string) (float64, bool) {
	if !strings.HasSuffix(tok, unit) {
		return 0, false
	}

	n, err := strconv.ParseFloat(tok[:len(tok)-len(unit)], 64)

	return n, err == nil && !math.IsNaN(n) && !math.IsInf(n, 0)
}

// speechGapOf resolves a pause or rest keyword or time. An empty value is
// the initial value, none.
func speechGapOf(raw string) speechGap {
	if raw == "" {
		return speechGap{Raw: "none"}
	}

	if ms, ok := speechStrengthMs[raw]; ok {
		return speechGap{Raw: raw, Ms: ms, Set: true}
	}

	ms, _ := speechTimeMs(raw)

	return speechGap{Raw: raw, Ms: ms, Set: true}
}

// speechCueOf parses "none" or "url(name) [dB]".
func speechCueOf(raw string) speechCue {
	if raw == "" || raw == "none" {
		return speechCue{}
	}

	end := strings.LastIndex(raw, ")")
	if !strings.HasPrefix(strings.ToLower(raw), "url(") || end < 0 {
		return speechCue{}
	}

	c := speechCue{Name: strings.Trim(strings.TrimSpace(raw[4:end]), `'"`), Set: true}
	if db, ok := speechNumber(strings.ToLower(strings.TrimSpace(raw[end+1:])), "db"); ok {
		c.DB, c.HasDB = db, true
	}

	return c
}

// speechRate is the speed multiplier of a voice-rate value. A keyword gives
// the multiplier and a percentage scales it, so "fast 120%" is 1.5 x 1.2.
func speechRate(raw string) float64 {
	rate := 1.0

	for _, tok := range strings.Fields(strings.ToLower(raw)) {
		if k, ok := speechRateKeyword[tok]; ok {
			rate *= k
		} else if pct, ok := speechNumber(tok, "%"); ok {
			rate *= pct / speechPercent
		}
	}

	return math.Max(rate, speechMinRate)
}

// speechHz resolves voice-pitch or voice-range to hertz. "220Hz absolute" is
// taken as is. Otherwise a keyword picks the start from keywords, a bare
// frequency is added to medium, +2st multiplies by 2^(2/12) and 20% scales.
func speechHz(raw string, medium float64, keywords map[string]float64) float64 {
	fields := strings.Fields(strings.ToLower(raw))
	if len(fields) == 0 {
		return medium
	}

	absolute := false

	for _, tok := range fields {
		if tok == "absolute" {
			absolute = true
		}
	}

	hz := medium

	for _, tok := range fields {
		if k, ok := keywords[tok]; ok {
			hz = k
		}
	}

	for _, tok := range fields {
		f, isFreq := speechFreq(tok)

		switch {
		case isFreq && absolute:
			return f
		case isFreq:
			hz += f
		}

		if st, ok := speechNumber(tok, "st"); ok {
			hz *= math.Pow(speechOctave, st/speechSemitones)
		} else if pct, ok := speechNumber(tok, "%"); ok {
			hz *= 1 + pct/speechPercent
		}
	}

	return math.Max(hz, 0)
}

func speechFreq(tok string) (float64, bool) {
	if n, ok := speechNumber(tok, "khz"); ok {
		return n * speechHzPerKHz, true
	}

	return speechNumber(tok, "hz")
}

// speechVolume is the loudness as a percent of full scale: silent is 0, the
// keywords are 20 to 100 and every dB adds or removes speechVolumeStep.
func speechVolume(raw string) float64 {
	fields := strings.Fields(strings.ToLower(raw))
	if len(fields) == 0 {
		return speechVolumeKeyword["medium"]
	}

	if fields[0] == "silent" {
		return 0
	}

	pct := speechVolumeKeyword["medium"]

	for _, tok := range fields {
		if k, ok := speechVolumeKeyword[tok]; ok {
			pct = k
		}
	}

	for _, tok := range fields {
		if db, ok := speechNumber(tok, "db"); ok {
			pct += db * speechVolumeStep
		}
	}

	return math.Min(math.Max(pct, 0), speechPercent)
}

// speechBalance is the stereo position from -100 (left) to +100 (right).
// leftwards and rightwards move 20 from the inherited value. An element that
// inherits the keyword has the computed value of its parent, not a second
// shift.
func speechBalance(raw, parentRaw string) float64 {
	base := 0.0
	if parentRaw != "" && raw != parentRaw {
		base = speechBalance(parentRaw, "")
	}

	var v float64

	switch raw {
	case "", "center":
		v = 0
	case "left":
		v = -speechBalanceLimit
	case "right":
		v = speechBalanceLimit
	case "leftwards":
		v = base - speechBalanceStep
	case "rightwards":
		v = base + speechBalanceStep
	default:
		n, err := strconv.ParseFloat(raw, 64)
		if err == nil {
			v = n
		}
	}

	return math.Min(math.Max(v, -speechBalanceLimit), speechBalanceLimit)
}

// speechFamily splits a voice-family list. A quoted name is a named voice; an
// unquoted entry made of the generic words (child, young, old, male, female,
// neutral and a number) is a generic voice, shown by its gender.
func speechFamily(raw string) []speechVoice {
	if raw == "" {
		return nil
	}

	if raw == "preserve" {
		return []speechVoice{{Text: "preserve", Kind: "preserve"}}
	}

	var out []speechVoice

	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}

		if strings.ContainsAny(item[:1], `'"`) {
			out = append(out, speechVoice{Text: strings.Trim(item, `'"`), Kind: "named"})

			continue
		}

		kind, age := "named", ""

		for _, w := range strings.Fields(strings.ToLower(item)) {
			switch w {
			case "male", "female", "neutral":
				kind = w
			case "child", "young", "old":
				age = w
			}
		}

		out = append(out, speechVoice{Text: item, Kind: kind, Age: age})
	}

	return out
}

// speechToken is one thing a speech engine says for speak-as.
type speechToken struct {
	Text string
	Kind string // word, letter, number, digit, punct, pause
}

// speechSpeakAsText is the sentence the speak-as examples read.
const speechSpeakAsText = "Call 5550142, ok!"

// speechTokens is what the engine would say for text under a speak-as value:
// spell-out reads words letter by letter, digits reads numbers digit by
// digit, literal-punctuation names each mark, no-punctuation drops marks and
// their pauses. Without a mode, punctuation is only a short pause.
func speechTokens(text, speakAs string) []speechToken {
	spell := strings.Contains(speakAs, "spell-out")
	digits := strings.Contains(speakAs, "digits")
	literal := strings.Contains(speakAs, "literal-punctuation")
	silent := strings.Contains(speakAs, "no-punctuation")

	var out []speechToken

	var run []rune

	flush := func() {
		if len(run) == 0 {
			return
		}

		out = append(out, speechRun(string(run), spell, digits)...)
		run = run[:0]
	}

	for _, r := range text {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			run = append(run, r)
		case unicode.IsSpace(r):
			flush()
		default:
			flush()

			switch {
			case literal:
				out = append(out, speechToken{Text: speechPunctName(r), Kind: "punct"})
			case !silent:
				out = append(out, speechToken{Text: "pause", Kind: "pause"})
			}
		}
	}

	flush()

	return out
}

// speechRun is the tokens of one word or number.
func speechRun(run string, spell, digits bool) []speechToken {
	isNumber := unicode.IsDigit([]rune(run)[0])

	switch {
	case isNumber && digits:
		out := make([]speechToken, 0, len(run))
		for _, r := range run {
			out = append(out, speechToken{Text: string(r), Kind: "digit"})
		}

		return out
	case isNumber:
		return []speechToken{{Text: speechGroupDigits(run), Kind: "number"}}
	case spell:
		out := make([]speechToken, 0, len(run))
		for _, r := range strings.ToUpper(run) {
			out = append(out, speechToken{Text: string(r), Kind: "letter"})
		}

		return out
	}

	return []speechToken{{Text: run, Kind: "word"}}
}

// speechGroupDigits writes 5550142 as 5,550,142, the way it is read as one number.
func speechGroupDigits(s string) string {
	var b strings.Builder

	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}

		b.WriteRune(r)
	}

	return b.String()
}

func speechPunctName(r rune) string {
	switch r {
	case ',':
		return "comma"
	case '!':
		return "exclamation mark"
	case '.':
		return "period"
	case '?':
		return "question mark"
	}

	return string(r)
}
