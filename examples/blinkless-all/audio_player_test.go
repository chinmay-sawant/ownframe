package main

import (
	"bytes"
	"context"
	"errors"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio/mp3"

	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe/examples/music"
)

// These tests play the Audio player tab against a fake voice and a fake audio
// context, so no sound card is needed. What they cannot say is how the real
// clip sounds; TestBundledClipDecodes checks that the bytes decode.

// fakeAudioVoice is a voice the test moves by hand.
type fakeAudioVoice struct {
	mu      sync.Mutex
	playing bool
	pos     time.Duration
	dur     time.Duration
	volume  float64
	closed  bool
}

func (f *fakeAudioVoice) Play()  { f.set(func() { f.playing = true }) }
func (f *fakeAudioVoice) Pause() { f.set(func() { f.playing = false }) }

func (f *fakeAudioVoice) Close() error {
	f.set(func() { f.closed, f.playing = true, false })

	return nil
}

func (f *fakeAudioVoice) SetVolume(v float64) { f.set(func() { f.volume = v }) }

func (f *fakeAudioVoice) Seek(at time.Duration) error {
	f.set(func() { f.pos = at })

	return nil
}

func (f *fakeAudioVoice) Playing() bool { return get(f, func() bool { return f.playing }) }
func (f *fakeAudioVoice) Position() time.Duration {
	return get(f, func() time.Duration { return f.pos })
}
func (f *fakeAudioVoice) Duration() time.Duration {
	return get(f, func() time.Duration { return f.dur })
}
func (f *fakeAudioVoice) Volume() float64 { return get(f, func() float64 { return f.volume }) }

func (f *fakeAudioVoice) set(fn func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn()
}

func get[T any](f *fakeAudioVoice, fn func() T) T {
	f.mu.Lock()
	defer f.mu.Unlock()

	return fn()
}

// at moves the sound to pos, as the sound card would.
func (f *fakeAudioVoice) at(pos time.Duration) { f.set(func() { f.pos = pos }) }

// finish ends the sound.
func (f *fakeAudioVoice) finish() { f.set(func() { f.playing, f.pos = false, f.dur }) }

const fakeAudioLength = 100 * time.Second

// audioRig is the tab open in a page, with the fake voice the engine opened.
type audioRig struct {
	t     *testing.T
	app   *App
	page  *ownframe.Page
	mu    sync.Mutex
	voice *fakeAudioVoice
}

// newAudioRig opens the Audio player tab on a machine whose audio context is
// made by ctxFn.
func newAudioRig(t *testing.T, ctxFn func() error) *audioRig {
	t.Helper()

	r := &audioRig{t: t}
	env := audioEnv{
		Context: ctxFn,
		Open: func([]byte) (music.Voice, error) {
			r.mu.Lock()
			defer r.mu.Unlock()
			r.voice = &fakeAudioVoice{dur: fakeAudioLength}

			return r.voice, nil
		},
	}

	r.app = newTestApp(t)
	r.app.audio = newAudioSession(env)
	r.app.bindAudio()

	t.Cleanup(r.app.audio.Close)

	page, err := r.app.NewPage(context.Background(), audioTabID, 1000, 2500)
	if err != nil {
		t.Fatal(err)
	}

	r.page = page

	return r
}

func audioOK() error { return nil }

func (r *audioRig) tick() {
	r.t.Helper()

	if err := r.page.Testing().Tick(context.Background()); err != nil {
		r.t.Fatal(err)
	}
}

// click presses the painted button with id, the way a mouse does.
func (r *audioRig) click(id string) {
	r.t.Helper()
	clickSpeech(r.t, r.page, id)
}

// waitFor ticks the page until the player is in phase.
func (r *audioRig) waitFor(phase audioPhase) {
	r.t.Helper()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		r.tick()

		if r.app.audio.State().Phase == phase {
			return
		}

		time.Sleep(2 * time.Millisecond)
	}

	r.t.Fatalf("player stayed in phase %d, want %d", r.app.audio.State().Phase, phase)
}

// start presses Play and waits until the voice is playing.
func (r *audioRig) start() *fakeAudioVoice {
	r.t.Helper()

	r.click(audioPlayID)
	r.waitFor(audioPlaying)

	r.mu.Lock()
	defer r.mu.Unlock()

	return r.voice
}

// barPx is the painted width of the progress fill, in CSS px, read from the
// display list.
func (r *audioRig) barPx() float64 {
	r.t.Helper()

	return r.fillPx(audioFillID, audioFillColor)
}

func (r *audioRig) fillPx(id string, color [3]float64) float64 {
	r.t.Helper()

	d := r.page.Probe().Display()

	for _, b := range r.page.Boxes() {
		if b.ID != id {
			continue
		}

		// The tick resizes the fill in place, so its centre can lie outside
		// its box: match by colour, left edge and top edge instead.
		x, y, _, _ := ownframe.BoxUnits(d, b)

		for i := range d.Ops {
			op := &d.Ops[i]
			if math.Abs(op.X-x) < 0.5 && math.Abs(op.Y-y) < 0.5 && op.Alpha > 0.5 &&
				math.Abs(op.R-color[0]) < 0.02 && math.Abs(op.G-color[1]) < 0.02 && math.Abs(op.B-color[2]) < 0.02 {

				return op.W / d.PointsPerPixel
			}
		}
	}

	r.t.Fatalf("no fill painted in box %q", id)

	return 0
}

func audioNear(got, want float64) bool { return math.Abs(got-want) < 0.6 }

func TestBundledClipDecodes(t *testing.T) {
	t.Parallel()

	if len(audioClipData) < 100_000 {
		t.Fatalf("bundled clip is %d bytes", len(audioClipData))
	}

	stream, err := mp3.DecodeWithSampleRate(audioSampleRate, bytes.NewReader(audioClipData))
	if err != nil {
		t.Fatal(err)
	}

	secs := float64(stream.Length()) / 4 / audioSampleRate // 16-bit stereo
	if math.Abs(secs-audioClipSeconds) > 2 {
		t.Errorf("clip decodes to %.1f s, the page says %d s", secs, audioClipSeconds)
	}

	clip, err := audioClipResolver{}.Resolve(context.Background(), "", 0)
	if err != nil || len(clip.Data) != len(audioClipData) {
		t.Fatalf("resolver gave %d bytes, %v", len(clip.Data), err)
	}

	for name, v := range map[string]string{"title": clip.Title, "creator": clip.Creator, "license": clip.License, "url": clip.URL} {
		if v == "" {
			t.Errorf("clip has no %s", name)
		}
	}
}

func TestAudioTabShowsCreditAndControls(t *testing.T) {
	r := newAudioRig(t, audioOK)

	for _, id := range []string{audioPlayID, "au-stop", audioTimeID, audioStatusID, "au-vol-up", "au-vol-down", audioVolText, audioFillID} {
		if boxText(t, r.page, id) == "" && id != audioFillID {
			t.Errorf("box %s has no text", id)
		}
	}

	page := r.app.Page(audioTabID)
	for _, want := range []string{audioClipTitle, "btahir", "CC0 1.0 Universal", "github.com/btahir/open-lofi"} {
		if !strings.Contains(page, want) {
			t.Errorf("the tab does not credit %q", want)
		}
	}

	if got := boxText(t, r.page, audioTimeID); got != "0:00 / 1:37" {
		t.Errorf("time before playing is %q", got)
	}

	if got := boxText(t, r.page, audioStatusID); !strings.HasPrefix(got, "Ready.") {
		t.Errorf("status before playing is %q", got)
	}

	if px := r.barPx(); !audioNear(px, audioMinFill) {
		t.Errorf("bar before playing is %.1f px, want the %d px nub", px, audioMinFill)
	}
}

func TestPlayingMovesTheBarAndPauseHoldsIt(t *testing.T) {
	r := newAudioRig(t, audioOK)
	voice := r.start()

	if got := boxText(t, r.page, audioStatusID); !strings.HasPrefix(got, "Playing "+audioClipTitle) {
		t.Errorf("status while playing is %q", got)
	}

	if got := boxText(t, r.page, audioPlayID); got != "Pause" {
		t.Errorf("play button says %q while playing", got)
	}

	// The sound moves on; the bar follows it.
	voice.at(25 * time.Second)
	r.tick()

	if px := r.barPx(); !audioNear(px, 0.25*audioBarW) {
		t.Errorf("bar at 25 of 100 s is %.1f px, want %.1f", px, 0.25*audioBarW)
	}

	if got := boxText(t, r.page, audioTimeID); got != "0:25 / 1:40" {
		t.Errorf("time at 25 s is %q", got)
	}

	voice.at(75 * time.Second)
	r.tick()

	if px := r.barPx(); !audioNear(px, 0.75*audioBarW) {
		t.Errorf("bar at 75 of 100 s is %.1f px, want %.1f", px, 0.75*audioBarW)
	}

	// Pause holds the bar where the sound stopped, however many frames pass.
	r.click(audioPlayID)

	if voice.Playing() {
		t.Fatal("pause left the voice playing")
	}

	held := r.barPx()

	for range 5 {
		r.tick()
	}

	if got := r.barPx(); !audioNear(got, held) || !audioNear(got, 0.75*audioBarW) {
		t.Errorf("bar moved from %.1f to %.1f px while paused", held, got)
	}

	if got := boxText(t, r.page, audioStatusID); !strings.HasPrefix(got, "Paused at 1:15") {
		t.Errorf("status while paused is %q", got)
	}

	if got := boxText(t, r.page, audioPlayID); got != "Play" {
		t.Errorf("play button says %q while paused", got)
	}

	// Play resumes from the same place.
	r.click(audioPlayID)

	if !voice.Playing() || voice.Position() != 75*time.Second {
		t.Errorf("resume: playing %v at %v", voice.Playing(), voice.Position())
	}
}

func TestStopRewindsTheBar(t *testing.T) {
	r := newAudioRig(t, audioOK)
	voice := r.start()

	voice.at(60 * time.Second)
	r.tick()

	if px := r.barPx(); px < 0.5*audioBarW {
		t.Fatalf("bar at 60 s is only %.1f px", px)
	}

	r.click("au-stop")
	r.tick()

	if voice.Playing() || voice.Position() != 0 {
		t.Errorf("stop left the voice playing=%v at %v", voice.Playing(), voice.Position())
	}

	if px := r.barPx(); !audioNear(px, audioMinFill) {
		t.Errorf("bar after stop is %.1f px, want the %d px nub", px, audioMinFill)
	}

	if got := boxText(t, r.page, audioTimeID); got != "0:00 / 1:40" {
		t.Errorf("time after stop is %q", got)
	}

	if got := boxText(t, r.page, audioStatusID); !strings.HasPrefix(got, "Stopped.") {
		t.Errorf("status after stop is %q", got)
	}

	// Play after Stop starts the same voice again from the start.
	r.click(audioPlayID)
	r.tick()

	if !voice.Playing() || voice.Position() != 0 {
		t.Errorf("play after stop: playing %v at %v", voice.Playing(), voice.Position())
	}
}

func TestFinishedClipFillsTheBarAndPlaysAgain(t *testing.T) {
	r := newAudioRig(t, audioOK)
	voice := r.start()

	voice.finish()
	r.tick()

	if px := r.barPx(); !audioNear(px, audioBarW) {
		t.Errorf("bar at the end is %.1f px, want %d", px, audioBarW)
	}

	if got := boxText(t, r.page, audioStatusID); !strings.HasPrefix(got, "Finished.") {
		t.Errorf("status at the end is %q", got)
	}

	r.click(audioPlayID)
	r.tick()

	if !voice.Playing() || voice.Position() != 0 {
		t.Errorf("play after the end: playing %v at %v", voice.Playing(), voice.Position())
	}
}

// TestBarMovesWithoutLayout checks the tick moves the fill with a style patch:
// the page is not drawn, parsed or laid out in full again, and the bar grows.
func TestBarMovesWithoutLayout(t *testing.T) {
	r := newAudioRig(t, audioOK)
	voice := r.start()

	voice.at(10 * time.Second)
	r.tick()

	before := r.page.Probe().Stats()
	w0 := r.barPx()

	voice.at(20 * time.Second)
	r.tick()

	after := r.page.Probe().Stats()
	if after.Redraws != before.Redraws || after.Parses != before.Parses || after.FullLayouts != before.FullLayouts {
		t.Errorf("moving the bar laid the page out again: redraws %d to %d, parses %d to %d, full layouts %d to %d",
			before.Redraws, after.Redraws, before.Parses, after.Parses, before.FullLayouts, after.FullLayouts)
	}

	if w1 := r.barPx(); w1 <= w0 {
		t.Errorf("bar did not grow: %.2f then %.2f px", w0, w1)
	}
}

func TestVolumeButtons(t *testing.T) {
	r := newAudioRig(t, audioOK)
	voice := r.start()

	if got := boxText(t, r.page, audioVolText); got != "100%" {
		t.Fatalf("volume at start is %q", got)
	}

	for range 3 {
		r.click("au-vol-down")
	}

	r.tick()

	if v := voice.Volume(); math.Abs(v-0.7) > 1e-9 {
		t.Errorf("voice volume is %v, want 0.7", v)
	}

	if got := boxText(t, r.page, audioVolText); got != "70%" {
		t.Errorf("volume readout is %q", got)
	}

	if px := r.fillPx(audioVolFill, [3]float64{13.0 / 255, 148.0 / 255, 136.0 / 255}); !audioNear(px, 0.7*audioVolBarW) {
		t.Errorf("volume bar is %.1f px, want %.1f", px, 0.7*audioVolBarW)
	}

	for range 5 {
		r.click("au-vol-up")
	}

	if v := voice.Volume(); v != 1 {
		t.Errorf("volume above the top is %v", v)
	}
}

func TestVolumeIsKeptForTheNextClip(t *testing.T) {
	r := newAudioRig(t, audioOK)

	r.click("au-vol-down")
	r.click("au-vol-down")

	voice := r.start()
	if v := voice.Volume(); math.Abs(v-0.8) > 1e-9 {
		t.Errorf("a clip started after the volume was set plays at %v, want 0.8", v)
	}
}

// TestNoAudioContextSaysSo covers the machines the player cannot play on: no
// audio context can be made, or the context vanished so the engine reports
// ErrNoAudio. Neither panics, and the bar stays at rest.
func TestNoAudioContextSaysSo(t *testing.T) {
	cases := map[string]struct {
		ctx  func() error
		open bool // keep the real opener, which needs the Ebiten context
		want string
	}{
		"context refused": {ctx: func() error { return errors.New("no sound device") }, want: "No audio output on this machine (no sound device)"},
		"no context":      {ctx: nil, want: "No audio output on this machine (no audio output in this build)"},
		"engine has none": {ctx: audioOK, open: true, want: "No audio output on this machine (no audio context"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			r := newAudioRig(t, tc.ctx)

			if tc.open {
				r.app.audio = newAudioSession(audioEnv{Context: tc.ctx})
				r.app.bindAudio()
				t.Cleanup(r.app.audio.Close)
			}

			r.click(audioPlayID)

			if tc.open {
				r.waitFor(audioFailed)
			} else {
				r.tick()
			}

			if got := boxText(t, r.page, audioStatusID); !strings.HasPrefix(got, tc.want) || !strings.HasSuffix(got, "Nothing was played.") {
				t.Errorf("status is %q, want it to start with %q", got, tc.want)
			}

			if got := boxText(t, r.page, audioPlayID); got != "Play" {
				t.Errorf("play button says %q", got)
			}

			if px := r.barPx(); !audioNear(px, audioMinFill) {
				t.Errorf("bar is %.1f px with no sound", px)
			}

			// Stop, volume and further presses stay harmless.
			r.click("au-stop")
			r.click("au-vol-down")
			r.click(audioPlayID)
			r.tick()
		})
	}
}

// TestPlayerStateSurvivesTabSwitch loads another tab while the clip plays,
// then the audio tab again: the page is drawn from the live state.
func TestPlayerStateSurvivesTabSwitch(t *testing.T) {
	r := newAudioRig(t, audioOK)
	voice := r.start()

	voice.at(50 * time.Second)
	r.tick()

	if err := r.app.loadTab(context.Background(), r.page, "nav"); err != nil {
		t.Fatal(err)
	}

	voice.at(80 * time.Second)
	r.tick() // another tab is open: nothing to patch, nothing breaks

	if err := r.app.loadTab(context.Background(), r.page, audioTabID); err != nil {
		t.Fatal(err)
	}

	r.tick()

	if got := boxText(t, r.page, audioPlayID); got != "Pause" {
		t.Errorf("play button after returning says %q", got)
	}

	if px := r.barPx(); !audioNear(px, 0.8*audioBarW) {
		t.Errorf("bar after returning is %.1f px, want %.1f", px, 0.8*audioBarW)
	}

	if got := boxText(t, r.page, audioTimeID); got != "1:20 / 1:40" {
		t.Errorf("time after returning is %q", got)
	}
}

func TestAudioActionsAreOnlyTheTabs(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)

	for _, action := range []string{"tab-nav", "speech-stop", "audio-unknown", ""} {
		if handled, err := app.handleAudioAction(context.Background(), nil, action); handled || err != nil {
			t.Errorf("action %q: handled %v, err %v", action, handled, err)
		}
	}
}

// TestStalledPlayerSaysSo covers a machine where Ebiten never opens the audio
// device: the voice reports playing, but the position never moves.
func TestStalledPlayerSaysSo(t *testing.T) {
	r := newAudioRig(t, audioOK)
	now := time.Now()
	r.app.audio.now = func() time.Time { return now }

	voice := r.start()
	r.tick()

	if got := boxText(t, r.page, audioStatusID); !strings.HasPrefix(got, "Playing "+audioClipTitle) {
		t.Fatalf("status just after Play is %q", got)
	}

	now = now.Add(audioStallAfter + time.Second)
	r.tick()

	if got := boxText(t, r.page, audioStatusID); !strings.Contains(got, "audio device may not be open") {
		t.Errorf("status of a stalled player is %q", got)
	}

	// The sound moving again clears it, and so does a pause followed by Play.
	voice.at(time.Second)
	r.tick()

	if got := boxText(t, r.page, audioStatusID); !strings.HasPrefix(got, "Playing "+audioClipTitle) {
		t.Errorf("status after the sound moved is %q", got)
	}

	r.click(audioPlayID)
	now = now.Add(time.Hour)
	r.click(audioPlayID)
	r.tick()

	if got := boxText(t, r.page, audioStatusID); !strings.HasPrefix(got, "Playing "+audioClipTitle) {
		t.Errorf("status right after resuming is %q", got)
	}
}
