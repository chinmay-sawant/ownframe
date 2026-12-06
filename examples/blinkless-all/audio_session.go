package main

import (
	"context"
	_ "embed" // the bundled clip
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio"

	"github.com/chinmay-sawant/ownframe/examples/music"
)

// This file is the player behind the "Audio player" tab. It drives one
// music.Engine, which decodes the bundled clip off the frame thread and plays
// it through the Ebiten audio context. The page tick (audioTick) reads the
// state every frame; clicks reach it through handleAudioAction.

// The bundled clip: one track of the CC0 Open Lo-Fi soundtrack that
// examples/spotify-player also ships, re-encoded as 96 kbps stereo MP3.
const (
	audioClipTitle   = "3 AM Echoes"
	audioClipCreator = "btahir (Open Lo-Fi v1.0.0, made with Suno v5)"
	audioClipLicense = "CC0 1.0 Universal"
	audioClipURL     = "https://github.com/btahir/open-lofi/releases/tag/v1.0.0"
	audioClipSeconds = 97 // the length the catalog records, shown until the decoder reports its own

	audioSampleRate = 48000 // the context ownframe.Run creates
	audioVolumeStep = 0.1
	audioStallAfter = 2 * time.Second
)

//go:embed assets/audio/3-am-echoes.mp3
var audioClipData []byte

// audioClipResolver hands the engine the one bundled clip.
type audioClipResolver struct{}

func (audioClipResolver) Resolve(context.Context, string, int) (music.Clip, error) {
	return music.Clip{
		Title:   audioClipTitle,
		Creator: audioClipCreator,
		License: audioClipLicense,
		URL:     audioClipURL,
		Data:    audioClipData,
	}, nil
}

// audioPhase is where the player is.
type audioPhase int

const (
	audioIdle    audioPhase = iota // nothing was started yet
	audioLoading                   // the clip is being decoded
	audioPlaying
	audioPaused
	audioStopped // stopped: the next Play starts from the beginning
	audioEnded
	audioFailed
)

// audioEnv is what the session needs from the machine. Tests replace both.
type audioEnv struct {
	// Context makes sure an Ebiten audio context is running, or says why it
	// cannot. A nil Context means there is no audio output.
	Context func() error
	// Open turns encoded bytes into a voice. Nil plays through music.NewSound.
	Open func([]byte) (music.Voice, error)
}

// audioRealEnv is the machine the window runs on.
func audioRealEnv() audioEnv { return audioEnv{Context: audioEnsureContext} }

// audioEnsureContext creates the 48 kHz Ebiten audio context when none is
// running. ownframe.Run does it itself unless WindowOptions.NoAudio is set,
// which this example sets so a machine without a sound device can still open
// the window; the first press of Play is when this tab asks for the device. Ebiten
// opens it on the next frame, and a machine with none ends the window then.
func audioEnsureContext() (err error) {
	if audio.CurrentContext() != nil {
		return nil
	}

	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("audio context: %v", r)
		}
	}()

	audio.NewContext(audioSampleRate)

	return nil
}

// audioState is a snapshot of the player.
type audioState struct {
	Phase  audioPhase
	Pos    time.Duration
	Dur    time.Duration
	Volume float64
	// NoOutput is set when the failure is that there is no audio output.
	NoOutput bool
	Err      string
	// Stalled is set when the player says it is playing but the position has
	// not moved for audioStallAfter: Ebiten has not opened the audio device.
	Stalled bool
}

// Fraction is how far along the clip is, from 0 to 1.
func (st audioState) Fraction() float64 {
	if st.Dur <= 0 {
		return 0
	}

	return min(max(float64(st.Pos)/float64(st.Dur), 0), 1)
}

// audioSession plays the bundled clip.
type audioSession struct {
	mu      sync.Mutex
	engine  *music.Engine
	context func() error

	started bool
	stopped bool
	volume  float64
	err     error // the audio context could not be made

	// A drag on the progress bar holds the voice still and moves only the
	// picture; the voice is moved once, when the pointer lets go.
	scrubbing bool
	scrubFrac float64 // where the pointer is on the bar, 0 to 1
	resume    bool    // the clip was playing when the drag began

	now     func() time.Time
	lastPos time.Duration // the position when it last moved
	movedAt time.Time     // when it last moved, while playing
}

func newAudioSession(env audioEnv) *audioSession {
	e := music.NewEngine(audioClipResolver{})
	if env.Open != nil {
		e.Open = env.Open
	}

	return &audioSession{engine: e, context: env.Context, volume: 1, now: time.Now}
}

// Update applies a clip that finished decoding. Call it from the page tick.
func (s *audioSession) Update() { s.engine.Update() }

// Close releases the voice.
func (s *audioSession) Close() { s.engine.Close() }

// Toggle starts the clip, pauses it, or resumes it.
func (s *audioSession) Toggle(ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()

	switch s.stateLocked().Phase {
	case audioIdle, audioFailed:
		s.startLocked(ctx)
	case audioPlaying:
		s.engine.Pause()
	case audioEnded:
		s.engine.SeekFraction(0)
		s.engine.Play()
	case audioPaused, audioStopped:
		s.stopped = false
		s.engine.Play()
	case audioLoading:
		// The sound starts by itself when decoding is done.
	}
}

func (s *audioSession) startLocked(ctx context.Context) {
	s.err = nil

	if s.context == nil {
		s.err = errors.New("no audio output in this build")

		return
	}

	if err := s.context(); err != nil {
		s.err = err

		return
	}

	s.started, s.stopped = true, false
	// The click that started it is over long before the clip is decoded.
	s.engine.Want(context.WithoutCancel(ctx), "", 0)
}

// Stop halts the clip and rewinds it.
func (s *audioSession) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.started {
		return
	}

	s.engine.Pause()
	s.engine.SeekFraction(0)
	s.stopped = true
}

// AdjustVolume moves the volume by delta, within 0 to 1.
func (s *audioSession) AdjustVolume(delta float64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.volume = min(max(s.volume+delta, 0), 1)
	// Round to a whole percent so ten steps up and down land on the same numbers.
	s.volume = float64(int(s.volume*100+0.5)) / 100 //nolint:mnd // whole percent
	s.engine.SetVolume(s.volume)
}

// State is the snapshot the page draws.
func (s *audioSession) State() audioState {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.stateLocked()
}

func (s *audioSession) stateLocked() audioState {
	st := audioState{Volume: s.volume}

	if s.err != nil {
		st.Phase, st.NoOutput, st.Err = audioFailed, true, s.err.Error()

		return st
	}

	if !s.started {
		return st
	}

	st.Pos, st.Dur = s.engine.Position(), s.engine.Duration()

	switch err := s.engine.Err(); {
	case err != nil:
		st.Phase, st.Err = audioFailed, err.Error()
		st.NoOutput = errors.Is(err, music.ErrNoAudio)
	case s.engine.Loading():
		st.Phase = audioLoading
	case s.engine.Ended():
		st.Phase = audioEnded
	case s.engine.Playing():
		st.Phase = audioPlaying
		st.Stalled = s.stalledLocked(st.Pos)
	case s.stopped:
		st.Phase = audioStopped
	default:
		st.Phase = audioPaused
	}

	if s.scrubbing && st.Dur > 0 {
		// The bar and the time follow the pointer, not the held voice.
		st.Pos = time.Duration(s.scrubFrac * float64(st.Dur))
		st.Stalled = false

		if s.resume {
			st.Phase = audioPlaying
		}
	}

	if st.Phase != audioPlaying {
		s.movedAt = time.Time{} // the stall clock starts again with the next Play
	}

	return st
}

// stalledLocked reports a playing voice whose position has stopped moving.
func (s *audioSession) stalledLocked(pos time.Duration) bool {
	now := s.now()
	if pos != s.lastPos || s.movedAt.IsZero() {
		s.lastPos, s.movedAt = pos, now

		return false
	}

	return now.Sub(s.movedAt) >= audioStallAfter
}

// audioClock formats a duration as m:ss.
func audioClock(d time.Duration) string {
	secs := int(d.Round(time.Second) / time.Second)

	return fmt.Sprintf("%d:%02d", secs/60, secs%60) //nolint:mnd // minutes and seconds
}

// audioTotal is the length shown beside the elapsed time: the decoder's, or
// the catalog's until the clip is decoded.
func audioTotal(st audioState) time.Duration {
	if st.Dur > 0 {
		return st.Dur
	}

	return audioClipSeconds * time.Second
}

// audioTimeText is the "elapsed / total" readout.
func audioTimeText(st audioState) string {
	return audioClock(st.Pos) + " / " + audioClock(audioTotal(st))
}

// audioPlayLabel is the text of the first button.
func audioPlayLabel(st audioState) string {
	if st.Phase == audioPlaying {
		return "Pause"
	}

	return "Play"
}

// audioMessage is what the status line says.
func audioMessage(st audioState) string {
	switch st.Phase {
	case audioIdle:
		return "Ready. Play starts " + audioClipTitle + " through the machine's audio output."
	case audioLoading:
		return "Decoding " + audioClipTitle + " ..."
	case audioPlaying:
		if st.Stalled {
			return "Playing, but the sound has not moved for " + fmt.Sprint(int(audioStallAfter/time.Second)) +
				" s: the audio device may not be open on this machine."
		}

		return "Playing " + audioClipTitle + ". Pause holds it, Stop rewinds it."
	case audioPaused:
		return "Paused at " + audioClock(st.Pos) + ". Play resumes."
	case audioStopped:
		return "Stopped. Play starts again from the beginning."
	case audioEnded:
		return "Finished. Play starts it again."
	case audioFailed:
		if st.NoOutput {
			return "No audio output on this machine (" + strings.TrimPrefix(st.Err, "music: ") + "). Nothing was played."
		}

		return "Cannot play: " + st.Err
	}

	return ""
}

// audioVolumeText is the volume readout.
func audioVolumeText(st audioState) string {
	return fmt.Sprintf("%d%%", int(st.Volume*100+0.5)) //nolint:mnd // percent
}
