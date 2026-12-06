package main

import (
	"context"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

// This file lets the pointer move the audio position: a press on the progress
// bar jumps to that point, and a drag scrubs along it, as on the video tab.

// audioSeekID is the id of the progress track, the box the pointer hits.
const audioSeekID = "au-seek"

// SeekFraction moves the sound to frac of the clip, 0 to 1. It does nothing
// before the clip has been started, because there is nothing to move.
func (s *audioSession) SeekFraction(frac float64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.started {
		return
	}

	s.engine.SeekFraction(min(max(frac, 0), 1))
}

// BeginScrub starts a drag on the bar: the voice is held while the pointer
// moves, so the bar follows the pointer at once and the sound does not stutter.
func (s *audioSession) BeginScrub() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.started || s.scrubbing {
		return
	}

	st := s.stateLocked()
	s.resume = st.Phase == audioPlaying

	if st.Dur > 0 {
		s.scrubFrac = st.Fraction()
	}

	s.engine.Pause()
	s.scrubbing = true
}

// ScrubTo moves the bar to frac of the clip without touching the voice.
func (s *audioSession) ScrubTo(frac float64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.scrubbing {
		s.scrubFrac = min(max(frac, 0), 1)
	}
}

// EndScrub moves the voice to where the bar was left, once, and lets a clip
// that was playing go on.
func (s *audioSession) EndScrub() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.scrubbing {
		return
	}

	s.scrubbing = false
	s.engine.SeekFraction(s.scrubFrac)

	if s.resume {
		s.engine.Play()
	}
}

// audioHandlers are the pointer handlers of the progress bar. The page keeps
// one set of handlers, so mediaHandlers joins them with the video ones.
func (a *App) audioHandlers(page *ownframe.Page) ownframe.Handlers {
	var dragX float64

	fracAt := func(x float64) (float64, bool) {
		b, ok := videoTrack(page, audioSeekID)
		if !ok || b.W <= 0 {
			return 0, false
		}

		return (x - b.X) / b.W, true
	}

	return ownframe.Handlers{
		Press: func(_ context.Context, box ownframe.Box, x, _ float64) (bool, error) {
			if box.ID != audioSeekID && box.ID != audioFillID {
				return false, nil
			}

			dragX = x
			if f, ok := fracAt(x); ok {
				a.audio.SeekFraction(f)
			}

			page.WantFrameAt(time.Now())

			return true, nil
		},
		DragStart: func(_ context.Context, box ownframe.Box) (bool, error) {
			if box.ID != audioSeekID && box.ID != audioFillID {
				return false, nil
			}

			a.audio.BeginScrub()

			return true, nil
		},
		DragMove: func(_ context.Context, dx, _ float64) error {
			dragX += dx
			if f, ok := fracAt(dragX); ok {
				a.audio.ScrubTo(f)
			}

			page.WantFrameAt(time.Now())

			return nil
		},
		DragEnd: func(context.Context) error {
			a.audio.EndScrub()
			page.WantFrameAt(time.Now())

			return nil
		},
	}
}

// mediaHandlers joins the audio and video pointer handlers into one set. A
// press or drag that starts on the audio bar belongs to it until the drag ends.
func (a *App) mediaHandlers(page *ownframe.Page) ownframe.Handlers {
	au, vi := a.audioHandlers(page), a.videoHandlers(page)
	audioDrag := false

	return ownframe.Handlers{
		Press: func(ctx context.Context, box ownframe.Box, x, y float64) (bool, error) {
			if ok, err := au.Press(ctx, box, x, y); ok || err != nil {
				return ok, err
			}

			return vi.Press(ctx, box, x, y)
		},
		DragStart: func(ctx context.Context, box ownframe.Box) (bool, error) {
			if ok, err := au.DragStart(ctx, box); ok || err != nil {
				audioDrag = ok

				return ok, err
			}

			audioDrag = false

			return vi.DragStart(ctx, box)
		},
		DragMove: func(ctx context.Context, dx, dy float64) error {
			if audioDrag {
				return au.DragMove(ctx, dx, dy)
			}

			return vi.DragMove(ctx, dx, dy)
		},
		DragEnd: func(ctx context.Context) error {
			if audioDrag {
				audioDrag = false

				return au.DragEnd(ctx)
			}

			return vi.DragEnd(ctx)
		},
	}
}
