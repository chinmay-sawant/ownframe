package main

import (
	"context"
	"encoding/binary"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

// These tests play the Speech and aural tab against a fake machine: a fake
// speech engine that returns a sine wave whose length follows the text and the
// rate, and a fake player that records the file it was asked to play. No audio
// device is needed. What they cannot say is how a real engine sounds.

// fakeMachine records every command speechEnv.Run is given.
type fakeMachine struct {
	t     *testing.T
	goos  string
	bins  map[string]bool
	mu    sync.Mutex
	cmds  []speechCmd
	wavs  [][]byte // the files the player was asked to play
	block bool     // the player waits for its context to end
	dir   string
	n     int
}

func newFakeMachine(t *testing.T, goos string, bins ...string) *fakeMachine {
	t.Helper()

	m := &fakeMachine{t: t, goos: goos, bins: map[string]bool{}, dir: t.TempDir()}
	for _, b := range bins {
		m.bins[b] = true
	}

	return m
}

func (m *fakeMachine) env() speechEnv {
	return speechEnv{
		GOOS: m.goos,
		LookPath: func(name string) (string, error) {
			if m.bins[name] {
				return "/fake/" + name, nil
			}

			return "", errors.New("not found")
		},
		Run: m.run,
		TempFile: func(ext string) (string, func(), error) {
			m.mu.Lock()
			m.n++
			name := filepath.Join(m.dir, "clip"+strconv.Itoa(m.n)+ext)
			m.mu.Unlock()

			return name, func() {}, os.WriteFile(name, nil, 0o600)
		},
	}
}

func (m *fakeMachine) run(ctx context.Context, c speechCmd) ([]byte, error) {
	m.mu.Lock()
	m.cmds = append(m.cmds, c)
	m.mu.Unlock()

	switch c.Name {
	case "espeak-ng", "espeak":
		if len(c.Args) == 1 && c.Args[0] == "--voices" {
			return []byte("Pty Language Age/Gender VoiceName          File          Other Languages\n 5  en             --/M      English            gmw/en\n"), nil
		}

		return fakeVoiceWAV(string(c.Stdin), c.Args), nil
	case "wslpath":
		return []byte(c.Args[1] + "\n"), nil
	case "powershell.exe":
		for _, e := range c.Env {
			if out, ok := strings.CutPrefix(e, "OWNFRAME_TTS_OUT="); ok {
				return nil, os.WriteFile(out, fakeVoiceWAV("sapi says hello", nil), 0o600)
			}
		}

		if c.OnLine != nil {
			c.OnLine(speechPosPrefix + "50")
		}

		return nil, nil
	case "paplay", "aplay":
		data, err := os.ReadFile(c.Args[len(c.Args)-1])
		if err != nil {
			return nil, err
		}

		m.mu.Lock()
		m.wavs = append(m.wavs, data)
		m.mu.Unlock()

		if m.block {
			<-ctx.Done()

			return nil, ctx.Err()
		}
	}

	return nil, nil
}

// fakeVoiceWAV is the mono WAV a fake espeak writes: 100 ms of sine for every
// 10 characters of text at the speed given by -s, as espeak streams it, with
// a data length that is too big.
func fakeVoiceWAV(ssml string, args []string) []byte {
	wpm := 175.0

	for i, a := range args {
		if a == "-s" && i+1 < len(args) {
			var n float64
			for _, r := range args[i+1] {
				n = n*10 + float64(r-'0')
			}

			wpm = n
		}
	}

	chars := len(ssml)
	ms := float64(chars) * 10 * 175 / wpm
	n := int(ms / 1000 * 22050)
	b := make([]byte, 44, 44+n*2)

	copy(b[0:], "RIFF")
	binary.LittleEndian.PutUint32(b[4:], 0x7fffffff)
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16)
	binary.LittleEndian.PutUint16(b[20:], 1)
	binary.LittleEndian.PutUint16(b[22:], 1)
	binary.LittleEndian.PutUint32(b[24:], 22050)
	binary.LittleEndian.PutUint32(b[28:], 44100)
	binary.LittleEndian.PutUint16(b[32:], 2)
	binary.LittleEndian.PutUint16(b[34:], 16)
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], 0x7fffffff)

	for i := 0; i < n; i++ {
		b = binary.LittleEndian.AppendUint16(b, pcmWord(int16(math.Sin(float64(i)*0.1)*16000)))
	}

	return b
}

func (m *fakeMachine) commands() []speechCmd {
	m.mu.Lock()
	defer m.mu.Unlock()

	// The one-off listing of espeak's voices is not part of what a click plays.
	var out []speechCmd

	for _, c := range m.cmds {
		if len(c.Args) == 1 && c.Args[0] == "--voices" {
			continue
		}

		out = append(out, c)
	}

	return out
}

// newSpeechApp is a test app whose speech tab plays through env. The tab keeps
// the session it was built with, so it is built again with the new one.
func newSpeechApp(t *testing.T, env speechEnv) *App {
	t.Helper()

	app := newTestApp(t)
	app.speech = newSpeechSession(env)
	app.tabs = allTabsWith(app.scrollDemo, app.speech)

	return app
}

// scriptOf is the script of one example of the tab, read the way a click
// reads it, through the engine's exported values.
func scriptOf(t *testing.T, id string) speechScript {
	t.Helper()

	sc, err := speechScriptFor(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}

	return sc
}

func labels(sc speechScript) []string {
	out := make([]string, 0, len(sc.Steps))
	for _, s := range sc.Steps {
		out = append(out, s.Label)
	}

	return out
}

func TestSpeechScriptOrder(t *testing.T) {
	t.Parallel()

	// pause:300ms; cue:url(a.wav); rest:300ms is the "order of all three" box.
	sc := scriptOf(t, "sp-rest-4")
	want := "tick-start pause-before cue-before rest-before text rest-after cue-after pause-after tick-end"

	// cue:url(a.wav) sets both cues, pause and rest both sides.
	if got := strings.Join(labels(sc), " "); got != want {
		t.Errorf("order = %q, want %q", got, want)
	}

	if sc := scriptOf(t, "sp-cue-0"); strings.Join(labels(sc), " ") != "text" {
		t.Errorf("a plain element has steps %v, want only its text", labels(sc))
	}

	if sc := scriptOf(t, "sp-cue-2"); strings.Join(labels(sc), " ") != "cue-before text" {
		t.Errorf("cue-before alone has steps %v", labels(sc))
	}

	sc = scriptOf(t, "sp-pause-1") // pause:200ms strong
	if sc.Steps[1].Ms != 200 || sc.Steps[len(sc.Steps)-2].Ms != 1000 {
		t.Errorf("pause:200ms strong has gaps %v and %v ms", sc.Steps[1].Ms, sc.Steps[len(sc.Steps)-2].Ms)
	}
}

func TestSpeechScriptSkipsWhatSpeakSkips(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		id      string
		skipped bool
	}{
		{"sp-speak-0", false}, // auto, visible
		{"sp-speak-1", true},  // never, with a pause that is dropped too
		{"sp-speak-2", true},  // auto on a hidden box
		{"sp-speak-3", false}, // always on a hidden box
		{"sp-speak-4", true},  // never on the parent
		{"sp-speak-4-child", false},
	} {
		sc := scriptOf(t, c.id)
		if sc.Skipped != c.skipped || (sc.Skipped && len(sc.Steps) != 0) {
			t.Errorf("%s: skipped=%v steps=%v, want skipped=%v and no steps", c.id, sc.Skipped, labels(sc), c.skipped)
		}
	}
}

func TestSpeechScriptSpeakAsText(t *testing.T) {
	t.Parallel()

	for id, want := range map[string]string{
		"sp-as-0": "Call 5,550,142, ok,",
		"sp-as-1": "C, A, L, L, 5,550,142, O, K,",
		"sp-as-2": "Call, 5, 5, 5, 0, 1, 4, 2, ok,",
		"sp-as-3": "Call 5,550,142 comma ok exclamation mark",
		"sp-as-4": "Call 5,550,142 ok",
	} {
		if got := scriptOf(t, id).sayText(); got != want {
			t.Errorf("%s says %q, want %q", id, got, want)
		}
	}
}

func TestSpeechScriptVoice(t *testing.T) {
	t.Parallel()

	v := scriptOf(t, "sp-volume-1").Voice
	if v.Volume != 0 {
		t.Errorf("voice-volume:silent has volume %v", v.Volume)
	}

	v = scriptOf(t, "sp-bal-1").Voice
	if v.Balance != -100 {
		t.Errorf("voice-balance:left has balance %v", v.Balance)
	}

	v = scriptOf(t, "sp-dur-1").Voice
	if !v.DurationSet || v.DurationMs != 2000 {
		t.Errorf("voice-duration:2s has %v ms, set=%v", v.DurationMs, v.DurationSet)
	}

	v = scriptOf(t, "sp-fam-1").Voice
	if len(v.Voices) != 2 || v.Voices[0].Kind != "named" || v.Voices[1].Kind != "female" {
		t.Errorf("voice-family has voices %+v", v.Voices)
	}
}

// fakeMsPerChar is how long the fake renderer takes for a character at rate 1.
const fakeMsPerChar = 100.0

// fakeRenderer says every character in fakeMsPerChar at rate 1, so a test can count.
type fakeRenderer struct{ calls []speechVoiceParams }

func (f *fakeRenderer) Name() string            { return "fake" }
func (f *fakeRenderer) Honors() map[string]bool { return map[string]bool{"rate": true} }

func (f *fakeRenderer) Render(_ context.Context, text string, v speechVoiceParams) (speechPCM, error) {
	f.calls = append(f.calls, v)

	n := int(float64(len(text)) * fakeMsPerChar / v.Rate / 1000 * speechMixRate)
	s := make([]int16, n)

	for i := range s {
		s[i] = int16(math.Sin(float64(i)*0.2) * 12000)
	}

	return speechPCM{Rate: speechMixRate, Samples: s}, nil
}

func TestSpeechMixLength(t *testing.T) {
	t.Parallel()

	// pause:200ms strong: tick, 200 ms, words, 1000 ms, tick.
	sc := scriptOf(t, "sp-pause-1")
	r := &fakeRenderer{}

	out, err := speechMix(context.Background(), r, sc)
	if err != nil {
		t.Fatal(err)
	}

	words := float64(len(sc.sayText())) * fakeMsPerChar
	want := speechTickMs*2 + 200 + 1000 + words

	if got := frames(out); math.Abs(got-want) > 2 {
		t.Errorf("clip is %.1f ms, want %.1f ms (ticks, pauses and %.0f ms of words)", got, want, words)
	}
}

func TestSpeechMixVolumeAndBalance(t *testing.T) {
	t.Parallel()

	peak := func(out []int16, channel int) float64 {
		p := 0.0
		for i := channel; i < len(out); i += 2 {
			p = math.Max(p, math.Abs(float64(out[i])))
		}

		return p
	}

	mix := func(id string) []int16 {
		out, err := speechMix(context.Background(), &fakeRenderer{}, scriptOf(t, id))
		if err != nil {
			t.Fatal(err)
		}

		return out
	}

	if p := peak(mix("sp-volume-1"), 0); p != 0 { // silent
		t.Errorf("voice-volume:silent has peak %v", p)
	}

	soft, loud := peak(mix("sp-volume-2"), 0), peak(mix("sp-volume-4"), 0)
	if !(soft < loud) || math.Abs(soft/loud-0.2) > 0.01 { // x-soft is 20%, x-loud 100%
		t.Errorf("x-soft peak %v and x-loud peak %v, want a ratio of 0.2", soft, loud)
	}

	left := mix("sp-bal-1") // voice-balance:left
	if peak(left, 0) == 0 || peak(left, 1) != 0 {
		t.Errorf("balance left: left peak %v, right peak %v, want sound only on the left", peak(left, 0), peak(left, 1))
	}

	right := mix("sp-bal-3") // 70: left keeps 30%
	if l, r := peak(right, 0), peak(right, 1); math.Abs(l/r-0.3) > 0.01 {
		t.Errorf("balance 70: left %v right %v, want left at 30%% of right", l, r)
	}
}

func TestSpeechMixFitsDuration(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		id string
		ms float64
	}{{"sp-dur-1", 2000}, {"sp-dur-2", 400}, {"sp-dur-3", 1000}} {
		r := &fakeRenderer{}

		out, err := speechMix(context.Background(), r, scriptOf(t, c.id))
		if err != nil {
			t.Fatal(err)
		}

		if got := frames(out); math.Abs(got-c.ms) > speechDurSlackMs {
			t.Errorf("%s: clip is %.0f ms, want %.0f ms", c.id, got, c.ms)
		}
	}

	r := &fakeRenderer{}
	if _, err := speechMix(context.Background(), r, scriptOf(t, "sp-rate-2")); err != nil { // fast
		t.Fatal(err)
	}

	if len(r.calls) != 1 || r.calls[0].Rate != 1.5 {
		t.Errorf("voice-rate:fast rendered %d times at rates %v, want once at 1.5", len(r.calls), r.calls)
	}
}

func TestSpeechCuesDiffer(t *testing.T) {
	t.Parallel()

	a, b := speechCueAudio(speechCue{Name: "in.wav", Set: true}), speechCueAudio(speechCue{Name: "out.wav", Set: true})
	if len(a) != len(b) || string(int16sBytes(a)) == string(int16sBytes(b)) {
		t.Error("cues with different names sound the same")
	}

	quiet := speechCueAudio(speechCue{Name: "in.wav", DB: -12, HasDB: true, Set: true})
	if maxAbs(quiet) >= maxAbs(a) {
		t.Errorf("a -12 dB cue has peak %v, not below the 0 dB peak %v", maxAbs(quiet), maxAbs(a))
	}
}

func int16sBytes(s []int16) []byte {
	b := make([]byte, 0, len(s)*2)
	for _, v := range s {
		b = binary.LittleEndian.AppendUint16(b, pcmWord(v))
	}

	return b
}

func maxAbs(s []int16) float64 {
	m := 0.0
	for _, v := range s {
		m = math.Max(m, math.Abs(float64(v)))
	}

	return m
}

func TestSpeechWAVRoundTrip(t *testing.T) {
	t.Parallel()

	in := []int16{100, -100, 2000, -2000, 5, 7}

	pcm, err := speechParseWAV(speechWAV(in))
	if err != nil {
		t.Fatal(err)
	}

	// Stereo comes back as mono: the average of each frame.
	if pcm.Rate != speechMixRate || len(pcm.Samples) != 3 || pcm.Samples[0] != 0 || pcm.Samples[2] != 6 {
		t.Errorf("round trip gave %+v", pcm)
	}

	if _, err = speechParseWAV([]byte("not a wav file at all, but long enough to have a header....")); err == nil {
		t.Error("garbage parsed as a WAV file")
	}

	streamed, err := speechParseWAV(fakeVoiceWAV("hello", nil))
	if err != nil || len(streamed.Samples) == 0 {
		t.Errorf("a streamed WAV with a too big data length gave %d samples, err %v", len(streamed.Samples), err)
	}
}

func TestSpeechDetect(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		name, goos string
		bins       []string
		engine     string
		player     string
		errHas     string
	}{
		{"linux espeak-ng and paplay", "linux", []string{"espeak-ng", "paplay"}, "espeak-ng", "paplay", ""},
		{"linux espeak and aplay", "linux", []string{"espeak", "aplay"}, "espeak", "aplay", ""},
		{"linux no engine", "linux", []string{"paplay"}, "", "", "install espeak-ng"},
		{"linux no player", "linux", []string{"espeak-ng"}, "", "", "no audio player"},
		{"darwin", "darwin", []string{"say", "afplay"}, "say", "afplay", ""},
		{"windows", "windows", []string{"powershell"}, "Windows SAPI", "powershell MediaPlayer", ""},
		{"windows pwsh", "windows", []string{"pwsh"}, "Windows SAPI", "pwsh MediaPlayer", ""},
		{"android", "android", nil, "", "", "TextToSpeech"},
		{"plan9", "plan9", nil, "", "", "no speech engine is wired"},
	} {
		d := speechDetect(newFakeMachine(t, c.goos, c.bins...).env())

		if c.errHas != "" {
			if d.Err == nil || !strings.Contains(d.Err.Error(), c.errHas) {
				t.Errorf("%s: err = %v, want it to mention %q", c.name, d.Err, c.errHas)
			}

			continue
		}

		if d.Err != nil || d.Renderer.Name() != c.engine || d.Player.Name != c.player {
			t.Errorf("%s: got engine %v player %q err %v, want %q and %q", c.name, d.Renderer, d.Player.Name, d.Err, c.engine, c.player)
		}
	}
}

func TestSpeechEngineCommands(t *testing.T) {
	t.Parallel()

	e := &espeakRenderer{bin: "espeak-ng"}
	v := scriptOf(t, "sp-rate-2").Voice // voice-rate:fast

	c := e.command("hello & goodbye", v, "en")
	if got := strings.Join(c.Args, " "); !strings.Contains(got, "-s 263") { // 175 x 1.5 = 262.5
		t.Errorf("fast speech has arguments %q, want 263 words a minute", got)
	}

	if !strings.Contains(string(c.Stdin), "hello &amp; goodbye") {
		t.Errorf("text is %q, want it XML escaped", c.Stdin)
	}

	v = scriptOf(t, "sp-pitch-2").Voice // voice-pitch:high is 260 Hz
	if got := strings.Join(e.command("x", v, "en").Args, " "); !strings.Contains(got, "-p 65") {
		t.Errorf("high pitch has arguments %q, want -p 65", got)
	}

	// voice-family: 'Announcer', female 2. An unlisted name is skipped, so the
	// next entry speaks; a name the machine does not list at all is still tried.
	v = scriptOf(t, "sp-fam-1").Voice

	e.listOnce.Do(func() {})

	if got := e.candidates(context.Background(), v.Voices); strings.Join(got, " ") != "announcer en+f3 en" {
		t.Errorf("candidates with no voice list = %v, want announcer, then the female voice, then the default", got)
	}

	e.list = map[string]bool{"en": true}
	if got := e.candidates(context.Background(), v.Voices); strings.Join(got, " ") != "en+f3 en" {
		t.Errorf("candidates without Announcer installed = %v, want the female voice and the default", got)
	}

	if got := strings.Join(e.command("x", v, "en+f3").Args, " "); !strings.Contains(got, "-v en+f3") {
		t.Errorf("female voice has arguments %q", got)
	}

	if got := e.candidates(context.Background(), scriptOf(t, "sp-fam-2").Voice.Voices); strings.Join(got, " ") != "en+m3 en" {
		t.Errorf("old male 3 candidates = %v", got)
	}

	v = scriptOf(t, "sp-stress-4").Voice // strong
	if !strings.Contains(string(e.command("x", v, "en").Stdin), `<emphasis level="strong">`) {
		t.Errorf("strong stress has SSML %q", e.command("x", v, "en").Stdin)
	}

	s := &sayRenderer{}
	v = scriptOf(t, "sp-pitch-2").Voice

	if mk := sayMarkup("one two", v); !strings.HasPrefix(mk, "[[pbas ") || !strings.HasSuffix(mk, "one two") {
		t.Errorf("say markup is %q", mk)
	}

	if args := strings.Join(s.command("x", scriptOf(t, "sp-rate-2").Voice, "/tmp/o.wav", "").Args, " "); !strings.Contains(args, "-r 263") {
		t.Errorf("say arguments %q, want 263 words a minute", args)
	}

	w := &sapiRenderer{shell: "powershell"}

	cmd := w.command("hi", scriptOf(t, "sp-rate-2").Voice, "C:\\o.wav")
	if got := strings.Join(cmd.Env, "\n"); !strings.Contains(got, "OWNFRAME_TTS_RATE=4") || !strings.Contains(got, "OWNFRAME_TTS_TEXT=hi") {
		t.Errorf("SAPI environment is %q, want rate 4 (x1.5) and the text", got)
	}

	// voice-family reaches SAPI as an ordered list, so a missing first choice
	// falls through to the next entry instead of to the default voice.
	fam := scriptOf(t, "sp-fam-1").Voice.Voices
	if got := sapiVoices(fam); got != "name:Announcer|hint:Female" {
		t.Errorf("'Announcer', female 2 is %q for SAPI", got)
	}

	if got := sapiVoices(scriptOf(t, "sp-fam-2").Voice.Voices); got != "hint:Male:Senior|hint:Neutral" {
		t.Errorf("old male 3, neutral is %q for SAPI", got)
	}

	if got := sapiVoices(scriptOf(t, "sp-fam-3").Voice.Voices); got != "" {
		t.Errorf("preserve is %q for SAPI, want the default voice", got)
	}

	for _, a := range cmd.Args {
		if strings.Contains(a, "hi") && a != sapiScript {
			t.Errorf("text leaked into the command line: %q", a)
		}
	}
}

func TestPlayButtonSpeaksTheExample(t *testing.T) {
	m := newFakeMachine(t, "linux", "espeak-ng", "paplay")
	app := newTestApp(t)
	app.speech = newSpeechSession(m.env())

	handled, err := app.handleSpeechAction(context.Background(), nil, speechPrefix+"sp-pause-1")
	if !handled || err != nil {
		t.Fatalf("handled=%v err=%v", handled, err)
	}

	app.speech.Wait()

	cmds := m.commands()
	if len(cmds) != 2 || cmds[0].Name != "espeak-ng" || cmds[1].Name != "paplay" {
		t.Fatalf("commands = %+v, want espeak-ng then paplay", cmds)
	}

	if len(m.wavs) != 1 {
		t.Fatalf("player got %d files", len(m.wavs))
	}

	// ticks 2 x 30 ms, pauses 200 + 1000 ms, and the words.
	pcm, err := speechParseWAV(m.wavs[0])
	if err != nil {
		t.Fatal(err)
	}

	if pcm.ms() < 1260+10 {
		t.Errorf("the played clip is %.0f ms, want at least the 1260 ms of ticks and pauses plus the words", pcm.ms())
	}

	// The nested child has its own button and says its own text.
	m2 := newFakeMachine(t, "linux", "espeak-ng", "paplay")
	app.speech = newSpeechSession(m2.env())

	if _, err = app.handleSpeechAction(context.Background(), nil, speechPrefix+"sp-speak-4-child"); err != nil {
		t.Fatal(err)
	}

	app.speech.Wait()

	if cmds = m2.commands(); len(cmds) == 0 || !strings.Contains(string(cmds[0].Stdin), speechChildText) {
		t.Errorf("the child button ran %+v, want it to say %q", cmds, speechChildText)
	}
}

func TestPlayButtonOfASkippedElementIsSilent(t *testing.T) {
	m := newFakeMachine(t, "linux", "espeak-ng", "paplay")
	app := newTestApp(t)
	app.speech = newSpeechSession(m.env())

	if _, err := app.handleSpeechAction(context.Background(), nil, speechPrefix+"sp-speak-1"); err != nil { // speak:never
		t.Fatal(err)
	}

	app.speech.Wait()

	if cmds := m.commands(); len(cmds) != 0 {
		t.Errorf("speak:never ran %+v, want nothing", cmds)
	}
}

func TestPlayButtonWithoutAVoiceSaysWhy(t *testing.T) {
	m := newFakeMachine(t, "linux")
	app := newTestApp(t)

	var logged []string

	app.speech = newSpeechSession(m.env())
	app.speech.logf = func(f string, a ...any) { logged = append(logged, f) }

	if _, err := app.handleSpeechAction(context.Background(), nil, speechPrefix+"sp-cue-1"); err != nil {
		t.Fatal(err)
	}

	if len(logged) != 1 || len(m.commands()) != 0 {
		t.Errorf("logged %v and ran %v, want one log line and no command", logged, m.commands())
	}

	if st := app.speech.Status(); !strings.Contains(st, "No voice on this machine") || !strings.Contains(st, "espeak-ng") {
		t.Errorf("status is %q", st)
	}
}

func TestStopEndsThePlayback(t *testing.T) {
	m := newFakeMachine(t, "linux", "espeak-ng", "paplay")
	m.block = true

	app := newTestApp(t)
	app.speech = newSpeechSession(m.env())

	if _, err := app.handleSpeechAction(context.Background(), nil, speechPrefix+"sp-cue-1"); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(5 * time.Second)

	for len(m.commands()) < 2 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}

	if len(m.commands()) < 2 {
		t.Fatal("the player never started")
	}

	if handled, err := app.handleSpeechAction(context.Background(), nil, speechStopAction); !handled || err != nil {
		t.Fatalf("stop: handled=%v err=%v", handled, err)
	}

	app.speech.Wait() // returns at once: the playback was cancelled

	if handled, _ := app.handleSpeechAction(context.Background(), nil, "tab-nav"); handled {
		t.Error("a tab button was taken for a speech action")
	}
}

func TestEveryExampleHasAScript(t *testing.T) {
	t.Parallel()

	for row, cases := range speechCases() {
		for _, c := range cases {
			sc, err := speechScriptFor(context.Background(), c.ID)
			if err != nil {
				t.Errorf("row %s, %s: %v", row, c.ID, err)

				continue
			}

			if !sc.Skipped && len(sc.Steps) == 0 {
				t.Errorf("row %s, %s has nothing to play", row, c.ID)
			}

			if c.Child {
				if _, err = speechScriptFor(context.Background(), c.ID+"-child"); err != nil {
					t.Errorf("row %s, %s child: %v", row, c.ID, err)
				}
			}
		}
	}
}

func TestSpeechTabHasPlayButtonsAndListeningText(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)

	var tab Tab

	for _, tb := range app.tabs {
		if tb.ID == "speech" {
			tab = tb
		}
	}

	if len(tab.Props) != 13 { // 13 rows cover 19 properties
		t.Fatalf("speech tab has %d rows", len(tab.Props))
	}

	for _, p := range tab.Props {
		if !strings.Contains(p.Description, "Heard as:") || !strings.Contains(p.Validate, "To listen:") {
			t.Errorf("row %s lacks its heard-as or to-listen text", p.Name)
		}

		if strings.Contains(p.Note, "plays no audio") {
			t.Errorf("row %s still says it plays no audio", p.Name)
		}

		html := p.Demo()
		if !strings.Contains(html, `data-action="`+speechPrefix) || !strings.Contains(html, `data-action="`+speechStopAction+`:`) {
			t.Errorf("row %s has no Play and Stop buttons", p.Name)
		}
	}
}

// clickSpeech clicks the box with id in the painted speech tab, the way a mouse
// does.
func clickSpeech(t *testing.T, page *ownframe.Page, id string) {
	t.Helper()

	for _, b := range page.Boxes() {
		if b.ID == id {
			if err := page.Click(context.Background(), b.X+b.W/2, b.Y+b.H/2); err != nil {
				t.Fatalf("click %s: %v", id, err)
			}

			return
		}
	}

	t.Fatalf("button %q not found in the painted page", id)
}

func boxText(t *testing.T, page *ownframe.Page, id string) string {
	t.Helper()

	for _, b := range page.Boxes() {
		if b.ID == id {
			return b.Text
		}
	}

	t.Fatalf("box %q not found", id)

	return ""
}

// TestMouseClickOnPlayAndStop clicks the painted buttons with page.Click, which
// hit-tests the display list like the window does, and checks that the click
// reaches the speech session and leaves a message in the status line.
func TestMouseClickOnPlayAndStop(t *testing.T) {
	m := newFakeMachine(t, "linux", "espeak-ng", "paplay")
	m.block = true

	app := newSpeechApp(t, m.env())

	// The page is as tall as the tab, so every button is inside the viewport.
	page, err := app.NewPage(context.Background(), "speech", 1000, 17000)
	if err != nil {
		t.Fatal(err)
	}

	engine := "sp-cue-0-engine"
	if got := boxText(t, page, engine); !strings.HasPrefix(got, "Voice: espeak-ng") {
		t.Fatalf("status line before any click is %q", got)
	}

	clickSpeech(t, page, "sp-cue-1-play")

	deadline := time.Now().Add(5 * time.Second)
	for len(m.commands()) < 2 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}

	if cmds := m.commands(); len(cmds) < 2 || cmds[0].Name != "espeak-ng" || cmds[1].Name != "paplay" {
		t.Fatalf("a click on Play ran %+v, want espeak-ng then paplay", cmds)
	}

	// The page tick reports on the playback, as the window runs it every frame.
	for app.speech.State().Phase != phasePlaying && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}

	if err = page.Testing().Tick(context.Background()); err != nil {
		t.Fatal(err)
	}

	if got := boxText(t, page, engine); !strings.HasPrefix(got, "Playing: cue:url(in.wav)") {
		t.Errorf("status line after Play is %q", got)
	}

	clickSpeech(t, page, "sp-cue-0-stop")
	app.speech.Wait()

	if got := boxText(t, page, engine); !strings.HasPrefix(got, "Stopped. Voice: espeak-ng") {
		t.Errorf("status line after Stop is %q", got)
	}

	// The same buttons lower down the tab, and a nested child's button.
	for _, id := range []string{"sp-volume-6-play", "sp-volume-6-child-play", "sp-as-5-play"} {
		clickSpeech(t, page, id)
		app.speech.Stop()
	}
}

func TestMouseClickWithoutAVoiceExplainsItself(t *testing.T) {
	m := newFakeMachine(t, "linux")

	app := newSpeechApp(t, m.env())
	app.speech.logf = func(string, ...any) {}

	page, err := app.NewPage(context.Background(), "speech", 1000, 17000)
	if err != nil {
		t.Fatal(err)
	}

	clickSpeech(t, page, "sp-speak-1-play")

	if got := boxText(t, page, "sp-speak-0-engine"); !strings.HasPrefix(got, "Cannot play: No voice on this machine") {
		t.Errorf("status line after a click with no voice is %q", got)
	}

	// With a voice, an element that speak skips says so instead of staying silent unexplained.
	app = newSpeechApp(t, newFakeMachine(t, "linux", "espeak-ng", "paplay").env())

	if page, err = app.NewPage(context.Background(), "speech", 1000, 17000); err != nil {
		t.Fatal(err)
	}

	clickSpeech(t, page, "sp-speak-1-play")

	if got := boxText(t, page, "sp-speak-0-engine"); !strings.HasPrefix(got, "Nothing to play: speak skips this element") {
		t.Errorf("status line after Play on speak:never is %q", got)
	}
}

func TestWSLUsesTheWindowsVoice(t *testing.T) {
	m := newFakeMachine(t, "linux", "powershell.exe", "wslpath")

	d := speechDetect(m.env())
	if d.Err != nil || d.Renderer.Name() != "Windows SAPI via WSL" || !d.Player.wsl {
		t.Fatalf("WSL without espeak-ng detected %+v", d)
	}

	// espeak-ng wins when it is installed.
	if d := speechDetect(newFakeMachine(t, "linux", "powershell.exe", "wslpath", "espeak-ng", "paplay").env()); d.Renderer.Name() != "espeak-ng" {
		t.Errorf("with espeak-ng installed the voice is %s", d.Renderer.Name())
	}

	// Without wslpath the Windows side cannot reach the file.
	if d := speechDetect(newFakeMachine(t, "linux", "powershell.exe").env()); d.Err == nil {
		t.Error("powershell.exe without wslpath was taken as a voice")
	}

	app := newTestApp(t)
	app.speech = newSpeechSession(m.env())

	if err := app.speech.Speak(context.Background(), scriptOf(t, "sp-cue-0")); err != nil {
		t.Fatal(err)
	}

	var ps, wsl int

	for _, c := range m.commands() {
		switch c.Name {
		case "wslpath":
			wsl++
		case "powershell.exe":
			ps++
		}
	}

	// WSL hands no variable to a Windows program unless WSLENV lists it.
	for _, c := range m.commands() {
		if c.Name != "powershell.exe" {
			continue
		}

		wslenv := ""

		for _, e := range c.Env {
			if v, ok := strings.CutPrefix(e, "WSLENV="); ok {
				wslenv = v
			}
		}

		for _, e := range c.Env {
			name, _, _ := strings.Cut(e, "=")
			if name != "WSLENV" && !strings.Contains(":"+wslenv+":", ":"+name+":") {
				t.Errorf("%s is not in WSLENV=%q, so PowerShell would read it as empty", name, wslenv)
			}
		}
	}

	// wslpath converts the file of the voice and the file of the player; the
	// PowerShell runs once to speak and once to play.
	if wsl != 2 || ps != 2 {
		t.Errorf("ran wslpath %d times and powershell.exe %d times, want 2 and 2: %+v", wsl, ps, m.commands())
	}
}

func TestPlanMsFollowsTheSteps(t *testing.T) {
	t.Parallel()

	// A step that sounds for 2000 ms and is drawn for 1000 ms, between two exact gaps.
	segs := []speechSeg{{RealMs: 100, PlanMs: 100}, {RealMs: 2000, PlanMs: 1000}, {RealMs: 300, PlanMs: 300}}

	for _, c := range []struct{ real, plan float64 }{
		{0, 0}, {50, 50}, {100, 100}, {1100, 600}, {2100, 1100}, {2250, 1250}, {2400, 1400}, {9999, 1400}, {-5, 0},
	} {
		if got := speechPlanMs(segs, c.real); math.Abs(got-c.plan) > 0.001 {
			t.Errorf("at %.0f ms of sound the playhead is at %.1f ms of plan, want %.1f", c.real, got, c.plan)
		}
	}
}

func TestMixSegmentsMatchTheClip(t *testing.T) {
	t.Parallel()

	out, segs, err := speechMixSegs(context.Background(), &fakeRenderer{}, scriptOf(t, "sp-pause-1"))
	if err != nil {
		t.Fatal(err)
	}

	total, plan := 0.0, 0.0
	for _, s := range segs {
		total += s.RealMs
		plan += s.PlanMs
	}

	if math.Abs(total-frames(out)) > 1 {
		t.Errorf("segments add up to %.1f ms but the clip is %.1f ms", total, frames(out))
	}

	// ticks are not drawn; the pauses and the text are: 200 + 1000 + the text.
	sc := scriptOf(t, "sp-pause-1")
	if want := 1200 + sc.Steps[2].PlanMs; math.Abs(plan-want) > 0.001 {
		t.Errorf("the plan draws %.1f ms, want %.1f", plan, want)
	}
}

// headX is the x of the playhead operation of a case, and whether it is drawn.
func headX(page *ownframe.Page, id string) (float64, bool) {
	d := page.Probe().Display()

	// The playhead leaves its own box as it moves, so it is looked for in the case.
	for _, b := range page.Boxes() {
		if b.ID == id+"-case" {
			if op := ownframe.Fill(d, b, speechHeadColor); op != nil {
				return op.X, true
			}
		}
	}

	return 0, false
}

// TestPlayheadSweepsWhileItPlays clicks Play and runs the page tick the way the
// window does: the example's box is outlined, the red playhead is drawn and
// moves right, the status line names the voice and the words, and Stop takes
// the playhead away again.
func TestPlayheadSweepsWhileItPlays(t *testing.T) {
	m := newFakeMachine(t, "linux", "espeak-ng", "paplay")
	m.block = true

	app := newSpeechApp(t, m.env())
	ctx := context.Background()

	page, err := app.NewPage(ctx, "speech", 1000, 17000)
	if err != nil {
		t.Fatal(err)
	}

	tick := func() {
		t.Helper()

		if err := page.Testing().Tick(ctx); err != nil {
			t.Fatal(err)
		}
	}

	tick()

	if _, ok := headX(page, "sp-pause-1"); ok {
		t.Fatal("the playhead is drawn before anything plays")
	}

	clickSpeech(t, page, "sp-pause-1-play")

	deadline := time.Now().Add(5 * time.Second)

	for app.speech.State().Phase != phasePlaying && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}

	tick()

	x0, ok := headX(page, "sp-pause-1")
	if !ok {
		t.Fatal("the playhead is not drawn while the clip plays")
	}

	if got := boxText(t, page, "sp-pause-0-engine"); !strings.HasPrefix(got, "Playing: pause:200ms strong") || !strings.Contains(got, "Saying: “On your marks, go”") {
		t.Errorf("status line while playing is %q", got)
	}

	time.Sleep(400 * time.Millisecond)
	tick()

	x1, _ := headX(page, "sp-pause-1")
	if !(x1 > x0) {
		t.Errorf("the playhead did not move: %.2f then %.2f", x0, x1)
	}

	// Another example's playhead stays hidden.
	if _, other := headX(page, "sp-pause-2"); other {
		t.Error("the playhead of an example that is not playing is drawn")
	}

	clickSpeech(t, page, "sp-pause-0-stop")
	tick()

	if _, still := headX(page, "sp-pause-1"); still {
		t.Error("the playhead is still drawn after Stop")
	}

	if got := boxText(t, page, "sp-pause-0-engine"); !strings.HasPrefix(got, "Stopped.") {
		t.Errorf("status line after Stop is %q", got)
	}
}

// TestStereoCheckSaysLeftThenRight mixes the Check L/R script: the first word
// is only in the left channel and the second only in the right one.
func TestStereoCheckSaysLeftThenRight(t *testing.T) {
	t.Parallel()

	out, segs, err := speechMixSegs(context.Background(), &fakeRenderer{}, speechStereoScript())
	if err != nil {
		t.Fatal(err)
	}

	if len(segs) != 3 {
		t.Fatalf("the stereo check has %d steps, want 3", len(segs))
	}

	firstEnd := speechSamples(segs[0].RealMs) * 2
	secondStart := speechSamples(segs[0].RealMs+segs[1].RealMs) * 2

	first, second := out[:firstEnd], out[secondStart:]
	if peakOf(first, 0) == 0 || peakOf(first, 1) != 0 {
		t.Errorf("Left is in the left ear %v and the right ear %v, want only the left", peakOf(first, 0), peakOf(first, 1))
	}

	if peakOf(second, 1) == 0 || peakOf(second, 0) != 0 {
		t.Errorf("Right is in the left ear %v and the right ear %v, want only the right", peakOf(second, 0), peakOf(second, 1))
	}
}

func TestStereoButtonIsOnTheBalanceRowOnly(t *testing.T) {
	t.Parallel()

	sp := newSpeechSession(speechRealEnv())

	if h := speechStatusHTML(speechBalanceFirst, sp); !strings.Contains(h, `data-action="`+speechStereoAction+":"+speechBalanceFirst+`"`) {
		t.Error("the voice-balance row has no Check L/R button")
	}

	if h := speechStatusHTML("sp-cue-0", sp); strings.Contains(h, speechStereoAction) {
		t.Error("another row has the Check L/R button")
	}

	m := newFakeMachine(t, "linux", "espeak-ng", "paplay")
	app := newSpeechApp(t, m.env())

	handled, err := app.handleSpeechAction(context.Background(), nil, speechStereoAction+":"+speechBalanceFirst)
	if !handled || err != nil {
		t.Fatalf("handled=%v err=%v", handled, err)
	}

	app.speech.Wait()

	// Two words are said, so the engine runs twice, and then the player once.
	var said []string

	for _, c := range m.commands() {
		if c.Name == "espeak-ng" {
			said = append(said, string(c.Stdin))
		}
	}

	if len(said) != 2 || !strings.Contains(said[0], "Left") || !strings.Contains(said[1], "Right") {
		t.Errorf("the stereo check said %q, want Left then Right", said)
	}
}

// TestPlayheadSurvivesTheWindowTick wires the page the way the window does
// (NewPage, then attachLive, which replaces the page tick) and checks that the
// playhead, the outline and the status line still follow a clip. Before the fix
// attachLive dropped the speech tick, so a click showed nothing in the window.
func TestPlayheadSurvivesTheWindowTick(t *testing.T) {
	m := newFakeMachine(t, "linux", "espeak-ng", "paplay")
	m.block = true

	app := newSpeechApp(t, m.env())
	ctx := context.Background()

	page, err := app.NewPage(ctx, "speech", 1000, 17000)
	if err != nil {
		t.Fatal(err)
	}

	attachLive(app, page, nil)

	clickSpeech(t, page, "sp-pause-1-play")

	deadline := time.Now().Add(5 * time.Second)
	for app.speech.State().Phase != phasePlaying && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}

	if err = page.Testing().Tick(ctx); err != nil {
		t.Fatal(err)
	}

	x0, ok := headX(page, "sp-pause-1")
	if !ok {
		t.Fatal("the playhead is not drawn while the clip plays under the window's tick")
	}

	if got := boxText(t, page, "sp-pause-0-engine"); !strings.HasPrefix(got, "Playing: ") {
		t.Errorf("status line while playing is %q", got)
	}

	time.Sleep(400 * time.Millisecond)

	if err = page.Testing().Tick(ctx); err != nil {
		t.Fatal(err)
	}

	if x1, _ := headX(page, "sp-pause-1"); !(x1 > x0) {
		t.Errorf("the playhead did not move: %.2f then %.2f", x0, x1)
	}

	app.speech.Stop()
}

// TestEveryRowSaysItsOwnPhrase checks the samples: every row has a phrase of
// its own that is as long as speechSampleText, so the 1360 ms of text the row
// descriptions give holds, and no two rows say the same words.
func TestEveryRowSaysItsOwnPhrase(t *testing.T) {
	t.Parallel()

	seen := map[string]string{}

	for row, cases := range speechCases() {
		for _, c := range cases {
			text := c.text()
			if c.Text != text {
				t.Errorf("%s of row %s has no sample text", c.ID, row)
			}

			if row == "speak-as" {
				continue // says the speak-as sentence, which has its own words
			}

			if text != speechPhrase(row) {
				t.Errorf("%s says %q, its row says %q", c.ID, text, speechPhrase(row))
			}
		}

		if row == "speak-as" {
			continue
		}

		p := speechPhrase(row)
		if n := len([]rune(p)); n != len([]rune(speechSampleText)) {
			t.Errorf("row %s phrase %q has %d characters, want %d", row, p, n, len([]rune(speechSampleText)))
		}

		if other, dup := seen[p]; dup {
			t.Errorf("rows %s and %s say the same phrase %q", other, row, p)
		}

		seen[p] = row
	}
}

// TestPlayheadFollowsThePlayersClock gives the Windows player a clock that
// stands at 0 and then runs: the first position line must not start the
// playhead, and a later one must start it at the time the clip began, which is
// that many milliseconds ago.
func TestPlayheadFollowsThePlayersClock(t *testing.T) {
	m := newFakeMachine(t, "linux", "powershell.exe", "wslpath")
	env := m.env()
	run := env.Run

	env.Run = func(ctx context.Context, c speechCmd) ([]byte, error) {
		isPlayer := c.Name == "powershell.exe" && c.OnLine != nil
		if isPlayer {
			c.OnLine(speechPosPrefix + "0") // the media clock has not started
			c.OnLine("not a position line")
			c.OnLine(speechPosPrefix + "700")
			c.OnLine = nil // the fake machine's own position line is not wanted here
		}

		return run(ctx, c)
	}

	s := newSpeechSession(env)

	var starts []time.Time

	now := time.Now()

	err := s.speak(context.Background(), scriptOf(t, "sp-cue-0"), func(i speakInfo) { starts = append(starts, i.Start) })
	if err != nil {
		t.Fatal(err)
	}

	if len(starts) != 1 {
		t.Fatalf("the playhead started %d times, want once (position 0 is not a start)", len(starts))
	}

	if got := now.Sub(starts[0]); got < 650*time.Millisecond || got > 800*time.Millisecond {
		t.Errorf("the clip began %v before the call, want about 700ms", got)
	}
}

func TestPlayScriptReportsItsPosition(t *testing.T) {
	t.Parallel()

	for _, want := range []string{"System.Windows.Media.MediaPlayer", "'POS '", "Media.SoundPlayer", "'PLAYING'"} {
		if !strings.Contains(speechPlayScript, want) {
			t.Errorf("the play script does not contain %q", want)
		}
	}
}

// TestSpeechTrimCutsTheSilenceAroundTheWords checks that speech with a long
// silence in front and behind it keeps only its words and a short margin.
func TestSpeechTrimCutsTheSilenceAroundTheWords(t *testing.T) {
	t.Parallel()

	const rate = speechMixRate

	at := func(ms float64) int { return int(ms / 1000 * rate) }

	s := make([]int16, at(190+1400+770)) // 190 ms of silence, 1.4 s of words, 770 ms of silence
	for i := at(190); i < at(190+1400); i++ {
		s[i] = int16(math.Sin(float64(i)*0.2) * 12000)
	}

	got := speechTrim(speechPCM{Rate: rate, Samples: s})

	// 1400 ms of words, a 30 ms lead and a 60 ms tail.
	if ms := got.ms(); ms < 1400+30+60-5 || ms > 1400+30+60+5 {
		t.Errorf("trimmed speech is %.0f ms, want about %d ms", ms, 1400+30+60)
	}

	// Silence all through is left alone, and so is speech with no silence.
	quiet := speechPCM{Rate: rate, Samples: make([]int16, 1000)}
	if got := speechTrim(quiet); len(got.Samples) != 1000 {
		t.Errorf("silence was trimmed to %d samples", len(got.Samples))
	}

	loud := speechPCM{Rate: rate, Samples: s[at(190):at(190+1400)]}
	if got := speechTrim(loud); len(got.Samples) < len(loud.Samples)-4 {
		t.Errorf("speech with no silence lost %d samples", len(loud.Samples)-len(got.Samples))
	}
}
