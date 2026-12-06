package main

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

// This file keeps the Audio player tab in step with the sound. The page tick
// (audioTick) runs once per frame:
//
//   - The progress fill changes its width with a style patch on the track, a
//     whole pixel at a time, the way the video tab does. The engine repaints the
//     area the fill leaves, so a bar dragged backwards leaves nothing behind.
//   - The time, the status line, the Play label and the volume change only when
//     their text changes (once a second at most while playing), with
//     PatchElement.

const audioFrame = 33 * time.Millisecond // about 30 frames a second while a clip plays or decodes

// bindAudio points the tab's Head at the app's session. Call it after the
// tabs or the session are replaced.
func (a *App) bindAudio() {
	for i := range a.tabs {
		if a.tabs[i].ID == audioTabID {
			a.tabs[i].Head = func() string { return audioHead(a.audio.State()) }
		}
	}
}

// handleAudioAction handles the buttons of the Audio player tab. page may be
// nil. It reports whether the action belonged to the tab. The page tick shows
// the result.
func (a *App) handleAudioAction(ctx context.Context, page *ownframe.Page, action string) (bool, error) {
	if !strings.HasPrefix(action, "audio-") {
		return false, nil
	}

	switch action {
	case audioPlayAction:
		a.audio.Toggle(ctx)
	case audioStopAction:
		a.audio.Stop()
	case audioVolDownAction:
		a.audio.AdjustVolume(-audioVolumeStep)
	case audioVolUpAction:
		a.audio.AdjustVolume(audioVolumeStep)
	default:
		return false, nil
	}

	if page != nil {
		page.WantFrameAt(time.Now())
	}

	return true, nil
}

// audioShown is what the page was last told, so a frame patches only a change.
type audioShown struct {
	status, time, label, volume string
	fill                        int
}

// audioTicker follows the player frame by frame.
type audioTicker struct {
	app  *App
	page *ownframe.Page

	shown audioShown
}

// audioTick is the page tick of the Audio player tab.
func (a *App) audioTick(page *ownframe.Page) func(context.Context) error {
	t := &audioTicker{app: a, page: page}

	return t.tick
}

func (t *audioTicker) tick(ctx context.Context) error {
	s := t.app.audio
	s.Update()

	st := s.State()
	if st.Phase == audioLoading || st.Phase == audioPlaying {
		t.page.WantFrameAt(time.Now().Add(audioFrame))
	}

	t.patch(ctx, audioShown{
		status: audioMessage(st),
		time:   audioTimeText(st),
		label:  audioPlayLabel(st),
		volume: audioVolumeText(st),
		fill:   int(math.Round(audioFillPx(st.Fraction()))),
	}, st)

	return nil
}

// patchText writes text into the element id. An element the open tab does not
// have is not an error.
func (t *audioTicker) patchText(ctx context.Context, id, text string) {
	t.edit(ctx, id, ownframe.ElementEdit{Text: &text})
}

// edit patches one element. A patch may not change the size of the element,
// so every piece of text on the tab sits in a box of a fixed size.
func (t *audioTicker) edit(ctx context.Context, id string, e ownframe.ElementEdit) {
	_ = t.page.PatchElement(ctx, id, e)
}

// patch rewrites the pieces of the tab whose text changed.
func (t *audioTicker) patch(ctx context.Context, now audioShown, st audioState) {
	if now.status != t.shown.status {
		t.patchText(ctx, audioStatusID, now.status)
	}

	if now.time != t.shown.time {
		t.patchText(ctx, audioTimeID, now.time)
	}

	if now.label != t.shown.label {
		t.patchText(ctx, audioPlayID, now.label)
	}

	if now.volume != t.shown.volume {
		t.patchText(ctx, audioVolText, now.volume)

		style := fmt.Sprintf("width:%.0fpx", st.Volume*audioVolBarW)
		t.edit(ctx, audioVolFill, ownframe.ElementEdit{Attribute: "style", Value: style})
	}

	if now.fill != t.shown.fill {
		style := fmt.Sprintf("width:%dpx", now.fill)
		_ = t.page.PatchElements(ctx, []ownframe.ElementPatch{{
			ID:    audioSeekID,
			Edits: []ownframe.ElementEdit{{ID: audioFillID, Attribute: "style", Value: style}},
		}})
	}

	t.shown = now
}
