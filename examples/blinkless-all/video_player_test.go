package main

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/draw"
	"strconv"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe/examples/music"
	"github.com/chinmay-sawant/ownframe/examples/video"
)

// These tests play the Video player tab headless: a manual clock moves the
// tick, a fake voice stands in for the sound card, and the page's display list
// says what is on screen. No window and no audio device are needed. What they
// cannot say is how the picture looks in a real window or how the sound
// sounds.

// fakeVideoVoice is a sound card that moves only when the test runs it.
type fakeVideoVoice struct {
	playing bool
	pos     time.Duration
	vol     float64
}

func (f *fakeVideoVoice) Play()                   { f.playing = true }
func (f *fakeVideoVoice) Pause()                  { f.playing = false }
func (f *fakeVideoVoice) Playing() bool           { return f.playing }
func (f *fakeVideoVoice) Position() time.Duration { return f.pos }
func (f *fakeVideoVoice) Duration() time.Duration { return 16 * time.Second }
func (f *fakeVideoVoice) Seek(t time.Duration) error {
	f.pos = t

	return nil
}
func (f *fakeVideoVoice) SetVolume(v float64) { f.vol = v }
func (f *fakeVideoVoice) Close() error        { return nil }

// videoRig is the tab open in a page, with its clock and its fake sound.
type videoRig struct {
	t     *testing.T
	ctx   context.Context
	app   *App
	page  *ownframe.Page
	clock *manualLiveClock
	voice *fakeVideoVoice
	media *video.Media
}

// videoTestTick is one page tick: 60 a second.
const videoTestTick = time.Second / 60

func newVideoRig(t *testing.T, env func(*videoEnv)) *videoRig {
	t.Helper()

	m, err := video.Bundled()
	if err != nil {
		t.Fatal(err)
	}

	r := &videoRig{t: t, ctx: context.Background(), clock: &manualLiveClock{t: time.Unix(5000, 0)}, voice: &fakeVideoVoice{}, media: m}

	venv := videoEnv{
		Audio: func() error { return nil },
		Open:  func(*video.PCM) (music.Voice, error) { return r.voice, nil },
		Clock: r.clock,
	}
	if env != nil {
		env(&venv)
	}

	r.app, err = NewApp(catalogPath())
	if err != nil {
		t.Fatal(err)
	}

	r.app.video = newVideoSession(venv)
	r.app.bindVideo()

	r.page, err = r.app.NewPage(r.ctx, videoTabID, 1000, 1500)
	if err != nil {
		t.Fatal(err)
	}

	r.tick()

	return r
}

// tick runs the page tick once without moving the clock.
func (r *videoRig) tick() {
	r.t.Helper()

	if err := r.page.Testing().Tick(r.ctx); err != nil {
		r.t.Fatal(err)
	}
}

// run plays d of wall time, one tick at a time, the sound card running too.
func (r *videoRig) run(d time.Duration) {
	r.t.Helper()

	for range int(d / videoTestTick) {
		r.clock.advance(videoTestTick)
		r.voice.pos += map[bool]time.Duration{true: videoTestTick}[r.voice.playing]
		r.tick()
	}
}

// click presses the box with the given id.
func (r *videoRig) click(id string) {
	r.t.Helper()

	b := r.box(id)
	if err := r.page.Click(r.ctx, b.X+b.W/2, b.Y+b.H/2); err != nil {
		r.t.Fatal(err)
	}

	r.tick() // the window ticks in the same frame as the click
}

func (r *videoRig) box(id string) ownframe.Box {
	r.t.Helper()

	b, ok := videoTrack(r.page, id)
	if !ok {
		r.t.Fatalf("the page has no box %q", id)
	}

	return b
}

// surface decodes the picture the display list holds for the video surface.
func (r *videoRig) surface() *image.RGBA {
	r.t.Helper()

	d := r.page.Probe().Display()
	if d == nil {
		r.t.Fatal("the page has no display list")
	}

	var found *image.RGBA

	for i := range d.Ops {
		data, _, _ := d.Ops[i].ImageBytes()
		if len(data) == 0 || d.Ops[i].H < 100 {
			continue
		}

		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			r.t.Fatalf("surface image does not decode: %v", err)
		}

		rgba := image.NewRGBA(img.Bounds())
		draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Src)

		if found != nil {
			r.t.Fatal("two big images on the page")
		}

		found = rgba
	}

	if found == nil {
		r.t.Fatal("no video surface in the display list")
	}

	return found
}

// frameShown is the index of the clip's picture the surface holds, or -1 when
// it is none of them.
func (r *videoRig) frameShown() int {
	r.t.Helper()

	got := r.surface()

	for i := range r.media.Video.Len() {
		if bytes.Equal(got.Pix, r.media.Video.Frame(i).Image.Pix) {
			return i
		}
	}

	return -1
}

// text is the first text run inside the box with the given id.
func (r *videoRig) text(id string) string {
	r.t.Helper()

	op := ownframe.Text(r.page.Probe().Display(), r.box(id))
	if op == nil {
		r.t.Fatalf("no text in %q", id)
	}

	return op.Text
}

// fillPx is the width in CSS px of the fill of colour c inside the box.
func (r *videoRig) fillPx(id string, c [3]float64) float64 {
	r.t.Helper()

	d := r.page.Probe().Display()

	op := ownframe.Fill(d, r.box(id), c)
	if op == nil {
		return 0 // a fill of no width paints nothing
	}

	return op.W * d.PixelPerPoint
}

// The two fills of the tab, as the display list stores their colours.
//
//nolint:gochecknoglobals // read-only colours, as the stylesheet writes them
var (
	videoSeekColor = [3]float64{15.0 / 255, 118.0 / 255, 110.0 / 255} // #0f766e
	videoVolColor  = [3]float64{13.0 / 255, 148.0 / 255, 136.0 / 255} // #0d9488
)

// surfaceIs reports that the surface holds picture index idx of the clip.
func (r *videoRig) surfaceIs(idx int) bool {
	r.t.Helper()

	return bytes.Equal(r.surface().Pix, r.media.Video.Frame(idx).Image.Pix)
}

// player is the session's player.
func (r *videoRig) player() *video.Player { return r.app.video.Player() }

// pressAt presses the track with the given id at fraction frac of its width.
func (r *videoRig) pressAt(id string, frac float64) {
	r.t.Helper()

	b := r.box(id)
	if err := r.page.Edit().Press(r.ctx, b.X+b.W*frac, b.Y+b.H/2); err != nil {
		r.t.Fatal(err)
	}

	if err := r.page.Edit().Release(r.ctx); err != nil {
		r.t.Fatal(err)
	}

	r.tick()
}

// pageText joins every text run of the display list.
func (r *videoRig) pageText() string {
	r.t.Helper()

	var b bytes.Buffer

	for _, op := range r.page.Probe().Display().Ops {
		if op.Kind == ownframe.DisplayOpText {
			b.WriteString(op.Text)
			b.WriteByte(' ')
		}
	}

	return b.String()
}

func TestVideoTabShowsTheCreditAndTheFirstPicture(t *testing.T) {
	r := newVideoRig(t, nil)

	text := r.pageText()
	for _, want := range []string{"Big Buck Bunny", "Blender Foundation", "Creative Commons Attribution 3.0", "https://peach.blender.org/"} {
		if !bytes.Contains([]byte(text), []byte(want)) {
			t.Errorf("the tab does not show %q", want)
		}
	}

	if got := r.frameShown(); got != 0 {
		t.Fatalf("before Play the surface shows picture %d, want 0", got)
	}

	if r.text(videoPlayID) != "Play" || r.text(videoTimeID) != "0:00.0 / 0:16.0" || r.text(videoFrameID) != "frame 1/384" {
		t.Fatalf("readouts: %q %q %q", r.text(videoPlayID), r.text(videoTimeID), r.text(videoFrameID))
	}

	if st := r.text(videoStatusID); !bytes.Contains([]byte(st), []byte("Ready: 320x180 at 24 fps")) {
		t.Fatalf("status %q", st)
	}

	if px := r.fillPx(videoSeekID, videoSeekColor); px > 1 {
		t.Fatalf("the seek bar is %v px wide at the start", px)
	}
}

func TestVideoPlayChangesThePictureWithoutLayingOutThePage(t *testing.T) {
	r := newVideoRig(t, nil)

	r.click(videoPlayID)

	before := r.page.Probe().Stats() // the click itself redraws once

	if r.text(videoPlayID) != "Pause" {
		t.Fatalf("after Play the button says %q", r.text(videoPlayID))
	}

	last, changes := -1, 0
	seen := map[int]bool{}

	for range 120 { // two seconds of ticks
		r.clock.advance(videoTestTick)
		r.voice.pos += videoTestTick
		r.tick()

		idx := r.player().Frame().Index
		if idx < last {
			t.Fatalf("the picture went back from %d to %d", last, idx)
		}

		if idx != last {
			changes++

			if !r.surfaceIs(idx) {
				t.Fatalf("picture %d is not what the display list holds", idx)
			}
		}

		seen[idx] = true
		last = idx
	}

	if len(seen) < 45 || changes < 45 {
		t.Fatalf("two seconds showed %d distinct pictures (%d changes), want about 48", len(seen), changes)
	}

	if idx := r.frameShown(); idx < 46 || idx > 48 {
		t.Fatalf("after 2 s the surface holds picture %d, want 47", idx)
	}

	if tm := r.text(videoTimeID); tm != "0:01.9 / 0:16.0" && tm != "0:02.0 / 0:16.0" {
		t.Fatalf("time %q after 2 s", tm)
	}

	if want := "frame " + strconv.Itoa(r.player().Frame().Index+1) + "/384"; r.text(videoFrameID) != want {
		t.Fatalf("frame readout %q, want %q", r.text(videoFrameID), want)
	}

	if px := r.fillPx(videoSeekID, videoSeekColor); px < 78 || px > 82 {
		t.Fatalf("seek bar is %v px wide after 2 s of 16, want 80", px)
	}

	after := r.page.Probe().Stats()
	if after.Redraws != before.Redraws || after.Parses != before.Parses || after.FullLayouts != before.FullLayouts {
		t.Fatalf("playing laid the page out again: redraws %d to %d, parses %d to %d, full layouts %d to %d",
			before.Redraws, after.Redraws, before.Parses, after.Parses, before.FullLayouts, after.FullLayouts)
	}

	next := r.page.Testing().NextFrameAt() // reads and clears the request
	if next.IsZero() || time.Until(next) > 50*time.Millisecond {
		t.Fatalf("a playing page must ask for a frame within a frame time, or an idle window parks it: %v", time.Until(next))
	}
}

func TestVideoPauseHoldsThePictureAndPlayResumes(t *testing.T) {
	r := newVideoRig(t, nil)
	r.click(videoPlayID)
	r.run(2 * time.Second)
	r.click(videoPlayID)

	if r.text(videoPlayID) != "Play" || r.voice.playing {
		t.Fatalf("after Pause: button %q, sound playing %v", r.text(videoPlayID), r.voice.playing)
	}

	idx := r.player().Frame().Index
	held := append([]byte(nil), r.surface().Pix...)
	heldTime := r.text(videoTimeID)

	if !r.surfaceIs(idx) {
		t.Fatalf("the surface does not hold picture %d at the pause", idx)
	}

	r.run(3 * time.Second)

	if !bytes.Equal(held, r.surface().Pix) || r.text(videoTimeID) != heldTime || r.player().Frame().Index != idx {
		t.Fatal("the picture or the time moved while paused")
	}

	if st := r.text(videoStatusID); !bytes.Contains([]byte(st), []byte("Paused at "+heldTime[:6])) {
		t.Fatalf("status %q, want it to say Paused at %s", st, heldTime[:6])
	}

	r.click(videoPlayID)
	r.run(time.Second)

	if got := r.player().Frame().Index; got < idx+22 || got > idx+26 {
		t.Fatalf("a second after resuming the picture is %d, was %d", got, idx)
	}

	if !r.surfaceIs(r.player().Frame().Index) {
		t.Fatal("the surface does not follow the picture after resuming")
	}
}

func TestVideoSeekBarLandsOnTheFrameUnderThePointer(t *testing.T) {
	r := newVideoRig(t, nil)

	// Stopped: a press on the bar shows that picture and stays stopped.
	r.pressAt(videoSeekID, 0.5)

	if r.player().State() == video.Playing {
		t.Fatal("a seek started the clip")
	}

	if idx := r.frameShown(); idx != 192 {
		t.Fatalf("a press at 50%% shows picture %d, want 192", idx)
	}

	if r.text(videoTimeID) != "0:08.0 / 0:16.0" || r.text(videoFrameID) != "frame 193/384" {
		t.Fatalf("readouts %q %q", r.text(videoTimeID), r.text(videoFrameID))
	}

	if px := r.fillPx(videoSeekID, videoSeekColor); px < 318 || px > 322 {
		t.Fatalf("the bar is %v px wide at 50%%, want 320", px)
	}

	r.pressAt(videoSeekID, 0.25)

	if idx := r.frameShown(); idx != 96 || r.text(videoTimeID) != "0:04.0 / 0:16.0" {
		t.Fatalf("a press at 25%% shows picture %d at %s, want 96 at 0:04.0", idx, r.text(videoTimeID))
	}

	// Playing: the seek moves the clock and the picture goes on from there.
	r.click(videoPlayID)
	r.run(500 * time.Millisecond)
	r.pressAt(videoSeekID, 0.75)

	if r.player().State() != video.Playing || r.voice.pos != 12*time.Second {
		t.Fatalf("seek while playing: state %v, sound at %v", r.player().State(), r.voice.pos)
	}

	r.run(time.Second)

	if idx := r.player().Frame().Index; idx < 286 || idx > 313 {
		t.Fatalf("a second after seeking to 12 s the picture is %d, want about 288 to 312", idx)
	}

	if !r.surfaceIs(r.player().Frame().Index) {
		t.Fatal("the surface does not follow the picture after the seek")
	}
}

func TestVideoDraggingTheSeekBarScrubsAndResumes(t *testing.T) {
	r := newVideoRig(t, nil)
	r.click(videoPlayID)
	r.run(time.Second)

	b := r.box(videoSeekID)
	y := b.Y + b.H/2

	claimed, err := r.page.Testing().BeginDrag(r.ctx, b.X+b.W*0.1, y)
	if err != nil || !claimed {
		t.Fatalf("the seek bar did not claim the drag: %v %v", claimed, err)
	}

	if r.player().State() == video.Playing {
		t.Fatal("scrubbing left the clip playing")
	}

	for _, f := range []float64{0.2, 0.4, 0.6} {
		if err = r.page.Testing().MoveDrag(r.ctx, b.X+b.W*f, y); err != nil {
			t.Fatal(err)
		}

		r.tick()

		want := int(f * 384)
		if got := r.player().Frame().Index; got < want-1 || got > want+1 {
			t.Fatalf("dragging to %.0f%% shows picture %d, want %d", f*100, got, want)
		}

		if !r.surfaceIs(r.player().Frame().Index) {
			t.Fatalf("the surface lags the drag at %.0f%%", f*100)
		}
	}

	if err = r.page.Testing().EndDrag(r.ctx); err != nil {
		t.Fatal(err)
	}

	if r.player().State() != video.Playing {
		t.Fatalf("the clip did not resume after the drag: %v", r.player().State())
	}

	r.run(500 * time.Millisecond)

	if got := r.player().Position(); got < 9500*time.Millisecond || got > 10300*time.Millisecond {
		t.Fatalf("after the drag to 60%% and half a second the clip is at %v", got)
	}
}

func TestVideoStopRewindsToTheFirstPicture(t *testing.T) {
	r := newVideoRig(t, nil)
	r.click(videoPlayID)
	r.run(2 * time.Second)
	r.click("vp-stop")

	if r.player().State() != video.Stopped || r.voice.playing || r.voice.pos != 0 {
		t.Fatalf("stop: %v, sound playing %v at %v", r.player().State(), r.voice.playing, r.voice.pos)
	}

	if r.frameShown() != 0 || r.text(videoTimeID) != "0:00.0 / 0:16.0" || r.text(videoPlayID) != "Play" {
		t.Fatalf("after Stop: picture %d, time %q, button %q", r.frameShown(), r.text(videoTimeID), r.text(videoPlayID))
	}

	r.run(time.Second)

	if r.frameShown() != 0 {
		t.Fatal("a stopped clip moved")
	}
}

func TestVideoPlaysToTheEndThenReplays(t *testing.T) {
	r := newVideoRig(t, nil)
	r.pressAt(videoSeekID, 0.96)
	r.click(videoPlayID)
	r.run(2 * time.Second)

	if r.player().State() != video.Ended || r.text(videoPlayID) != "Replay" || r.voice.playing {
		t.Fatalf("at the end: %v, button %q, sound playing %v", r.player().State(), r.text(videoPlayID), r.voice.playing)
	}

	if idx := r.frameShown(); idx != 383 || r.text(videoTimeID) != "0:16.0 / 0:16.0" {
		t.Fatalf("the last picture is %d at %s, want 383 at 0:16.0", idx, r.text(videoTimeID))
	}

	r.click(videoPlayID)
	r.run(500 * time.Millisecond)

	if idx := r.player().Frame().Index; idx < 10 || idx > 13 || r.player().State() != video.Playing {
		t.Fatalf("replay: picture %d, state %v", idx, r.player().State())
	}
}

func TestVideoVolumeAndMute(t *testing.T) {
	r := newVideoRig(t, nil)
	r.click(videoPlayID)

	if r.voice.vol != videoVolumeDefault || r.text(videoVolTextID) != "80%" {
		t.Fatalf("default volume: sound %v, readout %q", r.voice.vol, r.text(videoVolTextID))
	}

	r.pressAt(videoVolID, 0.5)

	if r.voice.vol < 0.49 || r.voice.vol > 0.51 || r.text(videoVolTextID) != "50%" {
		t.Fatalf("a press at the middle of the volume bar: sound %v, readout %q", r.voice.vol, r.text(videoVolTextID))
	}

	if px := r.fillPx(videoVolID, videoVolColor); px < 44 || px > 46 {
		t.Fatalf("volume fill %v px, want 45", px)
	}

	r.click(videoMuteID)

	if r.voice.vol != 0 || r.text(videoMuteID) != "Unmute" || r.text(videoVolTextID) != "muted" {
		t.Fatalf("muted: sound %v, button %q, readout %q", r.voice.vol, r.text(videoMuteID), r.text(videoVolTextID))
	}

	r.click(videoMuteID)

	if r.voice.vol < 0.49 || r.voice.vol > 0.51 || r.text(videoMuteID) != "Mute" {
		t.Fatalf("unmuted: sound %v, button %q", r.voice.vol, r.text(videoMuteID))
	}
}

func TestVideoPictureFollowsTheSoundNotTheWall(t *testing.T) {
	r := newVideoRig(t, nil)
	r.click(videoPlayID)

	// A sound card that runs at 60% of real time.
	for range 180 {
		r.clock.advance(videoTestTick)
		r.voice.pos += videoTestTick * 6 / 10
		r.tick()
	}

	heard := r.voice.pos

	if got := r.player().Position(); got < heard-100*time.Millisecond || got > heard+100*time.Millisecond {
		t.Fatalf("clip time %v, the sound is at %v", got, heard)
	}

	if want := int(heard.Seconds() * 24); r.player().Frame().Index < want-3 || r.player().Frame().Index > want+3 {
		t.Fatalf("picture %d, the sound is at picture %d", r.player().Frame().Index, want)
	}

	if !r.surfaceIs(r.player().Frame().Index) {
		t.Fatal("the surface does not show the picture the sound is at")
	}
}

func TestVideoWithoutAnAudioDevicePlaysSilentAndSaysSo(t *testing.T) {
	for name, env := range map[string]func(*videoEnv){
		"audio refused": func(e *videoEnv) { e.Audio = func() error { return errors.New("no audio device found (test)") } },
		"no audio":      func(e *videoEnv) { e.Audio = nil },
	} {
		t.Run(name, func(t *testing.T) {
			r := newVideoRig(t, env)

			if st := r.text(videoStatusID); !bytes.Contains([]byte(st), []byte("Sound starts with Play")) {
				t.Fatalf("before Play the status is %q", st)
			}

			r.click(videoPlayID)
			r.run(2 * time.Second)

			st := r.text(videoStatusID)
			if !bytes.Contains([]byte(st), []byte("Silent: ")) || !bytes.Contains([]byte(st), []byte("wall clock")) {
				t.Fatalf("status %q does not say the clip is silent", st)
			}

			if name == "audio refused" && !bytes.Contains([]byte(st), []byte("no audio device found")) {
				t.Fatalf("status %q does not give the reason", st)
			}

			if idx := r.player().Frame().Index; idx < 46 || idx > 48 || !r.surfaceIs(idx) {
				t.Fatalf("silent playback: picture %d after 2 s, want 47 on the surface", idx)
			}

			if r.voice.playing {
				t.Fatal("a voice played although there was no audio output")
			}
		})
	}
}

func TestVideoLeavingTheTabStopsTheClip(t *testing.T) {
	r := newVideoRig(t, nil)
	r.click(videoPlayID)
	r.run(time.Second)

	if err := r.app.loadTab(r.ctx, r.page, "nav"); err != nil {
		t.Fatal(err)
	}

	r.tick()

	if r.player().State() != video.Paused || r.voice.playing {
		t.Fatalf("after leaving: %v, sound playing %v", r.player().State(), r.voice.playing)
	}

	at := r.player().Position()
	r.run(2 * time.Second)

	if r.player().Position() != at {
		t.Fatal("the clip kept running behind another tab")
	}

	// Back on the tab, the picture is where it was left, and Play carries on.
	if err := r.app.loadTab(r.ctx, r.page, videoTabID); err != nil {
		t.Fatal(err)
	}

	r.tick()

	if !r.surfaceIs(r.player().Frame().Index) || r.text(videoPlayID) != "Play" {
		t.Fatalf("on return the surface does not hold picture %d (button %q)", r.player().Frame().Index, r.text(videoPlayID))
	}

	r.click(videoPlayID)
	r.run(time.Second)

	if got := r.player().Position(); got < at+950*time.Millisecond {
		t.Fatalf("play after returning: %v, was %v", got, at)
	}
}

func TestVideoSurvivesAPageRedraw(t *testing.T) {
	r := newVideoRig(t, nil)
	r.click(videoPlayID)
	r.run(time.Second)

	if err := r.page.Redraw(r.ctx); err != nil {
		t.Fatal(err)
	}

	r.run(500 * time.Millisecond)

	if !r.surfaceIs(r.player().Frame().Index) || r.text(videoTimeID) == "0:00.0 / 0:16.0" {
		t.Fatalf("after a redraw the surface lost the picture: time %q", r.text(videoTimeID))
	}

	if err := r.page.Load(r.ctx, r.app.Page(videoTabID)); err != nil {
		t.Fatal(err)
	}

	r.run(500 * time.Millisecond)

	if !r.surfaceIs(r.player().Frame().Index) || r.text(videoFrameID) != "frame "+strconv.Itoa(r.player().Frame().Index+1)+"/384" {
		t.Fatalf("after reloading the tab the page does not follow the player: %q", r.text(videoFrameID))
	}
}

func TestVideoClockText(t *testing.T) {
	for _, c := range []struct {
		d    time.Duration
		want string
	}{
		{0, "0:00.0"}, {99 * time.Millisecond, "0:00.0"}, {100 * time.Millisecond, "0:00.1"},
		{16 * time.Second, "0:16.0"}, {61*time.Second + 500*time.Millisecond, "1:01.5"}, {10 * time.Minute, "10:00.0"},
	} {
		if got := videoClock(c.d); got != c.want {
			t.Errorf("videoClock(%v) = %q, want %q", c.d, got, c.want)
		}
	}
}

func TestVideoAudioDeviceProbe(t *testing.T) {
	none := func(string) bool { return false }
	noGlob := func(string) ([]string, error) { return nil, nil }

	for _, c := range []struct {
		name   string
		goos   string
		env    map[string]string
		exists func(string) bool
		glob   func(string) ([]string, error)
		ok     bool
	}{
		{"windows is assumed to have a device", "windows", nil, none, noGlob, true},
		{"mac is assumed to have a device", "darwin", nil, none, noGlob, true},
		{"linux with nothing", "linux", nil, none, noGlob, false},
		{"linux with a pulse server variable", "linux", map[string]string{"PULSE_SERVER": "unix:/x"}, none, noGlob, true},
		{"linux with a pulse socket", "linux", map[string]string{"XDG_RUNTIME_DIR": "/run/user/7"}, func(p string) bool { return p == "/run/user/7/pulse/native" }, noGlob, true},
		{"linux with pipewire", "linux", nil, func(p string) bool { return p == "/run/user/1000/pipewire-0" }, noGlob, true},
		{"linux with wslg", "linux", nil, func(p string) bool { return p == "/mnt/wslg/PulseServer" }, noGlob, true},
		{"linux with an alsa card", "linux", nil, none, func(string) ([]string, error) { return []string{"/dev/snd/pcmC0D0p"}, nil }, true},
	} {
		err := videoAudioDevice(c.goos, func(k string) string { return c.env[k] }, c.exists, c.glob, 1000)
		if (err == nil) != c.ok {
			t.Errorf("%s: error %v, want ok=%v", c.name, err, c.ok)
		}
	}
}

func TestVideoTabIsRegisteredAndHeadRendersWithoutAnApp(t *testing.T) {
	var tab Tab

	for _, c := range allTabs() {
		if c.ID == videoTabID {
			tab = c
		}
	}

	if tab.ID == "" || tab.Title != "Video player" || tab.Count() != 0 || tab.Head == nil {
		t.Fatalf("tab %+v", tab)
	}

	if head := tab.Head(); !bytes.Contains([]byte(head), []byte(videoSurfaceID)) || !bytes.Contains([]byte(head), []byte("Blender Foundation")) {
		t.Fatal("the unbound head does not draw the player")
	}
}

func TestVideoSoundThatNeverStartsIsReportedNotClaimed(t *testing.T) {
	r := newVideoRig(t, nil)
	r.click(videoPlayID)

	// The device accepted the voice but never moves its position.
	for range 150 {
		r.clock.advance(videoTestTick)
		r.tick()
	}

	st := r.text(videoStatusID)
	if bytes.Contains([]byte(st), []byte("Sound on")) || !bytes.Contains([]byte(st), []byte("audio output did not start")) {
		t.Fatalf("status %q claims sound that is not there", st)
	}

	if idx := r.player().Frame().Index; idx < 30 || !r.surfaceIs(idx) {
		t.Fatalf("the picture did not carry on by the wall clock: %d", idx)
	}
}
