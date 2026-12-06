package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe/examples/video"
)

// This file keeps the Video player tab in step with the player. The page tick
// (videoTick) runs once per frame:
//
//   - The clock moves (video.Player.Update), and when it shows a different
//     picture the tick encodes it, registers it with SetImage under a new name
//     and points the surface <img> at that name with one PatchElements call.
//     The call re-lays out only the fixed-size boxes it names, so the page is
//     not laid out again, and no frame goes through Redraw.
//   - The played part of the seek bar, the time, the frame count, the labels
//     and the status line ride in the same call, and only when their text
//     changed.
//   - The window parks an idle page, so while the clip plays the tick asks for
//     its next frame with WantFrameAt.

// videoFrameEvery is how soon the tick asks for the next frame while playing.
// The clip runs at 24 fps; asking every 16 ms keeps the picture within a frame
// of the clock.
const videoFrameEvery = 16 * time.Millisecond

// handleVideoAction handles the buttons of the Video player tab. page may be
// nil. It reports whether the action belonged to the tab. The page tick shows
// the result.
func (a *App) handleVideoAction(_ context.Context, page *ownframe.Page, action string) (bool, error) {
	if !strings.HasPrefix(action, "video-") {
		return false, nil
	}

	switch action {
	case videoPlayAction:
		a.video.Toggle()
	case videoStopAction:
		a.video.Stop()
	case videoMuteAction:
		a.video.ToggleMute()
	default:
		return false, nil
	}

	if page != nil {
		page.WantFrameAt(time.Now())
	}

	return true, nil
}

// bindVideo points the tab's Head at the app's session. Call it after the tabs
// or the session are replaced.
func (a *App) bindVideo() {
	for i := range a.tabs {
		if a.tabs[i].ID == videoTabID {
			a.tabs[i].Head = func() string { return videoHead(a.video.View()) }
		}
	}
}

// videoTrack returns the box with the given id, and whether the page has it.
func videoTrack(page *ownframe.Page, id string) (ownframe.Box, bool) {
	for _, b := range page.Boxes() {
		if b.ID == id {
			return b, true
		}
	}

	return ownframe.Box{}, false
}

// videoHandlers are the pointer handlers of the seek bar and the volume bar:
// a press sets the position or the volume where the pointer is, and a drag on
// the seek bar scrubs through the clip.
func (a *App) videoHandlers(page *ownframe.Page) ownframe.Handlers {
	var dragX float64

	seekAt := func(x float64) {
		if b, ok := videoTrack(page, videoSeekID); ok && b.W > 0 {
			a.video.SeekFraction((x - b.X) / b.W)
		}
	}

	return ownframe.Handlers{
		Press: func(_ context.Context, box ownframe.Box, x, _ float64) (bool, error) {
			switch box.ID {
			case videoSeekID, videoFillID:
				dragX = x
				seekAt(x)
			case videoVolID, videoVolFillID:
				if b, ok := videoTrack(page, videoVolID); ok && b.W > 0 {
					a.video.SetVolumeFraction((x - b.X) / b.W)
				}
			default:
				return false, nil
			}

			page.WantFrameAt(time.Now())

			return true, nil
		},
		DragStart: func(_ context.Context, box ownframe.Box) (bool, error) {
			if box.ID != videoSeekID && box.ID != videoFillID {
				return false, nil
			}

			a.video.BeginScrub()

			return true, nil
		},
		DragMove: func(_ context.Context, dx, _ float64) error {
			if !a.video.scrubbing {
				return nil
			}

			dragX += dx
			seekAt(dragX)
			page.WantFrameAt(time.Now())

			return nil
		},
		DragEnd: func(context.Context) error {
			a.video.EndScrub()
			page.WantFrameAt(time.Now())

			return nil
		},
	}
}

// videoShown is what the page was last told, so a frame patches only a change.
type videoShown struct {
	play, mute, time, frame, status, vol string
	fill, volFill                        int
}

// videoTicker follows the player frame by frame.
type videoTicker struct {
	app  *App
	page *ownframe.Page

	// open is set while the tab's picture is in the document.
	open bool
	// gen is the page generation after the last patch. Another one means
	// something else redrew the page, loaded a tab or resized it, and the
	// next patch rewrites everything.
	gen   uint64
	fresh bool

	n     int    // pictures put on the page so far
	name  string // image name the surface points at, "" before the first
	shown videoShown
	seen  int // video.Player.Shown at the last picture
	err   error
}

// videoTick is the page tick of the Video player tab.
func (a *App) videoTick(page *ownframe.Page) func(context.Context) error {
	t := &videoTicker{app: a, page: page, fresh: true}

	return t.tick
}

func (t *videoTicker) tick(ctx context.Context) error {
	s := t.app.video
	if !s.Started() {
		return nil
	}

	if gen := t.page.Probe().Generation(); gen != t.gen {
		_, t.open = videoTrack(t.page, videoSurfaceID)
		t.fresh, t.gen = true, gen
	}

	p := s.Player()
	if p == nil {
		return nil
	}

	if !t.open {
		// The person left the tab: the clip stops with it, picture and sound.
		p.Pause()

		return nil
	}

	if !s.scrubbing {
		p.Update()
	}

	t.patch(ctx, s)

	if p.State() == video.Playing {
		t.page.WantFrameAt(time.Now().Add(videoFrameEvery))
	}

	return nil
}

// patch writes what changed into the page, in one PatchElements call.
func (t *videoTicker) patch(ctx context.Context, s *videoSession) {
	p := s.Player()
	v := s.View()
	now := videoShown{
		play: v.PlayLabel, mute: v.MuteLabel, time: v.TimeText, frame: v.FrameText, status: v.Status, vol: v.VolText,
		fill: videoFillPx(v.Fraction), volFill: videoVolPx(v.Volume),
	}

	var (
		patches []ownframe.ElementPatch
		prev    string
	)

	text := func(id, value string, changed bool) {
		if changed || t.fresh {
			patches = append(patches, ownframe.ElementPatch{ID: id, Edits: []ownframe.ElementEdit{{Text: &value}}})
		}
	}

	style := func(box, fill string, px int, changed bool) {
		if changed || t.fresh {
			patches = append(patches, ownframe.ElementPatch{ID: box, Edits: []ownframe.ElementEdit{{ID: fill, Attribute: "style", Value: fmt.Sprintf("width:%dpx", px)}}})
		}
	}

	if t.fresh || p.Shown() != t.seen {
		t.n++
		prev, t.name = t.name, videoFrameName(t.n)
		t.page.SetImage(t.name, p.Frame().PNG())
		t.seen = p.Shown()

		patches = append(patches, ownframe.ElementPatch{ID: videoScreenID, Edits: []ownframe.ElementEdit{{ID: videoSurfaceID, Attribute: "src", Value: t.name}}})
	}

	text(videoPlayID, now.play, now.play != t.shown.play)
	text(videoMuteID, now.mute, now.mute != t.shown.mute)
	text(videoTimeID, now.time, now.time != t.shown.time)
	text(videoFrameID, now.frame, now.frame != t.shown.frame)
	text(videoStatusID, now.status, now.status != t.shown.status)
	text(videoVolTextID, now.vol, now.vol != t.shown.vol)
	style(videoSeekID, videoFillID, now.fill, now.fill != t.shown.fill)
	style(videoVolID, videoVolFillID, now.volFill, now.volFill != t.shown.volFill)

	if len(patches) == 0 {
		return
	}

	if err := t.page.PatchElements(ctx, patches); err != nil {
		t.err = err
		t.fresh = true

		return
	}

	t.err, t.fresh, t.shown, t.gen = nil, false, now, t.page.Probe().Generation()

	if prev != "" {
		t.page.SetImage(prev, nil) // the page no longer points at it
	}
}
