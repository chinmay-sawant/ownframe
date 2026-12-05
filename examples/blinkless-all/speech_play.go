package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

// This file shows a playback on the page. While a clip plays, the box of its
// example is outlined, a red playhead sweeps across it, and the status line of
// its row says which voice is speaking and which words it was given. The page
// tick (speechTick) does it on the window's own thread, once per frame.
//
//   - The status line and the outline change only when the phase changes, with
//     PatchElement: a text edit and a class edit that keep every box the size it was.
//   - The playhead is a fill operation found with ownframe.Fill and moved in
//     place every frame, with no layout.

const (
	speechFrame      = 33 * time.Millisecond // about 30 frames a second while a clip plays
	speechHeadHome   = 109                   // CSS px of the time ruler's start in a case: padding, border and label
	speechHeadMaxPx  = speechTimelineW       // the playhead stops at the end of the track
	speechTitleChars = 44
	speechSaidChars  = 44

	speechOnClass     = "sp-on"
	speechHeadOnClass = "sp-head-on"
)

//nolint:gochecknoglobals // read-only colour of the playhead, as the stylesheet writes it (#e11d48)
var speechHeadColor = [3]float64{225.0 / 255, 29.0 / 255, 72.0 / 255}

// speechShort cuts s to n characters, with an ellipsis when it is cut.
func speechShort(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}

	return string(r[:n-1]) + "…"
}

// speechMessage is what the status line says about a playback.
func speechMessage(st speechState, status string) string {
	title := speechShort(st.Target.Title, speechTitleChars)

	switch st.Phase {
	case phasePreparing:
		return "Preparing the voice for " + title + " …"
	case phasePlaying:
		msg := "Playing: " + title + "."
		if st.Voice != "" {
			msg += " Voice: " + st.Voice + "."
		}

		if st.Said != "" {
			msg += " Saying: “" + speechShort(st.Said, speechSaidChars) + "”."
		}

		return msg + " Stop ends it."
	case phaseDone:
		return "Finished: " + title + ". " + status
	case phaseFailed:
		return "Playback failed: " + st.Err
	}

	return status
}

// speechTicker follows the playback state frame by frame.
type speechTicker struct {
	app  *App
	page *ownframe.Page

	gen   int
	phase speechPhase
	lit   speechTarget // the target whose box is outlined and whose playhead shows
	shown bool         // the playhead of lit is visible

	d            *ownframe.Display
	head         *ownframe.DisplayOp
	homeX, homeW float64 // the playhead operation's x and width at rest, in display units
	headID       string
}

// speechTick is the page tick of the Speech and aural tab.
func (a *App) speechTick(page *ownframe.Page) func(context.Context) error {
	t := &speechTicker{app: a, page: page}

	return t.tick
}

func (t *speechTicker) tick(ctx context.Context) error {
	st := t.app.speech.State()

	if st.Gen != t.gen || st.Phase != t.phase {
		t.transition(ctx, st)
		t.gen, t.phase = st.Gen, st.Phase
	}

	active := st.Phase == phasePreparing || st.Phase == phasePlaying
	if active {
		t.page.WantFrameAt(time.Now().Add(speechFrame))
	}

	if st.Phase == phasePlaying && t.shown {
		t.moveHead(st)
	}

	return nil
}

// patchClass adds or removes a class of an element, ignoring an element the
// open tab does not have.
func (t *speechTicker) patchClass(ctx context.Context, id string, class string, add bool) {
	edit := ownframe.ElementEdit{RemoveClass: class}
	if add {
		edit = ownframe.ElementEdit{AddClass: class}
	}

	_ = t.page.PatchElement(ctx, id, edit)
}

// transition follows a change of playback: it puts out the box that was
// outlined, lights the new one, and rewrites the status line.
func (t *speechTicker) transition(ctx context.Context, st speechState) {
	if t.lit.Case != "" && (t.lit.Case != st.Target.Case || st.Phase == phaseDone || st.Phase == phaseFailed || st.Phase == phaseIdle || st.Gen != t.gen) {
		t.patchClass(ctx, t.lit.Case+"-case", speechOnClass, false)
		t.patchClass(ctx, t.lit.Case+"-head", speechHeadOnClass, false)

		t.lit, t.shown = speechTarget{}, false
	}

	if st.Phase == phaseIdle {
		return
	}

	if st.Target.Case != "" && (st.Phase == phasePreparing || st.Phase == phasePlaying) {
		if t.lit.Case == "" {
			t.patchClass(ctx, st.Target.Case+"-case", speechOnClass, true)
			t.lit = st.Target
		}

		if st.Phase == phasePlaying {
			t.patchClass(ctx, st.Target.Case+"-head", speechHeadOnClass, true)
			t.shown, t.d, t.head = true, nil, nil // the display was replaced by the patch
			t.headID = st.Target.Case + "-head"
		}
	}

	if st.Target.Engine != "" {
		t.app.speechSay(ctx, t.page, st.Target.Engine, speechMessage(st, t.app.speech.Status()))
	}
}

// findHead looks for the playhead operation of the open display and remembers
// where it rests.
func (t *speechTicker) findHead() bool {
	d := t.page.Probe().Display()
	if d == nil {
		return false
	}

	if d == t.d && t.head != nil {
		return true
	}

	for _, b := range t.page.Boxes() {
		if b.ID != t.headID {
			continue
		}

		if op := ownframe.Fill(d, b, speechHeadColor); op != nil {
			t.d, t.head, t.homeX, t.homeW = d, op, op.X, op.W

			return true
		}
	}

	return false
}

// moveHead puts the playhead where the sound is: the time since the sound
// started is mapped onto the plan's steps, then onto pixels at the scale of
// the example's views.
func (t *speechTicker) moveHead(st speechState) {
	if !t.findHead() {
		return
	}

	c, _, _, ok := speechCaseByID(st.Target.Case)
	if !ok {
		return
	}

	elapsed := float64(time.Since(st.Started)) / float64(time.Millisecond)
	px := speechPlanMs(st.Segs, elapsed) * c.scale()

	if px > speechHeadMaxPx {
		px = speechHeadMaxPx
	}

	t.head.X = t.homeX + px*t.d.PointsPerPixel
}

// String is for test failures.
func (t *speechTicker) String() string {
	return fmt.Sprintf("gen %d phase %d lit %s shown %v head %s", t.gen, t.phase, strings.TrimSpace(t.lit.Case), t.shown, t.headID)
}
