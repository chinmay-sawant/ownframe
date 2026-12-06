package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio"

	"github.com/chinmay-sawant/ownframe/examples/music"
	"github.com/chinmay-sawant/ownframe/examples/video"
)

// This file is the player behind the "Video player" tab: one video.Player over
// the bundled clip, opened the first time the tab is drawn, with the sound
// output opened the first time Play is pressed. The page tick (videoTick)
// shows its state every frame; clicks reach it through handleVideoAction.

// videoFrame0 is the image name a freshly drawn tab points at. The tick gives
// every picture it shows a name of its own (videoFrameName), so the page never
// sees a name whose bytes changed under it.
const (
	videoFrame0        = "vp-frame-0"
	videoVolumeDefault = 0.8
)

// videoFrameName is the image name of the n-th picture the tick put on the page.
func videoFrameName(n int) string { return fmt.Sprintf("vp-frame-%d", n) }

// videoEnv is what the session needs from the machine. Tests replace it.
type videoEnv struct {
	// Audio makes sure an audio output exists, or says why it cannot. Nil
	// means this window has none.
	Audio func() error
	// Open turns decoded sound into a voice. Nil plays through the Ebiten
	// context.
	Open video.OpenVoice
	// Clock times the picture while no sound plays. Nil is the wall clock.
	Clock video.Clock
	// Media decodes the clip. Nil is the bundled one.
	Media func() (*video.Media, error)
}

// videoRealEnv is the machine the window runs on.
func videoRealEnv() videoEnv { return videoEnv{Audio: videoEnsureAudio} }

// videoSession plays the bundled clip. It lives on the frame thread: the
// window calls Head, the click handlers and the tick from one loop.
type videoSession struct {
	env     videoEnv
	player  *video.Player
	loadErr error
	loaded  bool
	// Dragging the seek bar holds the clock still, so the bar follows the
	// pointer and not the sound.
	scrubbing bool
	scrubWas  video.State
}

func newVideoSession(env videoEnv) *videoSession { return &videoSession{env: env} }

// Player opens the clip on first use. It is nil when the clip cannot be opened;
// Err says why.
func (s *videoSession) Player() *video.Player {
	if s.loaded {
		return s.player
	}

	s.loaded = true

	media := s.env.Media
	if media == nil {
		media = video.Bundled
	}

	m, err := media()
	if err != nil {
		s.loadErr = err

		return nil
	}

	s.player = video.NewPlayer(m, video.Options{Clock: s.env.Clock, OpenVoice: s.openVoice, LazyVoice: true})
	s.player.SetVolume(videoVolumeDefault)

	return s.player
}

// Err is why the clip could not be opened, nil when it can.
func (s *videoSession) Err() error {
	s.Player()

	return s.loadErr
}

// Started reports that the clip has been opened, so a page that never showed
// the tab pays nothing.
func (s *videoSession) Started() bool { return s.loaded }

// openVoice makes the sound output at the first Play.
func (s *videoSession) openVoice(pcm *video.PCM) (music.Voice, error) {
	if s.env.Audio == nil {
		return nil, music.ErrNoAudio
	}

	if err := s.env.Audio(); err != nil {
		return nil, err
	}

	open := s.env.Open
	if open == nil {
		open = video.EbitenVoice
	}

	return open(pcm)
}

// Toggle plays or pauses.
func (s *videoSession) Toggle() {
	if p := s.Player(); p != nil {
		p.Toggle()
	}
}

// Stop rewinds and holds the first picture.
func (s *videoSession) Stop() {
	if p := s.Player(); p != nil {
		p.Stop()
	}
}

// ToggleMute switches the sound off or on.
func (s *videoSession) ToggleMute() {
	if p := s.Player(); p != nil {
		p.SetMuted(!p.Muted())
	}
}

// SeekFraction moves to frac of the clip, 0 to 1.
func (s *videoSession) SeekFraction(frac float64) {
	if p := s.Player(); p != nil {
		p.Seek(time.Duration(min(max(frac, 0), 1) * float64(p.Duration())))
	}
}

// SetVolumeFraction sets the volume and turns the sound on.
func (s *videoSession) SetVolumeFraction(frac float64) {
	if p := s.Player(); p != nil {
		p.SetVolume(frac)
		p.SetMuted(false)
	}
}

// BeginScrub starts a drag on the seek bar: the clip pauses while the pointer
// is down and resumes where it was left if it was playing.
func (s *videoSession) BeginScrub() {
	p := s.Player()
	if p == nil || s.scrubbing {
		return
	}

	s.scrubbing, s.scrubWas = true, p.State()
	if s.scrubWas == video.Playing {
		p.Pause()
	}
}

// EndScrub ends a drag.
func (s *videoSession) EndScrub() {
	if !s.scrubbing {
		return
	}

	s.scrubbing = false

	if p := s.Player(); p != nil && s.scrubWas == video.Playing {
		p.Play()
	}
}

// View is the player as the page shows it.
func (s *videoSession) View() videoView {
	p := s.Player()
	if p == nil {
		v := videoIdleView()
		v.Status = "The clip could not be opened: " + s.loadErr.Error()

		return v
	}

	pos, dur := p.Position(), p.Duration()
	v := videoView{
		Title:     p.Clip().Title,
		Credit:    videoCredit(p.Clip()),
		PlayLabel: videoPlayLabel(p.State()),
		MuteLabel: "Mute",
		TimeText:  videoClock(pos) + " / " + videoClock(dur),
		FrameText: fmt.Sprintf("frame %d/%d", p.Frame().Index+1, p.Frames()),
		VolText:   fmt.Sprintf("%d%%", int(math.Round(p.Volume()*percent))),
		Volume:    p.Volume(),
		Fraction:  float64(pos) / float64(dur),
		Status:    videoStatus(p),
		Frame:     videoFrame0,
	}

	if p.Muted() {
		v.MuteLabel, v.VolText, v.Volume = "Unmute", "muted", 0
	}

	return v
}

const percent = 100

// videoIdleView is the player before the clip is opened.
func videoIdleView() videoView {
	c := video.BigBuckBunny()

	return videoView{
		Title: c.Title, Credit: videoCredit(c), PlayLabel: "Play", MuteLabel: "Mute",
		TimeText: videoClock(0) + " / " + videoClock(0), FrameText: "frame 0/0", VolText: "80%", Volume: videoVolumeDefault,
		Frame: videoFrame0, Status: "Opening the clip.",
	}
}

// videoCredit is the attribution line the licence asks for.
func videoCredit(c video.Clip) string {
	return fmt.Sprintf("by %s. License: %s. Source: %s. %s", c.Creator, c.License, c.URL, c.Note)
}

// videoPlayLabel is what the Play button says in a state.
func videoPlayLabel(st video.State) string {
	switch st {
	case video.Playing:
		return "Pause"
	case video.Ended:
		return "Replay"
	}

	return "Play"
}

// videoClock writes a time as m:ss.t.
func videoClock(d time.Duration) string {
	tenths := int(d / videoTenth)

	return fmt.Sprintf("%d:%02d.%d", tenths/tenthsPerMinute, tenths/tenthsPerSecond%secondsPerMinute, tenths%tenthsPerSecond)
}

// videoStatus is the one line under the controls: where playback stands, and
// what the sound is doing.
func videoStatus(p *video.Player) string {
	w, h := p.Size()
	shape := fmt.Sprintf("%dx%d at %g fps", w, h, p.FPS())

	var sound string

	switch {
	case p.SoundStalled():
		sound = "Silent: the audio output did not start (is the device missing or suspended?). The picture follows the wall clock."
	case p.HasSound() && p.Muted():
		sound = "Sound is muted; the picture still follows the sound clock."
	case p.HasSound():
		sound = "Sound on: the picture follows the sound clock."
	case p.SoundPending():
		sound = "Sound starts with Play, through this machine's audio output."
	default:
		sound = "Silent: " + p.NoSound() + ". The picture follows the wall clock."
	}

	switch p.State() {
	case video.Playing:
		return "Playing " + shape + ". " + sound
	case video.Paused:
		return "Paused at " + videoClock(p.Position()) + ". " + sound
	case video.Ended:
		return "Reached the end. Replay starts over. " + sound
	}

	return "Ready: " + shape + ". " + sound
}

// videoEnsureAudio makes sure the 48 kHz Ebiten audio context exists, the
// first time the sound is wanted. ownframe.Run creates it itself unless
// WindowOptions.NoAudio is set, which this example sets so a machine with no
// sound device can still open the window. Ebiten opens the device on the frame
// after the context exists and a machine with none ends the window then, so a
// machine that visibly has no audio output is refused here, before the context
// is made, and the clip plays silent.
func videoEnsureAudio() (err error) {
	if audio.CurrentContext() != nil {
		return nil
	}

	if err = videoAudioDevice(runtime.GOOS, os.Getenv, fileExists, filepath.Glob, os.Getuid()); err != nil {
		return err
	}

	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("audio context: %v", r)
		}
	}()

	audio.NewContext(videoSampleRate)

	return nil
}

const videoSampleRate = 48000 // the rate ownframe.Run gives its context

func fileExists(path string) bool {
	_, err := os.Stat(path)

	return err == nil
}

// videoAudioDevice says why a machine has no audio output, nil when it may
// have one. Only Linux is checked, because it is the one place a desktop can
// lack a sound server: Windows and macOS always have a default device. The
// check looks for a PulseAudio or PipeWire socket and for an ALSA card; it
// cannot tell whether the device works, only that nothing is there to open.
func videoAudioDevice(goos string, env func(string) string, exists func(string) bool, glob func(string) ([]string, error), uid int) error {
	if goos != "linux" {
		return nil
	}

	if env("PULSE_SERVER") != "" || exists("/mnt/wslg/PulseServer") {
		return nil
	}

	runtimeDir := env("XDG_RUNTIME_DIR")
	if runtimeDir == "" {
		runtimeDir = fmt.Sprintf("/run/user/%d", uid)
	}

	for _, sock := range []string{"pulse/native", "pipewire-0"} {
		if exists(filepath.Join(runtimeDir, sock)) {
			return nil
		}
	}

	cards, _ := glob("/dev/snd/pcmC*")
	if len(cards) > 0 {
		return nil
	}

	return fmt.Errorf("no audio device found (no PulseAudio or PipeWire socket, no ALSA card in /dev/snd)")
}

const (
	videoTenth       = 100 * time.Millisecond
	tenthsPerSecond  = 10
	secondsPerMinute = 60
	tenthsPerMinute  = tenthsPerSecond * secondsPerMinute
)
