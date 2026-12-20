package window

import (
	"image"
	"testing"

	"github.com/chinmay-sawant/ownframe/internal/host"
	"github.com/hajimehoshi/ebiten/v2"
)

// pictureScreen is a cursorScreen with a scripted cursor picture.
type pictureScreen struct {
	*cursorScreen
	bm host.CursorBitmap
	ok bool
}

func (f *pictureScreen) CursorImage() (host.CursorBitmap, bool) { return f.bm, f.ok }

func TestCursorImageFallbackKeepsKeywordShape(t *testing.T) {
	t.Parallel()

	app := &pictureScreen{cursorScreen: &cursorScreen{fakeScreen: &fakeScreen{}, shape: host.ShapePointer}}
	var shapes []ebiten.CursorShapeType
	var modes []ebiten.CursorModeType
	s := &shell{
		app:           app,
		setCursor:     func(c ebiten.CursorShapeType) { shapes = append(shapes, c) },
		setCursorMode: func(m ebiten.CursorModeType) { modes = append(modes, m) },
	}

	s.applyCursorAt(5, 5)

	if len(shapes) != 1 || shapes[0] != ebiten.CursorShapePointer {
		t.Fatalf("shapes = %v, want [pointer]", shapes)
	}
	if len(modes) != 0 || s.cursorPic.active {
		t.Fatalf("no picture must leave the OS cursor alone: modes=%v active=%v", modes, s.cursorPic.active)
	}
}

func TestCursorImageHidesAndRestoresOSCursor(t *testing.T) {
	t.Parallel()

	app := &pictureScreen{cursorScreen: &cursorScreen{fakeScreen: &fakeScreen{}, shape: host.ShapeText}}
	var modes []ebiten.CursorModeType
	s := &shell{
		app:           app,
		setCursor:     func(ebiten.CursorShapeType) {},
		setCursorMode: func(m ebiten.CursorModeType) { modes = append(modes, m) },
	}

	// Mark a picture active without a texture: the mode switch is what is
	// under test, and an Ebiten texture needs a running game.
	app.bm, app.ok = host.CursorBitmap{Image: image.NewNRGBA(image.Rect(0, 0, 4, 4))}, true
	s.cursorPic.active = true
	s.hideOSCursor(true)

	app.ok = false
	s.applyCursorAt(5, 5)

	want := []ebiten.CursorModeType{ebiten.CursorModeHidden, ebiten.CursorModeVisible}
	if len(modes) != 2 || modes[0] != want[0] || modes[1] != want[1] || s.cursorPic.active {
		t.Fatalf("modes = %v active=%v, want %v and inactive", modes, s.cursorPic.active, want)
	}
}
