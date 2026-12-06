package video

import (
	"errors"
	"time"

	"github.com/chinmay-sawant/ownframe/examples/music"
)

// State is where playback stands.
type State int

// The states of a Player.
const (
	// Stopped is the start: the first picture, at 0.
	Stopped State = iota
	Playing
	Paused
	// Ended is the clip played to its last picture.
	Ended
)

// String names the state for the status line.
func (s State) String() string {
	switch s {
	case Stopped:
		return "stopped"
	case Playing:
		return "playing"
	case Paused:
		return "paused"
	case Ended:
		return "ended"
	}

	return "unknown"
}

// Clock is the wall clock. Tests move their own.
type Clock interface{ Now() time.Time }

// WallClock reads the system clock.
type WallClock struct{}

// Now is time.Now.
func (WallClock) Now() time.Time { return time.Now() }

// Options adjusts a Player.
type Options struct {
	// Clock times the pictures while no sound plays. The zero value is the
	// wall clock.
	Clock Clock
	// OpenVoice makes the sound output. The zero value is EbitenVoice.
	OpenVoice OpenVoice
	// LazyVoice opens the sound output at the first Play instead of in
	// NewPlayer. A window that creates its audio device only when someone asks
	// for sound uses it, so a page that is only looked at never touches the
	// device.
	LazyVoice bool
}

// Sync tunables. The sound is the master clock while it plays: the Player
// follows it, so the picture cannot run ahead of what is heard.
const (
	// maxDrift is the gap between the wall clock and the sound clock past which
	// the Player jumps to the sound clock. Below it, it nudges.
	maxDrift = 80 * time.Millisecond
	// soundStartWait is how long the picture waits for a sound that has been
	// told to play to start moving, before it goes on without it.
	soundStartWait = time.Second
	// nudgeDiv is the share of a small gap closed on each update: 1/nudgeDiv.
	nudgeDiv = 8
)

// Player owns one clip: its pictures, its sound, and the clock that ties them.
// Call every method from one goroutine, the page tick. The sound plays on its
// own thread, but the Player reads and commands it only from here.
type Player struct {
	clip  Clip
	vid   *Video
	pcm   *PCM
	voice music.Voice
	open  OpenVoice
	// tried is set once the voice was asked for.
	tried bool
	// noSound says why there is no sound, empty when there is.
	noSound string
	clock   Clock

	state State
	// pos is the clip time at anchor; while Playing, the clip time now is pos
	// plus the wall time since anchor.
	pos    time.Duration
	anchor time.Time
	vol    float64
	muted  bool
	// wait is set from Play until the sound's own clock first moves: a sound
	// card takes a moment to start, and the picture holds until it does.
	wait  bool
	since time.Time
	// deaf is set when the sound never started within soundStartWait; the
	// picture then follows the wall clock until the next Play or Seek.
	deaf bool

	cur Frame
	// shown counts the pictures put on screen. A caller that remembers it
	// knows when to redraw.
	shown int
}

// New decodes clip and returns a Player for it. A clip whose sound cannot be
// decoded or played is not an error: it plays silent, and NoSound says why. A
// clip with no usable picture is an error. Decoding takes a moment; share one
// Media between Players with Decode and NewPlayer when there are several.
func New(clip Clip, opt Options) (*Player, error) {
	m, err := Decode(clip)
	if err != nil {
		return nil, err
	}

	return NewPlayer(m, opt), nil
}

// NewPlayer plays a decoded clip.
func NewPlayer(m *Media, opt Options) *Player {
	if opt.Clock == nil {
		opt.Clock = WallClock{}
	}

	if opt.OpenVoice == nil {
		opt.OpenVoice = EbitenVoice
	}

	p := &Player{clip: m.Clip, vid: m.Video, pcm: m.PCM, clock: opt.Clock, vol: 1, open: opt.OpenVoice}
	if !opt.LazyVoice {
		p.openSound()
	}

	p.show(0, true)

	return p
}

// openSound asks for a voice for the clip's sound, once.
func (p *Player) openSound() {
	p.tried = true

	if p.pcm == nil {
		p.noSound = "the clip has no sound track"

		return
	}

	voice, err := p.open(p.pcm)

	switch {
	case err == nil && voice != nil:
		p.voice = voice
	case errors.Is(err, music.ErrNoAudio):
		p.noSound = "no audio output is open in this window"
	case err != nil:
		p.noSound = "the audio output failed: " + err.Error()
	default:
		p.noSound = "no audio output"
	}
}

// Clip is the clip being played.
func (p *Player) Clip() Clip { return p.clip }

// Size is the picture size in pixels.
func (p *Player) Size() (width, height int) { return p.vid.Size() }

// FPS is the frame rate.
func (p *Player) FPS() float64 { return p.vid.FPS() }

// Frames is the number of pictures.
func (p *Player) Frames() int { return p.vid.Len() }

// Duration is the length of the clip.
func (p *Player) Duration() time.Duration { return p.vid.Duration() }

// PCM is the decoded sound, nil when the clip has none.
func (p *Player) PCM() *PCM { return p.pcm }

// HasSound reports that the clip's sound goes to an output.
func (p *Player) HasSound() bool { return p.voice != nil }

// SoundPending reports a clip with a sound track whose output has not been
// opened yet: Options.LazyVoice, before the first Play.
func (p *Player) SoundPending() bool { return !p.tried && p.pcm != nil }

// SoundStalled reports a voice that was told to play and never started moving
// within soundStartWait, so the picture runs on the wall clock. It stays set
// until the next Play or Seek.
func (p *Player) SoundStalled() bool { return p.voice != nil && p.deaf }

// NoSound says why the clip is silent, empty when it has sound.
func (p *Player) NoSound() string { return p.noSound }

// State is where playback stands.
func (p *Player) State() State { return p.state }

// Frame is the picture on screen.
func (p *Player) Frame() Frame { return p.cur }

// Shown counts the pictures put on screen since New. It grows by one every
// time Update, Seek, Stop or Play shows a different picture.
func (p *Player) Shown() int { return p.shown }

// Volume is the volume from 0 to 1, whether or not it is muted.
func (p *Player) Volume() float64 { return p.vol }

// Muted reports that the sound is off.
func (p *Player) Muted() bool { return p.muted }

// Position is the clip time: where the picture and the sound are.
func (p *Player) Position() time.Duration {
	if p.state != Playing {
		return p.pos
	}

	return p.clamp(p.pos + p.clock.Now().Sub(p.anchor))
}

func (p *Player) clamp(t time.Duration) time.Duration {
	return min(max(t, 0), p.Duration())
}

// Play starts, or resumes, or restarts a clip that has ended.
func (p *Player) Play() {
	if p.state == Playing {
		return
	}

	if p.state == Ended {
		p.pos = 0
	}

	if !p.tried {
		p.openSound()
	}

	p.state = Playing
	p.anchor = p.clock.Now()

	if p.pos == 0 {
		p.show(0, false)
	}

	p.startVoice()
}

// Pause holds the picture and the sound where they are.
func (p *Player) Pause() {
	if p.state != Playing {
		return
	}

	p.pos = p.Position()
	p.state = Paused
	p.stopVoice()
}

// Toggle plays a paused or stopped clip and pauses a playing one.
func (p *Player) Toggle() {
	if p.state == Playing {
		p.Pause()

		return
	}

	p.Play()
}

// Stop rewinds to the first picture and holds there.
func (p *Player) Stop() {
	p.pos = 0
	p.state = Stopped
	p.stopVoice()
	p.seekVoice(0)
	p.show(0, false)
}

// Seek moves to t, clamped to the clip, and shows the picture due there. A
// playing clip keeps playing from t; a paused one stays paused on that
// picture; an ended one is paused at t.
func (p *Player) Seek(t time.Duration) {
	p.pos = p.clamp(t)
	p.anchor = p.clock.Now()

	if p.state == Ended {
		p.state = Paused
	}

	p.seekVoice(p.pos)

	if p.state == Playing {
		p.wait, p.deaf, p.since = true, false, p.anchor
	}

	p.show(p.vid.IndexAt(p.pos), false)
}

// SetVolume sets the volume, 0 to 1.
func (p *Player) SetVolume(v float64) {
	p.vol = min(max(v, 0), 1)
	p.applyVolume()
}

// SetMuted turns the sound off or on without losing the volume.
func (p *Player) SetMuted(m bool) {
	p.muted = m
	p.applyVolume()
}

func (p *Player) applyVolume() {
	if p.voice == nil {
		return
	}

	if p.muted {
		p.voice.SetVolume(0)

		return
	}

	p.voice.SetVolume(p.vol)
}

// Update moves a playing clip on to the present. It reports whether a different
// picture is now on screen. Call it once per page tick; it does nothing while
// the clip is not playing.
func (p *Player) Update() bool {
	if p.state != Playing {
		return false
	}

	p.syncToSound()

	pos := p.Position()
	if pos >= p.Duration() {
		p.state = Ended
		p.pos = p.Duration()
		p.stopVoice()

		before := p.shown
		p.show(p.vid.Len()-1, false)

		return p.shown != before
	}

	before := p.shown
	p.show(p.vid.IndexAt(pos), false)

	return p.shown != before
}

// syncToSound follows the sound clock while the sound plays: a small gap is
// closed a little on each update, a large one at once.
func (p *Player) syncToSound() {
	if p.voice == nil || p.deaf || !p.voice.Playing() {
		return
	}

	now := p.clock.Now()

	if p.wait {
		if p.voice.Position() <= p.pos && now.Sub(p.since) < soundStartWait {
			p.anchor = now // hold: the sound has not moved yet

			return
		}

		p.wait = false
		p.deaf = p.voice.Position() <= p.pos
		if p.deaf {
			return
		}
	}

	wall := p.pos + now.Sub(p.anchor)
	drift := p.voice.Position() - wall

	if drift > maxDrift || drift < -maxDrift {
		p.pos = p.voice.Position()
	} else {
		p.pos = wall + drift/nudgeDiv
	}

	p.anchor = now
}

// show puts picture index on screen. force replaces the picture even when
// index is the one already shown.
func (p *Player) show(index int, force bool) {
	index = min(max(index, 0), p.vid.Len()-1)

	if !force && p.cur.Image != nil && index == p.cur.Index {
		return
	}

	p.cur = p.vid.Frame(index)
	p.shown++
}

// startVoice starts the sound at the clip time.
func (p *Player) startVoice() {
	if p.voice == nil {
		return
	}

	p.seekVoice(p.pos)
	p.applyVolume()
	p.voice.Play()
	p.wait, p.deaf, p.since = true, false, p.clock.Now()
}

func (p *Player) stopVoice() {
	if p.voice != nil {
		p.voice.Pause()
	}
}

func (p *Player) seekVoice(t time.Duration) {
	if p.voice != nil {
		_ = p.voice.Seek(t)
	}
}

// Close releases the sound.
func (p *Player) Close() error {
	if p.voice == nil {
		return nil
	}

	err := p.voice.Close()
	p.voice = nil

	return err
}
