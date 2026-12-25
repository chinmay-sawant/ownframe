package window

import (
	"image"
	"testing"
)

// A page kept on the direct path must still idle once it draws the same
// picture, and stop idling on the next change.
func TestDirectSurfaceIdlesWhenNothingChanged(t *testing.T) {
	screen := &dirtyScreen{fakeScreen: &fakeScreen{width: 100, height: 100}, display: partialDisplay(100, 100), gen: 1}
	s := newDirtyShell(screen)
	dst := partialBuf(100, 100)
	draw := func() bool {
		s.paintFrame(dst, surfaceFrame{mode: surfaceDirect})
		return s.idleCleanFrame()
	}

	draw()
	if !draw() {
		t.Fatal("an unchanged direct frame must read clean")
	}

	screen.ok, screen.rects = true, []image.Rectangle{image.Rect(10, 10, 30, 30)}
	if draw() {
		t.Fatal("damage must read dirty")
	}

	screen.ok, screen.rects = false, nil
	if !draw() {
		t.Fatal("the frame after the damage must read clean")
	}

	s.scrollY = 5
	if draw() {
		t.Fatal("a scroll must read dirty")
	}
}
