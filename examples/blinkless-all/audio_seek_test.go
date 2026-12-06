package main

import (
	"context"
	"strings"
	"testing"
	"time"
)

// seekRig is an audio rig whose page also has the pointer handlers the window
// installs.
func seekRig(t *testing.T) *audioRig {
	t.Helper()

	r := newAudioRig(t, audioOK)
	r.page.AddHandlers(r.app.mediaHandlers(r.page))

	return r
}

func TestAudioSeekBarJumpsToThePointer(t *testing.T) {
	r := seekRig(t)
	voice := r.start()

	b, ok := videoTrack(r.page, audioSeekID)
	if !ok {
		t.Fatal("the page has no progress track")
	}

	for _, frac := range []float64{0.5, 0.2, 0.9} {
		if err := r.page.Edit().Press(context.Background(), b.X+b.W*frac, b.Y+b.H/2); err != nil {
			t.Fatal(err)
		}

		if err := r.page.Edit().Release(context.Background()); err != nil {
			t.Fatal(err)
		}

		r.tick()

		want := time.Duration(frac * float64(fakeAudioLength))
		if got := voice.Position(); got < want-time.Second || got > want+time.Second {
			t.Errorf("press at %.0f%% put the sound at %v, want about %v", frac*100, got, want)
		}

		if px := r.barPx(); !audioNear(px, frac*audioBarW) && (px < frac*audioBarW-2 || px > frac*audioBarW+2) {
			t.Errorf("press at %.0f%% drew the bar %.1f px wide, want %.1f", frac*100, px, frac*audioBarW)
		}
	}

	if !voice.Playing() {
		t.Error("a seek paused the sound")
	}
}

// scrub drags the bar through fracs and checks that, until the pointer lets
// go, the bar and the time follow the pointer while the voice stays put.
func scrub(t *testing.T, r *audioRig, voice *fakeAudioVoice, fracs []float64) {
	t.Helper()

	b, _ := videoTrack(r.page, audioSeekID)
	y := b.Y + b.H/2
	ctx := context.Background()
	claimed, err := r.page.Testing().BeginDrag(ctx, b.X+b.W*0.1, y)
	if err != nil || !claimed {
		t.Fatalf("the progress bar did not claim the drag: %v %v", claimed, err)
	}

	// The press that starts a drag jumps to its point, like any click.
	before := voice.Position()

	if voice.Playing() {
		t.Error("the voice kept playing while the bar was dragged")
	}

	for _, f := range fracs {
		if err = r.page.Testing().MoveDrag(ctx, b.X+b.W*f, y); err != nil {
			t.Fatal(err)
		}

		r.tick()

		if px := r.barPx(); px < f*audioBarW-2 || px > f*audioBarW+2 {
			t.Errorf("dragging to %.0f%%: the bar is %.1f px wide, want %.1f", f*100, px, f*audioBarW)
		}

		want := audioClock(time.Duration(f * float64(fakeAudioLength)))
		if got := boxText(t, r.page, audioTimeID); !strings.HasPrefix(got, want) {
			t.Errorf("dragging to %.0f%%: the time reads %q, want it to start with %s", f*100, got, want)
		}

		if got := voice.Position(); got != before {
			t.Errorf("the voice moved to %v during the drag, want it held at %v", got, before)
		}
	}

	if err = r.page.Testing().EndDrag(ctx); err != nil {
		t.Fatal(err)
	}

	r.tick()

	last := fracs[len(fracs)-1]
	want := time.Duration(last * float64(fakeAudioLength))

	if got := voice.Position(); got < want-time.Second || got > want+time.Second {
		t.Errorf("after the drag the sound is at %v, want about %v", got, want)
	}
}

func TestAudioSeekBarScrubsSmoothlyWhilePaused(t *testing.T) {
	r := seekRig(t)
	voice := r.start()
	r.click(audioPlayID) // pause

	scrub(t, r, voice, []float64{0.3, 0.45, 0.6})

	if voice.Playing() {
		t.Error("scrubbing a paused clip started it")
	}
}

func TestAudioSeekBarScrubResumesAPlayingClip(t *testing.T) {
	r := seekRig(t)
	voice := r.start()

	scrub(t, r, voice, []float64{0.2, 0.5, 0.8})

	if !voice.Playing() {
		t.Error("the clip did not go on playing after the drag")
	}
}

func TestAudioScrubSeeksTheVoiceOnce(t *testing.T) {
	r := seekRig(t)
	voice := r.start()

	var seeks int

	// Count the moves of the voice by watching its position change: the fake
	// stores each Seek, so a drag of ten moves must leave it where it was
	// until the end.
	b, _ := videoTrack(r.page, audioSeekID)
	y := b.Y + b.H/2
	ctx := context.Background()

	if claimed, err := r.page.Testing().BeginDrag(ctx, b.X+b.W*0.1, y); err != nil || !claimed {
		t.Fatalf("no drag: %v %v", claimed, err)
	}

	start := voice.Position()

	for i := 1; i <= 10; i++ {
		if err := r.page.Testing().MoveDrag(ctx, b.X+b.W*float64(i)/12, y); err != nil {
			t.Fatal(err)
		}

		if voice.Position() != start {
			seeks++
		}
	}

	if seeks != 0 {
		t.Errorf("the voice was moved %d times during the drag, want 0", seeks)
	}

	if err := r.page.Testing().EndDrag(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestAudioSeekBeforePlayDoesNothing(t *testing.T) {
	r := seekRig(t)

	b, ok := videoTrack(r.page, audioSeekID)
	if !ok {
		t.Fatal("the page has no progress track")
	}

	if err := r.page.Edit().Press(context.Background(), b.X+b.W/2, b.Y+b.H/2); err != nil {
		t.Fatal(err)
	}

	if st := r.app.audio.State(); st.Phase != audioIdle || st.Pos != 0 {
		t.Errorf("a press before Play changed the player: %+v", st)
	}
}

// TestBarGoingBackRepaintsWhatItLeaves is the picture a user sees: dragged back
// from 80% to 30%, the bar must mark the stretch it gave up as changed, or the
// window keeps the old blue there.
func TestBarGoingBackRepaintsWhatItLeaves(t *testing.T) {
	r := newAudioRig(t, audioOK)
	voice := r.start()

	voice.at(80 * time.Second)
	r.tick()
	r.page.Probe().TakeDirty()

	voice.at(30 * time.Second)
	r.tick()

	rect, ok := r.page.Probe().TakeDirty()
	if !ok || rect.Empty() {
		t.Fatal("moving the bar back marked nothing as changed")
	}

	b, _ := videoTrack(r.page, audioSeekID)
	lo, hi := b.X+0.3*b.W, b.X+0.8*b.W

	if float64(rect.Min.X) > lo+2 || float64(rect.Max.X) < hi-2 {
		t.Errorf("changed area x %d..%d does not cover the left-behind stretch %.0f..%.0f", rect.Min.X, rect.Max.X, lo, hi)
	}
}
