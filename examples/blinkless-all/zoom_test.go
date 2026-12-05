package main

import (
	"context"
	"testing"
)

func TestLayoutZoomIsOnForTheDemo(t *testing.T) {
	app := newTestApp(t)

	page, err := app.NewPage(context.Background(), "scroll", 1000, 800)
	if err != nil {
		t.Fatal(err)
	}

	if !page.Window().WheelZoomAllowed() || !page.Window().KeyZoomAllowed() {
		t.Error("the demo must keep the window's layout zoom on")
	}
}
