package dirty

import (
	"image"
	"testing"
)

func TestTrackerReset(t *testing.T) {
	var d Tracker
	d.Note("a", image.Rect(0, 0, 1, 1))
	d.Reset()
	if !d.Prev("a").Empty() {
		t.Fatal("Reset kept last")
	}
}
