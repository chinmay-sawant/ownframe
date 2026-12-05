package main

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// This file is the part of the speech demo that differs per platform. It finds
// out which speech engine and which audio player the machine has, and builds
// the command lines for them:
//
//	Linux    espeak-ng or espeak says the words; paplay, pw-play, aplay or ffplay plays them
//	Windows  System.Speech (SAPI) through PowerShell says them and plays them
//	WSL      no espeak-ng: the same SAPI voice through powershell.exe of the Windows side
//	macOS    say says the words; afplay plays them
//	Android  needs the TextToSpeech bridge of the Android host; see speechAndroidHint
//
// Every command goes through speechEnv, so tests run the same code against a
// fake machine.

const (
	speechBaseWPM     = 175.0 // espeak words per minute at voice-rate normal
	speechMinWPM      = 80.0
	speechMaxWPM      = 450.0
	speechEspeakPitch = 99.0  // espeak -p runs 0 to 99
	speechHzPerPoint  = 4.0   // 200 Hz (medium) is espeak pitch 50
	speechSayBaseRate = 175.0 // say -r words per minute at normal
	speechSayPitchMid = 46.0  // say [[pbas]] at 200 Hz
	speechSayModMid   = 30.0  // say [[pmod]] at a 100 Hz range
	speechSayLimit    = 127.0
	speechSapiMax     = 10.0 // System.Speech Rate runs -10 to 10
	speechSapiBase    = 3.0  // Rate 10 is three times faster than normal
	speechSampleRate  = 22050
)

// speechAndroidHint is shown on Android until the host bridge exists.
const speechAndroidHint = "Android speech needs the android.speech.tts.TextToSpeech bridge of examples/android-host, which this build does not include"

// speechCmd is one command to run.
type speechCmd struct {
	Name  string
	Args  []string
	Stdin []byte
	Env   []string
	// OnLine, when set, is called with every line the command writes to
	// stdout, as it is written. The player uses it to tell the page the moment
	// its sound starts.
	OnLine func(line string)
}

// speechEnv is the machine the speech demo runs on.
type speechEnv struct {
	GOOS     string
	LookPath func(string) (string, error)
	// Run runs cmd to the end and returns what it wrote to stdout.
	Run func(ctx context.Context, cmd speechCmd) ([]byte, error)
	// TempFile makes an empty file with the extension and returns its path
	// and a function that deletes it.
	TempFile func(ext string) (string, func(), error)
}

// speechRealEnv is the machine this process runs on.
func speechRealEnv() speechEnv {
	return speechEnv{GOOS: runtime.GOOS, LookPath: exec.LookPath, Run: speechExec, TempFile: speechTempFile}
}

func speechExec(ctx context.Context, c speechCmd) ([]byte, error) {
	cmd := exec.CommandContext(ctx, c.Name, c.Args...) //nolint:gosec // the command names are the fixed engines of speechDetect and the arguments are numbers and temp file names
	cmd.Env = append(os.Environ(), c.Env...)

	if c.Stdin != nil {
		cmd.Stdin = bytes.NewReader(c.Stdin)
	}

	var out, errOut bytes.Buffer

	cmd.Stdout, cmd.Stderr = &out, &errOut

	if c.OnLine != nil {
		cmd.Stdout = io.MultiWriter(&out, &lineWriter{fn: c.OnLine})
	}

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		return nil, fmt.Errorf("%s: %w: %s", c.Name, err, strings.TrimSpace(errOut.String()))
	}

	return out.Bytes(), nil
}

// lineWriter calls fn with each complete line written to it.
type lineWriter struct {
	fn  func(string)
	buf []byte
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.buf = append(w.buf, p...)

	for {
		i := bytes.IndexByte(w.buf, '\n')
		if i < 0 {
			return len(p), nil
		}

		w.fn(strings.TrimSpace(string(w.buf[:i])))
		w.buf = w.buf[i+1:]
	}
}

func speechTempFile(ext string) (string, func(), error) {
	f, err := os.CreateTemp("", "ownframe-speech-*"+ext)
	if err != nil {
		return "", nil, err
	}

	name := f.Name()

	if err = f.Close(); err != nil {
		return "", nil, err
	}

	return name, func() { _ = os.Remove(name) }, nil
}

// speechPlayer plays a WAV file and returns when it has finished.
type speechPlayer struct {
	Name string
	cmd  func(path string) speechCmd
	// wsl is true when the player is a Windows program run from WSL: it is
	// given the Windows spelling of the path of the file.
	wsl bool
	// Latency is about how long the player takes to start making sound, so the
	// playhead starts when the sound does.
	Latency time.Duration
	// Marks is true when the player says where it is in the clip, with lines
	// that start speechPosPrefix, or with a speechPlayMarker line when it cannot.
	// The playhead then follows the player and not the Latency guess, which is
	// off by a few hundred milliseconds and by a different amount each time.
	Marks bool
}

// speechPlayMarker is the line the fallback Windows player writes when it starts the sound.
const speechPlayMarker = "PLAYING"

// speechPosPrefix starts the lines in which the Windows player says where it is in the clip.
const speechPosPrefix = "POS "

const (
	speechLatencyNative  = 80 * time.Millisecond   // paplay, afplay and friends
	speechLatencyPowerSh = 1100 * time.Millisecond // starting a PowerShell and loading its media player
)

// speechWindowsPowerShell lists where the Windows PowerShell is looked for from
// WSL: on the PATH, and at its fixed place on the mounted C: drive.
//
//nolint:gochecknoglobals // read-only list of the demo
var speechWindowsPowerShell = []string{"powershell.exe", "/mnt/c/Windows/System32/WindowsPowerShell/v1.0/powershell.exe"}

// speechWslPath is the Windows spelling of a WSL path, such as
// \\wsl.localhost\Ubuntu\tmp\clip.wav, made by wslpath.
func speechWslPath(ctx context.Context, env speechEnv, path string) (string, error) {
	out, err := env.Run(ctx, speechCmd{Name: "wslpath", Args: []string{"-w", path}})
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(out)), nil
}

// speechDetected is the engine and player found on a machine, or why there is
// none.
type speechDetected struct {
	Renderer speechRenderer
	Player   speechPlayer
	Err      error
}

// speechDetect looks for a speech engine and an audio player.
func speechDetect(env speechEnv) speechDetected {
	switch env.GOOS {
	case "linux":
		return speechDetectLinux(env)
	case "darwin":
		return speechDetectDarwin(env)
	case "windows":
		return speechDetectWindows(env)
	case "android":
		return speechDetected{Err: errors.New(speechAndroidHint)}
	}

	return speechDetected{Err: fmt.Errorf("no speech engine is wired for %s", env.GOOS)}
}

func (e speechEnv) has(name string) bool {
	_, err := e.LookPath(name)

	return err == nil
}

func (e speechEnv) first(names ...string) string {
	for _, n := range names {
		if e.has(n) {
			return n
		}
	}

	return ""
}

func speechDetectLinux(env speechEnv) speechDetected {
	engine := env.first("espeak-ng", "espeak")
	if engine == "" {
		if d, ok := speechDetectWSL(env); ok {
			return d
		}

		return speechDetected{Err: errors.New("no speech engine found: install espeak-ng (for example sudo apt install espeak-ng)")}
	}

	play := env.first("paplay", "pw-play", "aplay", "ffplay")
	if play == "" {
		return speechDetected{Err: errors.New("no audio player found: install pulseaudio-utils, pipewire or alsa-utils")}
	}

	return speechDetected{
		Renderer: &espeakRenderer{env: env, bin: engine},
		Player: speechPlayer{Name: play, Latency: speechLatencyNative, cmd: func(path string) speechCmd {
			if play == "ffplay" {
				return speechCmd{Name: play, Args: []string{"-nodisp", "-autoexit", "-loglevel", "quiet", path}}
			}

			return speechCmd{Name: play, Args: []string{path}}
		}},
	}
}

// speechDetectWSL uses the Windows voice from inside WSL, when there is no
// Linux engine: PowerShell of the Windows side says the words into a file on
// the WSL disk and plays the mixed file.
func speechDetectWSL(env speechEnv) (speechDetected, bool) {
	ps := env.first(speechWindowsPowerShell...)
	if ps == "" || !env.has("wslpath") {
		return speechDetected{}, false
	}

	return speechDetected{
		Renderer: &sapiRenderer{env: env, shell: ps, wsl: true},
		Player: speechPlayer{Name: "Windows MediaPlayer (WSL)", wsl: true, Marks: true, Latency: speechLatencyPowerSh, cmd: func(path string) speechCmd {
			c := speechWindowsPlayer(ps)(path)
			c.Env = speechWslEnv(c.Env)

			return c
		}},
	}, true
}

// speechWslEnv adds to env the WSLENV variable that lets a Windows program run
// from WSL see the variables of env. WSL hands none of them over otherwise, and
// the program would read every one of them as empty.
func speechWslEnv(env []string) []string {
	names := make([]string, 0, len(env)+1)

	if have := os.Getenv("WSLENV"); have != "" {
		names = append(names, have)
	}

	for _, kv := range env {
		if name, _, ok := strings.Cut(kv, "="); ok {
			names = append(names, name)
		}
	}

	return append(env, "WSLENV="+strings.Join(names, ":"))
}

// speechPlayScript plays the WAV file OWNFRAME_TTS_WAV and returns when it has
// finished. It plays with the WPF MediaPlayer: on a WSL2 machine the Windows
// Media.SoundPlayer ran without an error and made no sound on any output device,
// while MediaPlayer reached the default one. SoundPlayer stays as the fallback
// for a PowerShell that has no PresentationCore (PowerShell 7).
//
// While the clip plays the script writes "POS <ms>" about every 40 ms: where the
// player is in the clip. The media clock starts a few hundred milliseconds after
// Play() returns, and by a different amount every time, so the page follows
// these lines and not the wall clock. The fallback writes "PLAYING" once instead.
const speechPlayScript = `try {` +
	`Add-Type -AssemblyName PresentationCore;` +
	`$m = New-Object System.Windows.Media.MediaPlayer;` +
	`$m.Open([uri]$env:OWNFRAME_TTS_WAV);` +
	`$t = [Diagnostics.Stopwatch]::StartNew();` +
	`while (-not $m.NaturalDuration.HasTimeSpan) { if ($t.Elapsed.TotalSeconds -gt 5) { throw 'the clip did not open' }; Start-Sleep -Milliseconds 20 };` +
	`$ms = $m.NaturalDuration.TimeSpan.TotalMilliseconds;` +
	`$m.Play();` +
	`$t.Restart();` +
	`while ($m.Position.TotalMilliseconds -lt $ms - 20 -and $t.ElapsedMilliseconds -lt $ms + 2000) {` +
	`[Console]::Out.WriteLine('POS ' + [int]$m.Position.TotalMilliseconds); [Console]::Out.Flush(); Start-Sleep -Milliseconds 40 };` +
	`Start-Sleep -Milliseconds 150;` +
	`$m.Close()` +
	`} catch { [Console]::Out.WriteLine('PLAYING'); [Console]::Out.Flush(); (New-Object Media.SoundPlayer $env:OWNFRAME_TTS_WAV).PlaySync() }`

// speechWindowsPlayer plays a WAV file with the Windows media player of PowerShell shell.
func speechWindowsPlayer(shell string) func(path string) speechCmd {
	return func(path string) speechCmd {
		return speechCmd{Name: shell, Args: []string{"-NoProfile", "-NonInteractive", "-Command", speechPlayScript},
			Env: []string{"OWNFRAME_TTS_WAV=" + path}}
	}
}

func speechDetectDarwin(env speechEnv) speechDetected {
	if !env.has("say") || !env.has("afplay") {
		return speechDetected{Err: errors.New("macOS say and afplay were not found on the PATH")}
	}

	return speechDetected{
		Renderer: &sayRenderer{env: env},
		Player:   speechPlayer{Name: "afplay", Latency: speechLatencyNative, cmd: func(path string) speechCmd { return speechCmd{Name: "afplay", Args: []string{path}} }},
	}
}

func speechDetectWindows(env speechEnv) speechDetected {
	ps := env.first("powershell", "pwsh")
	if ps == "" {
		return speechDetected{Err: errors.New("PowerShell was not found on the PATH")}
	}

	return speechDetected{
		Renderer: &sapiRenderer{env: env, shell: ps},
		Player:   speechPlayer{Name: ps + " MediaPlayer", Marks: true, Latency: speechLatencyPowerSh, cmd: speechWindowsPlayer(ps)},
	}
}

// speechEmphasis is the SSML emphasis level of a voice-stress value, "" for
// normal.
func speechEmphasis(stress string) string {
	switch stress {
	case "strong", "moderate", "reduced", "none":
		return stress
	}

	return ""
}

// speechSSML wraps text in the SSML of the properties a Speech Synthesis
// engine reads: emphasis, and prosody when prosody is not empty.
func speechSSML(text, emphasis, prosody string) string {
	var esc bytes.Buffer

	_ = xml.EscapeText(&esc, []byte(text))

	body := esc.String()
	if emphasis != "" {
		body = `<emphasis level="` + emphasis + `">` + body + `</emphasis>`
	}

	if prosody != "" {
		body = `<prosody ` + prosody + `>` + body + `</prosody>`
	}

	return `<speak version="1.0" xml:lang="en-US">` + body + `</speak>`
}

// espeakRenderer says words with espeak-ng or espeak. Its audio comes back on
// stdout, so nothing is written to disk.
type espeakRenderer struct {
	env speechEnv
	bin string

	listOnce sync.Once
	list     map[string]bool
	used     atomic.Value
}

func (e *espeakRenderer) Name() string { return e.bin }

func (e *espeakRenderer) Honors() map[string]bool {
	return map[string]bool{"rate": true, "pitch": true, "stress": true, "family": true}
}

func (e *espeakRenderer) Render(ctx context.Context, text string, v speechVoiceParams) (speechPCM, error) {
	var lastErr error

	for _, voice := range e.candidates(ctx, v.Voices) {
		out, err := e.env.Run(ctx, e.command(text, v, voice))
		if err == nil {
			e.used.Store(voice)

			return speechParseWAV(out)
		}

		if ctx.Err() != nil {
			return speechPCM{}, ctx.Err()
		}

		lastErr = err
	}

	return speechPCM{}, lastErr
}

// LastVoice is the espeak voice the last Render spoke with.
func (e *espeakRenderer) LastVoice() string {
	v, _ := e.used.Load().(string)

	return "espeak voice " + v
}

// candidates is the espeak voices to try for voice-family, first choice first,
// ending with the default voice: a generic female or male voice is the f3 or
// m3 variant of English, and a named voice is passed on as written when
// espeak lists it.
func (e *espeakRenderer) candidates(ctx context.Context, voices []speechVoice) []string {
	known := e.knownVoices(ctx)

	var out []string

	for _, v := range voices {
		switch v.Kind {
		case "female":
			out = append(out, "en+f3")
		case "male":
			out = append(out, "en+m3")
		case "named":
			name := strings.ToLower(strings.TrimSpace(v.Text))
			if name != "" && !strings.ContainsAny(name, " /\\") && (known == nil || known[name]) {
				out = append(out, name)
			}
		}
	}

	return append(out, "en")
}

// knownVoices is the set of voice names espeak lists, or nil when the list
// cannot be read, in which case every name is tried.
func (e *espeakRenderer) knownVoices(ctx context.Context) map[string]bool {
	e.listOnce.Do(func() {
		out, err := e.env.Run(ctx, speechCmd{Name: e.bin, Args: []string{"--voices"}})
		if err != nil {
			return
		}

		e.list = map[string]bool{}

		for _, line := range strings.Split(string(out), "\n")[1:] {
			f := strings.Fields(line)
			if len(f) < 5 { //nolint:mnd // columns: Pty Language Age/Gender VoiceName File
				continue
			}

			for _, name := range []string{f[1], f[3], f[4]} { //nolint:mnd // the language, the name and the file columns
				e.list[strings.ToLower(name)] = true
				e.list[strings.ToLower(strings.TrimPrefix(name[strings.LastIndex(name, "/")+1:], "/"))] = true
			}
		}
	})

	return e.list
}

// command is the espeak command line: -s words per minute for voice-rate, -p
// 0 to 99 for voice-pitch (200 Hz is 50), -v the voice for voice-family, and
// -m with SSML on stdin for voice-stress. espeak has no pitch-range option,
// so voice-range is not applied.
func (e *espeakRenderer) command(text string, v speechVoiceParams, voice string) speechCmd {
	wpm := math.Min(math.Max(speechBaseWPM*v.Rate, speechMinWPM), speechMaxWPM)
	pitch := math.Min(math.Max(v.PitchHz/speechHzPerPoint, 0), speechEspeakPitch)

	args := []string{"--stdout", "-m", "-s", strconv.Itoa(int(math.Round(wpm))), "-p", strconv.Itoa(int(math.Round(pitch))), "-v", voice}

	return speechCmd{Name: e.bin, Args: args, Stdin: []byte(speechSSML(text, speechEmphasis(v.Stress), ""))}
}

// sayRenderer says words with the macOS say command, which writes a WAV file.
type sayRenderer struct {
	env  speechEnv
	used atomic.Value
}

func (s *sayRenderer) Name() string { return "say" }

func (s *sayRenderer) Honors() map[string]bool {
	return map[string]bool{"rate": true, "pitch": true, "range": true, "stress": true, "family": true}
}

func (s *sayRenderer) Render(ctx context.Context, text string, v speechVoiceParams) (speechPCM, error) {
	path, done, err := s.env.TempFile(".wav")
	if err != nil {
		return speechPCM{}, err
	}

	defer done()

	var lastErr error

	for _, voice := range sayCandidates(v.Voices) {
		if _, err = s.env.Run(ctx, s.command(text, v, path, voice)); err != nil {
			if ctx.Err() != nil {
				return speechPCM{}, ctx.Err()
			}

			lastErr = err

			continue
		}

		s.used.Store(voice)

		data, readErr := os.ReadFile(path) //nolint:gosec // the temp file made above
		if readErr != nil {
			return speechPCM{}, readErr
		}

		return speechParseWAV(data)
	}

	return speechPCM{}, lastErr
}

// LastVoice is the macOS voice the last Render spoke with.
func (s *sayRenderer) LastVoice() string {
	v, _ := s.used.Load().(string)
	if v == "" {
		return "the default macOS voice"
	}

	return "macOS voice " + v
}

// command is the say command line. say reads its pitch and range from
// embedded commands: [[pbas n]] is the baseline pitch and [[pmod n]] the
// modulation, both 0 to 127, and [[emph +]] stresses the next word.
func (s *sayRenderer) command(text string, v speechVoiceParams, out, voice string) speechCmd {
	rate := math.Min(math.Max(speechSayBaseRate*v.Rate, speechMinWPM), speechMaxWPM)
	args := []string{"-o", out, "--data-format=LEI16@" + strconv.Itoa(speechSampleRate), "-r", strconv.Itoa(int(math.Round(rate)))}

	if voice != "" {
		args = append(args, "-v", voice)
	}

	return speechCmd{Name: "say", Args: append(args, "-f", "-"), Stdin: []byte(sayMarkup(text, v))}
}

// sayCandidates is the macOS voices to try for voice-family, first choice first,
// ending with the default voice (""): Samantha for a female voice, Alex for a
// male one and a named voice as written.
func sayCandidates(voices []speechVoice) []string {
	var out []string

	for _, v := range voices {
		switch v.Kind {
		case "female":
			out = append(out, "Samantha")
		case "male":
			out = append(out, "Alex")
		case "named":
			out = append(out, v.Text)
		}
	}

	return append(out, "")
}

func sayMarkup(text string, v speechVoiceParams) string {
	var b strings.Builder

	if v.PitchSet {
		pbas := speechSayPitchMid + speechSemitones*math.Log2(math.Max(v.PitchHz, 1)/speechPitchMedium)
		fmt.Fprintf(&b, "[[pbas %d]] ", int(math.Min(math.Max(pbas, 0), speechSayLimit)))
	}

	if v.RangeSet {
		pmod := speechSayModMid * v.RangeHz / speechRangeMedium
		fmt.Fprintf(&b, "[[pmod %d]] ", int(math.Min(math.Max(pmod, 0), speechSayLimit)))
	}

	mark := ""

	switch speechEmphasis(v.Stress) {
	case "strong", "moderate":
		mark = "[[emph +]] "
	case "reduced", "none":
		mark = "[[emph -]] "
	}

	for _, w := range strings.Fields(text) {
		b.WriteString(mark + w + " ")
	}

	return strings.TrimSpace(b.String())
}

// sapiRenderer says words with System.Speech, the Windows SAPI engine, driven
// through PowerShell. The parameters travel in environment variables, so no
// text is ever pasted into the script.
type sapiRenderer struct {
	env   speechEnv
	shell string
	// wsl is true when shell is the Windows PowerShell run from WSL.
	wsl  bool
	used atomic.Value
}

func (s *sapiRenderer) Name() string {
	if s.wsl {
		return "Windows SAPI via WSL"
	}

	return "Windows SAPI"
}

func (s *sapiRenderer) Honors() map[string]bool {
	return map[string]bool{"rate": true, "pitch": true, "stress": true, "family": true}
}

// sapiScript says OWNFRAME_TTS_SSML, or the plain text when the SSML is
// refused, into the WAV file OWNFRAME_TTS_OUT, and prints the name of the voice
// that spoke. OWNFRAME_TTS_VOICES lists the voices to try for voice-family,
// first choice first, as name:<voice name> or hint:<gender>[:<age>] entries
// separated by |; the first the machine has is used.
const sapiScript = `Add-Type -AssemblyName System.Speech;` +
	`$s = New-Object System.Speech.Synthesis.SpeechSynthesizer;` +
	`$s.SetOutputToWaveFile($env:OWNFRAME_TTS_OUT);` +
	`$s.Rate = [int]$env:OWNFRAME_TTS_RATE;` +
	`$s.Volume = 100;` +
	`foreach ($c in ($env:OWNFRAME_TTS_VOICES -split '\|')) {` +
	`if (-not $c) { continue };` +
	`$p = $c -split ':';` +
	`try {` +
	`if ($p[0] -eq 'name') { $s.SelectVoice($p[1]) }` +
	`elseif ($p.Count -gt 2) { $s.SelectVoiceByHints([System.Speech.Synthesis.VoiceGender]$p[1], [System.Speech.Synthesis.VoiceAge]$p[2]) }` +
	`else { $s.SelectVoiceByHints([System.Speech.Synthesis.VoiceGender]$p[1]) };` +
	`break` +
	`} catch {} };` +
	`try { $s.SpeakSsml($env:OWNFRAME_TTS_SSML) } catch { $s.Speak($env:OWNFRAME_TTS_TEXT) };` +
	`[Console]::Out.Write($s.Voice.Name);` +
	`$s.Dispose()`

func (s *sapiRenderer) Render(ctx context.Context, text string, v speechVoiceParams) (speechPCM, error) {
	path, done, err := s.env.TempFile(".wav")
	if err != nil {
		return speechPCM{}, err
	}

	defer done()

	out := path
	if s.wsl {
		if out, err = speechWslPath(ctx, s.env, path); err != nil {
			return speechPCM{}, err
		}
	}

	name, err := s.env.Run(ctx, s.command(text, v, out))
	if err != nil {
		return speechPCM{}, err
	}

	s.used.Store(strings.TrimSpace(string(name)))

	data, err := os.ReadFile(path) //nolint:gosec // the temp file made above
	if err != nil {
		return speechPCM{}, err
	}

	return speechParseWAV(data)
}

// LastVoice is the SAPI voice the last Render spoke with.
func (s *sapiRenderer) LastVoice() string {
	v, _ := s.used.Load().(string)
	if v == "" {
		return "the default Windows voice"
	}

	return v
}

// sapiVoices lists the voices to try for voice-family as the entries
// sapiScript reads. A quoted name is tried by name and a generic voice by its
// gender, with its age when it says child, young or old.
func sapiVoices(voices []speechVoice) string {
	var out []string

	for _, c := range voices {
		switch c.Kind {
		case "named":
			out = append(out, "name:"+c.Text)
		case "female", "male", "neutral":
			hint := "hint:" + strings.ToUpper(c.Kind[:1]) + c.Kind[1:]

			switch c.Age {
			case "child":
				hint += ":Child"
			case "young":
				hint += ":Teen"
			case "old":
				hint += ":Senior"
			}

			out = append(out, hint)
		}
	}

	return strings.Join(out, "|")
}

// command runs sapiScript. voice-rate maps to the Rate property, -10 to 10 with
// 10 about three times faster; voice-pitch is a prosody pitch in semitones from
// 200 Hz; voice-family is passed as the list sapiVoices makes. SAPI has no
// pitch-range control, so voice-range is not applied.
func (s *sapiRenderer) command(text string, v speechVoiceParams, out string) speechCmd {
	rate := math.Min(math.Max(math.Round(speechSapiMax*math.Log(v.Rate)/math.Log(speechSapiBase)), -speechSapiMax), speechSapiMax)

	prosody := ""
	if v.PitchSet {
		prosody = fmt.Sprintf(`pitch="%+.0fst"`, speechSemitones*math.Log2(math.Max(v.PitchHz, 1)/speechPitchMedium))
	}

	env := []string{
		"OWNFRAME_TTS_OUT=" + out, "OWNFRAME_TTS_RATE=" + strconv.Itoa(int(rate)), "OWNFRAME_TTS_VOICES=" + sapiVoices(v.Voices),
		"OWNFRAME_TTS_TEXT=" + text,
		"OWNFRAME_TTS_SSML=" + speechSSML(text, speechEmphasis(v.Stress), prosody),
	}

	if s.wsl {
		env = speechWslEnv(env)
	}

	return speechCmd{Name: s.shell, Args: []string{"-NoProfile", "-NonInteractive", "-Command", sapiScript}, Env: env}
}
