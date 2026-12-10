package ownframe_test

import (
	"context"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

// The engine cannot relayout an element inside an out-of-flow box. The spring
// must report that, stop retrying, and let the page go idle.
func TestSpringWidthInsideAnAbsoluteBoxIsReportedNotRetried(t *testing.T) {
	const html = `<html><body style="margin:0"><div style="position:absolute;left:10px;top:10px;display:flex"><div id="bar" style="width:100px;height:30px;background:#2563eb"></div></div></body></html>`
	p, err := ownframe.New(ownframe.Config{HTML: html, Width: 320, Height: 220})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}
	s := ownframe.NewSprings(p, ownframe.SpringFromDuration(120*time.Millisecond, 0))
	if !s.WidthTo("bar", 50) {
		t.Fatal("WidthTo did not find the bar")
	}
	tickUntilIdle(t, p, s)
	if s.Err() == nil {
		t.Fatal("the refused relayout was not reported")
	}
	if err := p.Testing().Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s.Active() {
		t.Fatal("springs kept asking for frames after the engine refused the width")
	}
	s.WidthTo("bar", 0)
	if s.Err() != nil {
		t.Fatalf("a new target should clear the error, got %v", s.Err())
	}
}
