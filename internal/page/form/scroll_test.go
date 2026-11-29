package form

import "testing"

func TestFollowCaretScrollsOnlyAsFarAsNeeded(t *testing.T) {
	view := rect{left: 10, top: 10, right: 110, bottom: 90}
	content := rect{left: 10, top: 10, right: 110, bottom: 200}

	// Caret inside the view: no scroll.
	got := FollowCaret(Scroll{}, view, rect{left: 20, top: 20, right: 21, bottom: 35}, content)
	if got != (Scroll{}) {
		t.Fatalf("caret in view scrolled to %+v", got)
	}

	// Caret below the view: scroll so its bottom meets the view bottom, no more.
	got = FollowCaret(Scroll{}, view, rect{left: 20, top: 150, right: 21, bottom: 165}, content)
	if got.Y != 165-90 || got.X != 0 {
		t.Fatalf("caret below view gave %+v, want Y=75", got)
	}

	// Scrolled down, caret moves back up above the view: scroll up to meet it.
	got = FollowCaret(Scroll{Y: 100}, view, rect{left: 20, top: 40, right: 21, bottom: 55}, content)
	if got.Y != 30 {
		t.Fatalf("caret above view gave %+v, want Y=30", got)
	}

	// Caret to the right of the view: scroll sideways.
	wide := rect{left: 10, top: 10, right: 400, bottom: 40}
	got = FollowCaret(Scroll{}, rect{left: 10, top: 10, right: 110, bottom: 40}, rect{left: 300, top: 15, right: 301, bottom: 30}, wide)
	if got.X != 301-110 {
		t.Fatalf("caret right of view gave %+v, want X=191", got)
	}
}

func TestFollowCaretNeverScrollsPastContent(t *testing.T) {
	view := rect{left: 10, top: 10, right: 110, bottom: 90}
	short := rect{left: 10, top: 10, right: 60, bottom: 40}

	// A stale offset on content that now fits is dropped.
	got := FollowCaret(Scroll{X: 50, Y: 120}, view, rect{left: 30, top: 15, right: 31, bottom: 30}, short)
	if got != (Scroll{}) {
		t.Fatalf("stale offset kept for content that fits: %+v", got)
	}

	// The offset never goes negative.
	got = FollowCaret(Scroll{}, view, rect{left: 0, top: 0, right: 1, bottom: 5}, short)
	if got.X < 0 || got.Y < 0 {
		t.Fatalf("negative offset %+v", got)
	}
}
