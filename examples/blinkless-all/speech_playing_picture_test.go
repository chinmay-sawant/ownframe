package main

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/chinmay-sawant/ownframe"
)

// TestSpeechPlayingPicture draws one example as it looks while it plays: the
// box outlined and the playhead drawn. Set OWNFRAME_SPEECH_PLAYING_PNG to a file
// name to keep the picture and look at it.
func TestSpeechPlayingPicture(t *testing.T) {
	out := os.Getenv("OWNFRAME_SPEECH_PLAYING_PNG")
	if out == "" {
		t.Skip("set OWNFRAME_SPEECH_PLAYING_PNG to write the picture")
	}

	ctx := context.Background()
	sp := newSpeechSession(speechRealEnv())
	cases := speechCases()["pause"]

	m, err := speechLayout(ctx, cases)
	if err != nil {
		t.Fatal(err)
	}

	doc := speechStatusHTML(cases[0].ID, sp) + speechCaseHTML(cases[1], m, sp) + speechCaseHTML(cases[2], m, sp)
	doc = strings.Replace(doc, `id="sp-pause-1-case" class="sp-case"`, `id="sp-pause-1-case" class="sp-case sp-on"`, 1)
	doc = strings.Replace(doc, `id="sp-pause-1-head" class="sp-head"`, `id="sp-pause-1-head" class="sp-head sp-head-on"`, 1)

	page, err := ownframe.New(ownframe.Config{HTML: navHeadCSS + speechViewCSS + doc, Width: 720, Height: 330})
	if err != nil {
		t.Fatal(err)
	}

	if err = page.Redraw(ctx); err != nil {
		t.Fatal(err)
	}

	// Move the playhead a little way along, as the tick does.
	d := page.Probe().Display()
	for _, b := range page.Boxes() {
		if b.ID == "sp-pause-1-head" {
			if op := ownframe.Fill(d, b, speechHeadColor); op != nil {
				op.X += 90 * d.PointsPerPixel
			}
		}
	}

	if err = os.WriteFile(out, page.Probe().PNGWithContext(ctx), 0o600); err != nil { //nolint:gosec // dev-only dump to a path the developer names
		t.Fatal(err)
	}
}
