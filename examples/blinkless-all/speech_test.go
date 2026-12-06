package main

import (
	"context"
	"fmt"
	"math"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe"
)

// The Speech and aural tab draws a visual speech plan from the values the
// engine exports. These tests read the painted page, not the readout: each
// bar, marker and chip is looked up in the display list the window replays,
// and its box and its painted fill must match the value the style declares.

// speechDoc is the display list of the painted tab.
type speechDoc struct {
	d    *layout.Display
	byID map[string]int
}

var (
	speechDocOnce sync.Once
	speechDocVal  speechDoc
	speechDocErr  error
)

func paintedSpeech(t *testing.T) speechDoc {
	t.Helper()

	speechDocOnce.Do(func() {
		app, err := NewApp(catalogPath())
		if err != nil {
			speechDocErr = err

			return
		}

		page, err := app.NewPage(context.Background(), "speech", 1000, 800)
		if err != nil {
			speechDocErr = err

			return
		}

		d := page.Probe().Display()
		if d == nil {
			speechDocErr = fmt.Errorf("speech tab fell back to a bitmap instead of replaying natively")

			return
		}

		speechDocVal = speechDoc{d: d, byID: map[string]int{}}
		for i, b := range d.Boxes {
			if b.ID != "" {
				speechDocVal.byID[b.ID] = i
			}
		}
	})

	if speechDocErr != nil {
		t.Fatal(speechDocErr)
	}

	return speechDocVal
}

func (s speechDoc) index(t *testing.T, id string) int {
	t.Helper()

	i, ok := s.byID[id]
	if !ok {
		t.Fatalf("the painted page has no box %q", id)
	}

	return i
}

func (s speechDoc) box(t *testing.T, id string) layout.Box {
	t.Helper()

	return s.d.Boxes[s.index(t, id)]
}

// offset is the distance from the left edge of the box's parent, in CSS px.
func (s speechDoc) offset(t *testing.T, id string) float64 {
	t.Helper()

	b := s.box(t, id)

	return b.X - s.d.Boxes[b.ParentIndex].X
}

// fill is the first rectangle the box paints: its width in CSS px and colour.
func (s speechDoc) fill(t *testing.T, id string) (w, r, g, b float64, ok bool) {
	t.Helper()

	idx := s.index(t, id)
	for i, op := range s.d.Ops {
		if op.Kind == layout.DisplayOpFillRect && s.d.OpOwners[i] == idx {
			return op.W / s.d.PointsPerPixel, op.R, op.G, op.B, true
		}
	}

	return 0, 0, 0, 0, false
}

// wantBar checks the layout width of a bar and the width it is painted at.
func (s speechDoc) wantBar(t *testing.T, id string, want float64) {
	t.Helper()

	if got := s.box(t, id).W; !near(got, want) {
		t.Errorf("%s is %.1fpx wide, want %.1f", id, got, want)
	}

	w, _, _, _, ok := s.fill(t, id)

	switch {
	case want < 0.5 && ok && w >= 0.5:
		t.Errorf("%s paints a %.1fpx fill, want none", id, w)
	case want >= 0.5 && !ok:
		t.Errorf("%s paints no fill, want %.1fpx", id, want)
	case want >= 0.5 && !near(w, want):
		t.Errorf("%s paints a %.1fpx fill, want %.1f", id, w, want)
	}
}

func (s speechDoc) wantText(t *testing.T, id, want string) {
	t.Helper()

	if got := strings.TrimSpace(s.box(t, id).Text); got != want {
		t.Errorf("%s says %q, want %q", id, got, want)
	}
}

// chips lists the texts of the boxes prefix-0, prefix-1 ... in order.
func (s speechDoc) chips(prefix string) []string {
	var out []string

	for n := 0; ; n++ {
		i, ok := s.byID[fmt.Sprintf("%s-%d", prefix, n)]
		if !ok {
			return out
		}

		out = append(out, strings.TrimSpace(s.d.Boxes[i].Text))
	}
}

func TestSpeechPlanParsing(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		got, want float64
		what      string
	}{
		{speechGapOf("strong").Ms, 1000, "pause strong"},
		{speechGapOf("x-weak").Ms, 250, "pause x-weak"},
		{speechGapOf("200ms").Ms, 200, "pause 200ms"},
		{speechGapOf("1.5s").Ms, 1500, "pause 1.5s"},
		{speechGapOf("none").Ms, 0, "pause none"},
		{speechRate("fast"), 1.5, "rate fast"},
		{speechRate("fast 120%"), 1.8, "rate fast 120%"},
		{speechRate("80%"), 0.8, "rate 80%"},
		{speechHz("x-low", speechPitchMedium, speechPitchKeyword), 100, "pitch x-low"},
		{speechHz("220Hz absolute", speechPitchMedium, speechPitchKeyword), 220, "pitch absolute"},
		{speechHz("0.3kHz absolute", speechPitchMedium, speechPitchKeyword), 300, "pitch kHz"},
		{speechHz("medium +12st", speechPitchMedium, speechPitchKeyword), 400, "pitch one octave up"},
		{speechHz("low 50%", speechPitchMedium, speechPitchKeyword), 225, "pitch percent"},
		{speechHz("medium +20Hz", speechPitchMedium, speechPitchKeyword), 220, "pitch Hz offset"},
		{speechVolume("silent"), 0, "volume silent"},
		{speechVolume("loud +3dB"), 86, "volume loud +3dB"},
		{speechVolume("x-loud +9dB"), 100, "volume clamps"},
		{speechBalance("leftwards", ""), -20, "balance leftwards"},
		{speechBalance("leftwards", "leftwards"), -20, "balance inherited leftwards"},
		{speechBalance("rightwards", "left"), -80, "balance rightwards of left"},
		{speechBalance("250", ""), 100, "balance clamps"},
	} {
		if !near(c.got, c.want) {
			t.Errorf("%s = %v, want %v", c.what, c.got, c.want)
		}
	}

	cue := speechCueOf("url(in.wav) -6dB")
	if !cue.Set || cue.Name != "in.wav" || !cue.HasDB || cue.DB != -6 {
		t.Errorf("cue parsed as %+v", cue)
	}

	if speechCueOf("none").Set {
		t.Error("cue none is set")
	}

	fam := speechFamily("'Announcer', female 2, old male 3")
	if len(fam) != 3 || fam[0].Kind != "named" || fam[0].Text != "Announcer" || fam[1].Kind != "female" || fam[2].Kind != "male" {
		t.Errorf("family parsed as %+v", fam)
	}
}

func TestSpeechTokens(t *testing.T) {
	t.Parallel()

	texts := func(mode string) string {
		var parts []string
		for _, tok := range speechTokens(speechSpeakAsText, mode) {
			parts = append(parts, tok.Text)
		}

		return strings.Join(parts, "|")
	}

	for mode, want := range map[string]string{
		"":                                "Call|5,550,142|pause|ok|pause",
		"spell-out":                       "C|A|L|L|5,550,142|pause|O|K|pause",
		"digits":                          "Call|5|5|5|0|1|4|2|pause|ok|pause",
		"literal-punctuation":             "Call|5,550,142|comma|ok|exclamation mark",
		"no-punctuation":                  "Call|5,550,142|ok",
		"spell-out digits no-punctuation": "C|A|L|L|5|5|5|0|1|4|2|O|K",
	} {
		if got := texts(mode); got != want {
			t.Errorf("speak-as %q says %q, want %q", mode, got, want)
		}
	}
}

// TestSpeechTimelineBars checks cue, pause and rest: the painted bar of every
// segment has the width the declared value maps to (50px per second), sits in
// the speaking order, and a nested child has none because they do not inherit.
func TestSpeechTimelineBars(t *testing.T) {
	s := paintedSpeech(t)

	const text = 1360 * speechPxPerMs

	type bars struct{ pb, cb, rb, ra, ca, pa float64 }

	check := func(id string, want bars) {
		t.Helper()

		tw := text
		if strings.HasSuffix(id, "-child") {
			tw = 960 * speechPxPerMs // "Nested child" is 12 characters
		}

		for seg, w := range map[string]float64{
			"pause-before": want.pb, "cue-before": want.cb, "rest-before": want.rb, "text": tw,
			"rest-after": want.ra, "cue-after": want.ca, "pause-after": want.pa,
		} {
			s.wantBar(t, id+"-seg-"+seg, w)
		}
	}

	cue := speechCueMs * speechPxPerMs // 15

	for _, c := range []struct {
		prop string
		id   string
		want bars
	}{
		{"cue control", "sp-cue-0", bars{}},
		{"cue", "sp-cue-1", bars{cb: cue, ca: cue}},
		{"cue-before", "sp-cue-2", bars{cb: cue}},
		{"cue-after", "sp-cue-3", bars{ca: cue}},
		{"cue one value", "sp-cue-4", bars{cb: cue, ca: cue}},
		{"cue child does not inherit", "sp-cue-4-child", bars{}},
		{"pause control", "sp-pause-0", bars{}},
		{"pause", "sp-pause-1", bars{pb: 200 * speechPxPerMs, pa: 1000 * speechPxPerMs}},
		{"pause-before", "sp-pause-2", bars{pb: 1250 * speechPxPerMs}},
		{"pause-after", "sp-pause-3", bars{pa: 500 * speechPxPerMs}},
		{"pause one value", "sp-pause-4", bars{pb: 50, pa: 50}},
		{"pause child does not inherit", "sp-pause-1-child", bars{}},
		{"rest control", "sp-rest-0", bars{}},
		{"rest", "sp-rest-1", bars{rb: 100 * speechPxPerMs, ra: 500 * speechPxPerMs}},
		{"rest-before", "sp-rest-2", bars{rb: 750 * speechPxPerMs}},
		{"rest-after", "sp-rest-3", bars{ra: 500 * speechPxPerMs}},
		{"rest child does not inherit", "sp-rest-1-child", bars{}},
		{"pause cue rest together", "sp-rest-4", bars{pb: 15, cb: cue, rb: 15, ra: 15, ca: cue, pa: 15}},
	} {
		t.Run(c.prop, func(t *testing.T) { check(c.id, c.want) })
	}

	// The cue bar is lower for a quieter cue: 12px at 0 dB, 1px per dB.
	for id, want := range map[string]float64{
		"sp-cue-1-seg-cue-before": 6, "sp-cue-1-seg-cue-after": 12, "sp-cue-2-seg-cue-before": 15,
	} {
		if got := s.box(t, id).H; !near(got, want) {
			t.Errorf("%s is %.1fpx tall, want %.0f", id, got, want)
		}
	}

	// Speaking order: pause, cue, rest, text, rest, cue, pause, left to right.
	prev := -1.0

	for _, seg := range []string{"pause-before", "cue-before", "rest-before", "text", "rest-after", "cue-after", "pause-after"} {
		x := s.box(t, "sp-rest-4-seg-"+seg).X
		if x <= prev {
			t.Errorf("segment %s starts at %.1f, not after the one before it at %.1f", seg, x, prev)
		}

		prev = x
	}
}

// TestSpeechSpeakChips checks speak: the chip and text say spoken or skipped,
// the timeline loses its bars when skipped, and a child can override.
func TestSpeechSpeakChips(t *testing.T) {
	s := paintedSpeech(t)

	text := 1360 * speechPxPerMs

	for _, c := range []struct {
		id, state string
		bar       float64
	}{
		{"sp-speak-0", "spoken", -1},
		{"sp-speak-1", "skipped", 0},
		{"sp-speak-2", "skipped", -1},
		{"sp-speak-3", "spoken", text},
		{"sp-speak-4", "skipped", -1},
		{"sp-speak-4-child", "spoken", -1},
	} {
		s.wantText(t, c.id+"-speak-state", c.state)

		// The chip is red when skipped and green when spoken.
		_, r, g, _, ok := s.fill(t, c.id+"-speak-state")
		if !ok || (c.state == "skipped") != (r > g) {
			t.Errorf("%s chip for %s is painted with r=%.2f g=%.2f", c.id, c.state, r, g)
		}

		if c.bar >= 0 {
			s.wantBar(t, c.id+"-seg-text", c.bar)
		}
	}

	// speak:never also drops the pause the element declares.
	s.wantBar(t, "sp-speak-1-seg-pause-before", 0)
}

func TestSpeechSpeakAsChips(t *testing.T) {
	s := paintedSpeech(t)

	for id, want := range map[string]string{
		"sp-as-0":       "Call|5,550,142|pause|ok|pause",
		"sp-as-1":       "C|A|L|L|5,550,142|pause|O|K|pause",
		"sp-as-2":       "Call|5|5|5|0|1|4|2|pause|ok|pause",
		"sp-as-3":       "Call|5,550,142|comma|ok|exclamation mark",
		"sp-as-4":       "Call|5,550,142|ok",
		"sp-as-5":       "C|A|L|L|5|5|5|0|1|4|2|O|K",
		"sp-as-5-child": "C|A|L|L|5|5|5|0|1|4|2|O|K",
	} {
		var got []string

		for n := 0; ; n++ {
			i, ok := s.byID[fmt.Sprintf("%s-tok-%d", id, n)]
			if !ok {
				break
			}

			got = append(got, strings.TrimSpace(s.d.Boxes[i].Text))
		}

		if strings.Join(got, "|") != want {
			t.Errorf("%s paints chips %q, want %q", id, strings.Join(got, "|"), want)
		}
	}
}

func TestSpeechFamilyChips(t *testing.T) {
	s := paintedSpeech(t)

	for id, want := range map[string][]string{
		"sp-fam-0":       {"unset: host default voice"},
		"sp-fam-1":       {"1. Announcer (named, first choice)", "2. female 2 (female, fallback)"},
		"sp-fam-2":       {"1. old male 3 (male, first choice)", "2. neutral (neutral, fallback)"},
		"sp-fam-3":       {"1. preserve (preserve, first choice)"},
		"sp-fam-4":       {"1. Narrator (named, first choice)", "2. male (male, fallback)"},
		"sp-fam-4-child": {"1. Narrator (named, first choice)", "2. male (male, fallback)"},
	} {
		got := s.chips(id + "-voice")
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Errorf("%s paints voices %q, want %q", id, got, want)
		}
	}

	// The first choice is outlined heavier and a named voice is indigo, a
	// female generic voice pink: the painted fill follows the entry.
	_, r1, g1, b1, ok1 := s.fill(t, "sp-fam-1-voice-0")
	_, r2, g2, b2, ok2 := s.fill(t, "sp-fam-1-voice-1")

	if !ok1 || !ok2 || (r1 == r2 && g1 == g2 && b1 == b2) {
		t.Error("a named voice and a female generic voice are painted the same colour")
	}
}

func TestSpeechBalanceMarker(t *testing.T) {
	s := paintedSpeech(t)

	// The marker is 12px wide on a 200px track, so it travels 188px.
	const travel = speechMeterW - 12

	for _, c := range []struct {
		id          string
		bal         float64
		left, right float64
	}{
		{"sp-bal-0", 0, 100, 100},
		{"sp-bal-1", -100, 100, 0},
		{"sp-bal-2", -40, 100, 60},
		{"sp-bal-3", 70, 30, 100},
		{"sp-bal-4", -20, 100, 80},
		{"sp-bal-5", 20, 80, 100},
		{"sp-bal-5-child", 20, 80, 100},
	} {
		if got, want := s.offset(t, c.id+"-bal"), (c.bal+100)/200*travel; !near(got, want) {
			t.Errorf("%s marker sits %.1fpx from the left, want %.1f", c.id, got, want)
		}

		s.wantBar(t, c.id+"-bal-left", c.left/100*speechMeterW)
		s.wantBar(t, c.id+"-bal-right", c.right/100*speechMeterW)
	}
}

func TestSpeechDurationBars(t *testing.T) {
	s := paintedSpeech(t)

	for _, c := range []struct {
		id         string
		base, plan float64 // text length in ms
	}{
		{"sp-dur-0", 1360, 1360},
		{"sp-dur-1", 1360, 2000},
		{"sp-dur-2", 1360, 400},
		{"sp-dur-3", 1360, 1000},
		{"sp-dur-4", 1360, 2000},
		{"sp-dur-4-child", 960, 960}, // voice-duration does not inherit
	} {
		s.wantBar(t, c.id+"-len-base", c.base*speechDurPxPerMs)
		s.wantBar(t, c.id+"-len-plan", c.plan*speechDurPxPerMs)
	}
}

func TestSpeechPitchAndRangeBars(t *testing.T) {
	s := paintedSpeech(t)

	hz := func(v float64) float64 { return v * speechHzPx }

	for _, c := range []struct {
		prop, id string
		pitch    float64
		band     float64
		lo       float64 // left edge of the band in Hz
	}{
		{"voice-pitch control", "sp-pitch-0", 200, 100, 150},
		{"voice-pitch x-low", "sp-pitch-1", 100, 100, 50},
		{"voice-pitch high", "sp-pitch-2", 260, 100, 210},
		{"voice-pitch absolute", "sp-pitch-3", 220, 100, 170},
		{"voice-pitch semitones", "sp-pitch-4", 200 * math.Pow(2, 4.0/12), 100, 200*math.Pow(2, 4.0/12) - 50},
		{"voice-pitch percent", "sp-pitch-5", 225, 100, 175},
		{"voice-pitch inherits", "sp-pitch-5-child", 225, 100, 175},
		{"voice-range control", "sp-range-0", 200, 100, 150},
		{"voice-range x-low", "sp-range-1", 200, 20, 190},
		{"voice-range high", "sp-range-2", 200, 150, 125},
		{"voice-range absolute", "sp-range-3", 200, 60, 170},
		{"voice-range with pitch", "sp-range-4", 260, 150, 185},
		{"voice-range inherits", "sp-range-5", 200, 50, 175},
		{"voice-range child", "sp-range-5-child", 200, 50, 175},
	} {
		t.Run(c.prop, func(t *testing.T) {
			s.wantBar(t, c.id+"-pitch", hz(c.pitch))
			s.wantBar(t, c.id+"-range", hz(c.band))

			if got := s.offset(t, c.id+"-range"); !near(got, hz(c.lo)) {
				t.Errorf("%s band starts %.1fpx in, want %.1f", c.id, got, hz(c.lo))
			}
		})
	}
}

func TestSpeechRateBars(t *testing.T) {
	s := paintedSpeech(t)

	for _, c := range []struct {
		id    string
		rate  float64
		chars float64
	}{
		{"sp-rate-0", 1, 17},
		{"sp-rate-1", 0.5, 17},
		{"sp-rate-2", 1.5, 17},
		{"sp-rate-3", 2, 17},
		{"sp-rate-4", 1.8, 17},
		{"sp-rate-5", 0.8, 17},
		{"sp-rate-5-child", 0.8, 12},
	} {
		s.wantBar(t, c.id+"-rate", c.rate/2*speechMeterW)
		s.wantBar(t, c.id+"-len-base", c.chars*speechMsPerChar*speechDurPxPerMs)
		s.wantBar(t, c.id+"-len-plan", c.chars*speechMsPerChar/c.rate*speechDurPxPerMs)
	}
}

func TestSpeechStressAccent(t *testing.T) {
	s := paintedSpeech(t)

	for _, c := range []struct {
		id    string
		level float64
	}{
		{"sp-stress-0", 2}, {"sp-stress-1", 0}, {"sp-stress-2", 1}, {"sp-stress-3", 3},
		{"sp-stress-4", 4}, {"sp-stress-4-child", 4},
	} {
		if got, want := s.box(t, c.id+"-accent").H, 4+6*c.level; !near(got, want) {
			t.Errorf("%s accent is %.1fpx tall, want %.0f", c.id, got, want)
		}
	}

	// Strong text is set larger and bold, so its word box is wider than the
	// reduced one.
	if strong, reduced := s.box(t, "sp-stress-4-word").W, s.box(t, "sp-stress-2-word").W; strong <= reduced {
		t.Errorf("strong word is %.1fpx wide, reduced %.1fpx; strong should be wider", strong, reduced)
	}
}

func TestSpeechVolumeMeter(t *testing.T) {
	s := paintedSpeech(t)

	for _, c := range []struct {
		id  string
		pct float64
	}{
		{"sp-volume-0", 60}, {"sp-volume-1", 0}, {"sp-volume-2", 20}, {"sp-volume-3", 80},
		{"sp-volume-4", 100}, {"sp-volume-5", 48}, {"sp-volume-6", 72}, {"sp-volume-6-child", 72},
	} {
		s.wantBar(t, c.id+"-vol", c.pct/100*speechMeterW)
	}

	// The meter turns amber when loud and red at the top.
	_, r, g, _, _ := s.fill(t, "sp-volume-3-vol")
	if !(r > 0.9 && g > 0.5 && g < 0.7) {
		t.Errorf("loud meter is painted r=%.2f g=%.2f, want amber", r, g)
	}

	_, r, g, _, _ = s.fill(t, "sp-volume-4-vol")
	if !(r > 0.8 && g < 0.3) {
		t.Errorf("x-loud meter is painted r=%.2f g=%.2f, want red", r, g)
	}
}

// TestSpeechPicturesChangeWithTheValue renders every case of every row on
// its own and compares the pixels with the row's control: setting the
// property must change the picture.
func TestSpeechPicturesChangeWithTheValue(t *testing.T) {
	ctx := context.Background()

	render := func(c speechCase) []byte {
		m, err := speechLayout(ctx, []speechCase{c})
		if err != nil {
			t.Fatal(err)
		}

		page, err := ownframe.New(ownframe.Config{
			HTML:  navHeadCSS + speechViewCSS + speechCaseHTML(c, m, newSpeechSession(speechRealEnv())),
			Width: 700, Height: 420,
		})
		if err != nil {
			t.Fatal(err)
		}

		if err = page.Redraw(ctx); err != nil {
			t.Fatal(err)
		}

		if page.Probe().Display() == nil {
			t.Fatalf("%s fell back to a bitmap", c.ID)
		}

		return page.Probe().PNGWithContext(ctx)
	}

	for row, cases := range speechCases() {
		control := render(cases[0])

		for _, c := range cases[1:] {
			if string(render(c)) == string(control) {
				t.Errorf("row %s: %q paints the same picture as the control", row, c.Title)
			}
		}
	}
}

// TestSpeechTabPicture draws the whole tab once. Set OWNFRAME_SPEECH_PNG to a
// file name to keep the picture and look at it.
func TestSpeechTabPicture(t *testing.T) {
	app := newTestApp(t)

	page, err := app.NewPage(context.Background(), "speech", 1000, 800)
	if err != nil {
		t.Fatal(err)
	}

	png := page.Probe().PNG()
	if len(png) == 0 {
		t.Fatal("the speech tab drew an empty picture")
	}

	if out := os.Getenv("OWNFRAME_SPEECH_PNG"); out != "" {
		if err = os.WriteFile(out, png, 0o600); err != nil { //nolint:gosec // dev-only dump to a path the developer names in OWNFRAME_SPEECH_PNG
			t.Fatal(err)
		}
	}
}
