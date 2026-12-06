package main

import (
	"context"
	"testing"
)

// speechMaxPixels is the largest picture the software painter makes
// (internal/bitmap maxPixels). A tab taller than this paints no PNG at all, so
// the Play buttons and the listening text must fit under it.
const speechMaxPixels = 16 * 1024 * 1024

func TestSpeechTabFitsThePainter(t *testing.T) {
	app := newTestApp(t)

	page, err := app.NewPage(context.Background(), "speech", 1000, 800)
	if err != nil {
		t.Fatal(err)
	}

	d := page.Probe().Display()
	if d == nil {
		t.Fatal("the speech tab fell back to a bitmap")
	}

	if d.Width*d.Height > speechMaxPixels {
		t.Errorf("the speech tab is %dx%d px, %d over the %d pixel limit of the software painter; shorten the text of speech_listen.go",
			d.Width, d.Height, d.Width*d.Height-speechMaxPixels, speechMaxPixels)
	}
}
