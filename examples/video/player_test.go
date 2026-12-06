package video

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe/examples/music"
)

// manualClock is a Clock the test moves.
type manualClock struct{ t time.Time }

func (c *manualClock) Now() time.Time          { return c.t }
func (c *manualClock) advance(d time.Duration) { c.t = c.t.Add(d) }

// fakeVoice stands in for the sound card: it keeps a position that moves only
// when the test runs it, and records what the Player told it.
type fakeVoice struct {
	playing bool
	pos     time.Duration
	vol     float64
	seeks   []time.Duration
	closed  bool
}

func (f *fakeVoice) Play()                   { f.playing = true }
func (f *fakeVoice) Pause()                  { f.playing = false }
func (f *fakeVoice) Playing() bool           { return f.playing }
func (f *fakeVoice) Position() time.Duration { return f.pos }
func (f *fakeVoice) Duration() time.Duration { return 16 * time.Second }
func (f *fakeVoice) SetVolume(v float64)     { f.vol = v }
func (f *fakeVoice) Close() error            { f.closed = true; return nil }
func (f *fakeVoice) Seek(t time.Duration) error {
	f.pos = t
	f.seeks = append(f.seeks, t)

	return nil
}

// run lets the sound play for d if it is playing.
func (f *fakeVoice) run(d time.Duration) {
	if f.playing {
		f.pos += d
	}
}

func bundled(t *testing.T) *Media {
	t.Helper()

	m, err := Bundled()
	if err != nil {
		t.Fatal(err)
	}

	return m
}

const tick = 1000 * time.Millisecond / 60

func silentPlayer(t *testing.T) (*Player, *manualClock) {
	t.Helper()

	clk := &manualClock{t: time.Unix(1000, 0)}

	return NewPlayer(bundled(t), Options{Clock: clk, OpenVoice: func(*PCM) (music.Voice, error) { return nil, music.ErrNoAudio }}), clk
}

func voicedPlayer(t *testing.T) (*Player, *manualClock, *fakeVoice) {
	t.Helper()

	clk := &manualClock{t: time.Unix(1000, 0)}
	fv := &fakeVoice{}

	p := NewPlayer(bundled(t), Options{Clock: clk, OpenVoice: func(pcm *PCM) (music.Voice, error) {
		if pcm == nil || len(pcm.Data) == 0 {
			t.Error("the voice was opened with no sound")
		}

		return fv, nil
	}})

	return p, clk, fv
}

// play runs the page tick for d: each step moves the wall clock, the sound, and
// calls Update, and counts the pictures that changed.
func play(p *Player, clk *manualClock, fv *fakeVoice, d time.Duration) (changes int) {
	for range int(d / tick) {
		clk.advance(tick)

		if fv != nil {
			fv.run(tick)
		}

		if p.Update() {
			changes++
		}
	}

	return changes
}

func TestNewShowsTheFirstPictureAndWaits(t *testing.T) {
	p, clk := silentPlayer(t)

	if p.State() != Stopped || p.Position() != 0 || p.Frame().Index != 0 || p.Frame().Image == nil {
		t.Fatalf("state %v at %v frame %d", p.State(), p.Position(), p.Frame().Index)
	}

	if p.Duration() != 16*time.Second || p.Frames() != 384 || p.FPS() != 24 {
		t.Fatalf("duration %v frames %d fps %v", p.Duration(), p.Frames(), p.FPS())
	}

	clk.advance(10 * time.Second)

	if p.Update() || p.Position() != 0 || p.Frame().Index != 0 {
		t.Fatal("a stopped player moved")
	}
}

func TestPlayAdvancesPicturesWithTheWallClockWhenThereIsNoSound(t *testing.T) {
	p, clk := silentPlayer(t)
	start := p.Frame()

	p.Play()

	changes := play(p, clk, nil, time.Second)

	if got := p.Frame().Index; got < 23 || got > 24 {
		t.Fatalf("after 1 s the picture is frame %d, want 24 (23 with a rounding step)", got)
	}

	if pos := p.Position(); pos < 990*time.Millisecond || pos > 1010*time.Millisecond {
		t.Fatalf("position %v after 1 s", pos)
	}

	// 60 ticks a second against 24 pictures a second: about 24 changes, never
	// more than one per tick.
	if changes < 22 || changes > 25 {
		t.Fatalf("%d picture changes in one second, want about 24", changes)
	}

	if bytes.Equal(start.Image.Pix, p.Frame().Image.Pix) {
		t.Fatal("the picture did not change")
	}

	if p.State() != Playing {
		t.Fatalf("state %v", p.State())
	}
}

func TestPausedPictureHoldsStill(t *testing.T) {
	p, clk := silentPlayer(t)
	p.Play()
	play(p, clk, nil, 2*time.Second)
	p.Pause()

	held, at, shown := p.Frame(), p.Position(), p.Shown()

	for i := 0; i < 5; i++ {
		clk.advance(time.Second)

		if p.Update() {
			t.Fatal("Update reported a new picture while paused")
		}
	}

	if p.State() != Paused || p.Position() != at || p.Frame().Index != held.Index || p.Shown() != shown {
		t.Fatalf("paused player moved: state %v at %v (was %v) frame %d (was %d)", p.State(), p.Position(), at, p.Frame().Index, held.Index)
	}

	if !bytes.Equal(held.Image.Pix, p.Frame().Image.Pix) {
		t.Fatal("the held picture changed")
	}

	p.Play()
	play(p, clk, nil, 500*time.Millisecond)

	if got := p.Position(); got < at+490*time.Millisecond || got > at+510*time.Millisecond {
		t.Fatalf("resumed at %v, want about %v: pause lost or gained time", got, at+500*time.Millisecond)
	}

	if p.Frame().Index <= held.Index {
		t.Fatalf("resume did not advance: frame %d", p.Frame().Index)
	}
}

func TestToggleFlipsPlayAndPause(t *testing.T) {
	p, _ := silentPlayer(t)

	p.Toggle()

	if p.State() != Playing {
		t.Fatalf("toggle from stopped: %v", p.State())
	}

	p.Toggle()

	if p.State() != Paused {
		t.Fatalf("toggle while playing: %v", p.State())
	}
}

func TestSeekLandsOnTheFrameDueAtThatTime(t *testing.T) {
	p, clk := silentPlayer(t)

	// Paused: the seek shows the picture and stays put.
	p.Seek(8 * time.Second)

	if p.Position() != 8*time.Second || p.Frame().Index != 192 || p.State() != Stopped {
		t.Fatalf("seek to 8 s: at %v frame %d state %v", p.Position(), p.Frame().Index, p.State())
	}

	if !bytes.Equal(p.Frame().Image.Pix, bundled(t).Video.Frame(192).Image.Pix) {
		t.Fatal("the picture after a seek is not frame 192")
	}

	clk.advance(3 * time.Second)

	if p.Update() || p.Frame().Index != 192 {
		t.Fatal("a seek on a stopped clip started it")
	}

	// Playing: the seek moves the clock, and playing goes on from there.
	p.Play()
	play(p, clk, nil, 500*time.Millisecond)
	p.Seek(2 * time.Second)

	if p.Frame().Index != 48 || p.State() != Playing {
		t.Fatalf("seek while playing: frame %d state %v", p.Frame().Index, p.State())
	}

	play(p, clk, nil, time.Second)

	if got := p.Frame().Index; got < 71 || got > 72 {
		t.Fatalf("one second after the seek the picture is frame %d, want 72", got)
	}

	// Clamped at both ends.
	p.Seek(time.Hour)

	if p.Position() != 16*time.Second || p.Frame().Index != 383 {
		t.Fatalf("seek past the end: %v frame %d", p.Position(), p.Frame().Index)
	}

	p.Seek(-time.Hour)

	if p.Position() != 0 || p.Frame().Index != 0 {
		t.Fatalf("seek before the start: %v frame %d", p.Position(), p.Frame().Index)
	}
}

func TestPlayingToTheEndStopsOnTheLastPictureAndPlayRestarts(t *testing.T) {
	p, clk := silentPlayer(t)
	p.Seek(15 * time.Second)
	p.Play()

	play(p, clk, nil, 2*time.Second)

	if p.State() != Ended || p.Frame().Index != 383 || p.Position() != 16*time.Second {
		t.Fatalf("after the end: state %v frame %d at %v", p.State(), p.Frame().Index, p.Position())
	}

	if p.Update() {
		t.Fatal("an ended clip kept changing the picture")
	}

	p.Play()

	if p.State() != Playing || p.Position() != 0 || p.Frame().Index != 0 {
		t.Fatalf("play after the end: state %v at %v frame %d", p.State(), p.Position(), p.Frame().Index)
	}
}

func TestSeekOnAnEndedClipLeavesItPausedThere(t *testing.T) {
	p, clk := silentPlayer(t)
	p.Seek(15500 * time.Millisecond)
	p.Play()
	play(p, clk, nil, time.Second)

	p.Seek(4 * time.Second)

	if p.State() != Paused || p.Frame().Index != 96 {
		t.Fatalf("state %v frame %d", p.State(), p.Frame().Index)
	}
}

func TestStopRewindsAndHolds(t *testing.T) {
	p, clk, fv := voicedPlayer(t)
	p.Play()
	play(p, clk, fv, 3*time.Second)
	p.Stop()

	if p.State() != Stopped || p.Position() != 0 || p.Frame().Index != 0 || fv.playing || fv.pos != 0 {
		t.Fatalf("stop: state %v at %v frame %d, sound playing %v at %v", p.State(), p.Position(), p.Frame().Index, fv.playing, fv.pos)
	}

	if p.Update() {
		t.Fatal("stopped player changed the picture")
	}
}

func TestSoundIsTheMasterClock(t *testing.T) {
	p, clk, fv := voicedPlayer(t)
	p.Play()

	if !fv.playing || !p.HasSound() || p.NoSound() != "" {
		t.Fatalf("sound playing %v has %v why %q", fv.playing, p.HasSound(), p.NoSound())
	}

	// The sound card runs at 70% of the wall clock (it stalls, say). The
	// picture follows the sound, not the wall.
	for i := 0; i < 120; i++ {
		clk.advance(tick)
		fv.pos += tick * 7 / 10
		p.Update()
	}

	heard := fv.pos
	if got := p.Position(); got < heard-maxDrift || got > heard+maxDrift {
		t.Fatalf("position %v strays more than %v from the sound at %v", got, maxDrift, heard)
	}

	if want := p.vid.IndexAt(heard); p.Frame().Index < want-2 || p.Frame().Index > want+2 {
		t.Fatalf("frame %d, the sound is at frame %d", p.Frame().Index, want)
	}

	// The sound stops while the clip is still playing (the device went away):
	// the picture goes on by the wall clock, not frozen.
	fv.playing = false
	before := p.Frame().Index
	play(p, clk, nil, time.Second)

	if p.Frame().Index < before+20 {
		t.Fatalf("picture froze when the sound stopped: frame %d, was %d", p.Frame().Index, before)
	}
}

func TestSoundStartLatencyHoldsThePictureAtTheStart(t *testing.T) {
	p, clk, fv := voicedPlayer(t)
	p.Play()

	// The device takes 300 ms to start: Playing() is true, Position() is 0.
	for i := 0; i < 18; i++ {
		clk.advance(tick)
		p.Update()
	}

	if p.Frame().Index != 0 || p.Position() > tick {
		t.Fatalf("picture ran ahead of a sound that had not started: frame %d at %v", p.Frame().Index, p.Position())
	}

	// Then the sound starts, and the picture goes with it.
	play(p, clk, fv, 500*time.Millisecond)

	if got := p.Frame().Index; got < 10 || got > 13 {
		t.Fatalf("500 ms after the sound started the picture is frame %d, want about 12", got)
	}
}

func TestSoundThatNeverStartsIsGivenUpOn(t *testing.T) {
	p, clk, _ := voicedPlayer(t)
	p.Play()

	for range int(2 * time.Second / tick) {
		clk.advance(tick)
		p.Update()
	}

	if !p.SoundStalled() {
		t.Fatal("a sound that never started is not reported")
	}

	// It held for the wait, then ran on the wall clock for the other second.
	if got := p.Frame().Index; got < 20 || got > 26 {
		t.Fatalf("picture waited forever for a dead sound: frame %d after 2 s, want about 24", got)
	}
}

func TestVoiceFollowsPauseSeekStopAndVolume(t *testing.T) {
	p, clk, fv := voicedPlayer(t)

	p.Seek(5 * time.Second)

	if fv.pos != 5*time.Second || fv.playing {
		t.Fatalf("seek moved the sound to %v (playing %v)", fv.pos, fv.playing)
	}

	p.Play()

	if !fv.playing || fv.pos != 5*time.Second {
		t.Fatalf("play: sound playing %v at %v", fv.playing, fv.pos)
	}

	play(p, clk, fv, time.Second)
	p.Pause()

	if fv.playing {
		t.Fatal("pause left the sound playing")
	}

	p.SetVolume(0.4)

	if fv.vol != 0.4 {
		t.Fatalf("volume %v", fv.vol)
	}

	p.SetMuted(true)

	if fv.vol != 0 || !p.Muted() || p.Volume() != 0.4 {
		t.Fatalf("mute: sound volume %v, muted %v, remembered %v", fv.vol, p.Muted(), p.Volume())
	}

	p.SetVolume(0.9)

	if fv.vol != 0 {
		t.Fatalf("a volume change unmuted the sound: %v", fv.vol)
	}

	p.SetMuted(false)

	if fv.vol != 0.9 {
		t.Fatalf("unmute: %v", fv.vol)
	}

	p.SetVolume(7)

	if p.Volume() != 1 {
		t.Fatalf("volume is not clamped: %v", p.Volume())
	}

	if err := p.Close(); err != nil || !fv.closed {
		t.Fatalf("close: %v closed %v", err, fv.closed)
	}
}

func TestNoAudioDeviceIsASilentPlayerNotAnError(t *testing.T) {
	p, clk := silentPlayer(t)

	if p.HasSound() || p.NoSound() == "" {
		t.Fatalf("has sound %v, reason %q", p.HasSound(), p.NoSound())
	}

	p.SetVolume(0.5)
	p.SetMuted(true)
	p.Play()
	play(p, clk, nil, time.Second)

	if p.Frame().Index < 23 {
		t.Fatalf("a silent player did not play: frame %d", p.Frame().Index)
	}

	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestDefaultVoiceNeedsAnAudioContextAndReportsItsAbsence(t *testing.T) {
	// The test binary opens no audio context, as on a machine with no sound
	// card: the default voice must say so, and the Player must play on.
	clk := &manualClock{t: time.Unix(1000, 0)}

	p := NewPlayer(bundled(t), Options{Clock: clk})

	if p.HasSound() || p.NoSound() == "" {
		t.Fatalf("a voice appeared with no audio context: has %v why %q", p.HasSound(), p.NoSound())
	}

	if p.PCM() == nil || p.PCM().Duration() < 15*time.Second {
		t.Fatal("the sound track was not decoded")
	}

	if _, err := EbitenVoice(p.PCM()); !errors.Is(err, music.ErrNoAudio) {
		t.Fatalf("EbitenVoice error %v, want ErrNoAudio", err)
	}
}

func TestAClipWithoutVideoIsRefused(t *testing.T) {
	if _, err := New(Clip{Data: []byte("not a clip")}, Options{}); err == nil {
		t.Fatal("garbage played")
	}
}

func TestFailedVoiceIsReported(t *testing.T) {
	p := NewPlayer(bundled(t), Options{OpenVoice: func(*PCM) (music.Voice, error) { return nil, errors.New("device busy") }})

	if p.HasSound() || p.NoSound() == "" {
		t.Fatalf("has %v why %q", p.HasSound(), p.NoSound())
	}
}

func TestLazyVoiceOpensAtTheFirstPlay(t *testing.T) {
	opened := 0
	fv := &fakeVoice{}

	p := NewPlayer(bundled(t), Options{LazyVoice: true, Clock: &manualClock{t: time.Unix(1000, 0)}, OpenVoice: func(*PCM) (music.Voice, error) {
		opened++

		return fv, nil
	}})

	if opened != 0 || p.HasSound() || !p.SoundPending() {
		t.Fatalf("opened %d before Play, has %v pending %v", opened, p.HasSound(), p.SoundPending())
	}

	p.Seek(time.Second)
	p.SetVolume(0.5)
	p.Play()
	p.Pause()
	p.Play()

	if opened != 1 || !p.HasSound() || p.SoundPending() || fv.vol != 0.5 {
		t.Fatalf("opened %d times, has %v pending %v volume %v", opened, p.HasSound(), p.SoundPending(), fv.vol)
	}
}

func TestLazyVoiceThatFailsLeavesTheClipSilentButPlaying(t *testing.T) {
	clk := &manualClock{t: time.Unix(1000, 0)}

	p := NewPlayer(bundled(t), Options{LazyVoice: true, Clock: clk, OpenVoice: func(*PCM) (music.Voice, error) { return nil, errors.New("no audio device found") }})
	p.Play()
	play(p, clk, nil, time.Second)

	if p.HasSound() || p.NoSound() == "" || p.Frame().Index < 23 {
		t.Fatalf("has %v why %q frame %d", p.HasSound(), p.NoSound(), p.Frame().Index)
	}
}
