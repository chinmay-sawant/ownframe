package window

import (
	"image"

	"github.com/chinmay-sawant/ownframe/internal/host"
	"github.com/hajimehoshi/ebiten/v2"
)

// cursorOverlay is the software cursor for a CSS cursor: url(...) picture.
// Ebiten has no custom cursor image API, so the shell hides the OS cursor and
// draws the picture itself, on top of the frame, at the pointer minus the
// hotspot. src is the page's decoded image, which keeps the same value while
// the picture is unchanged, so the texture is rebuilt only when it changes.
type cursorOverlay struct {
	src        image.Image
	tex        *ebiten.Image
	hotX, hotY float64
	active     bool
	hidden     bool
}

// setCursorOverlay applies the page's cursor picture for the hovered box, or
// drops it and restores the OS cursor when there is none. A platform without a
// shapeable cursor does nothing.
func (s *shell) setCursorOverlay(bm host.CursorBitmap, ok bool) {
	if !ok || bm.Image == nil {
		s.dropCursorOverlay()

		return
	}

	o := &s.cursorPic
	if o.src != bm.Image || o.tex == nil {
		if o.tex != nil {
			o.tex.Deallocate()
		}
		o.tex = ebiten.NewImageFromImage(bm.Image)
		o.src = bm.Image
	}

	o.hotX, o.hotY, o.active = bm.HotX, bm.HotY, true
	s.hideOSCursor(true)
}

// dropCursorOverlay stops drawing the picture and shows the OS cursor again.
func (s *shell) dropCursorOverlay() {
	o := &s.cursorPic
	if !o.active && !o.hidden {
		return
	}

	o.active = false
	s.hideOSCursor(false)
}

// hideOSCursor switches the OS cursor on or off only when that changes.
func (s *shell) hideOSCursor(hide bool) {
	if s.cursorPic.hidden == hide {
		return
	}

	s.cursorPic.hidden = hide

	mode := ebiten.CursorModeVisible
	if hide {
		mode = ebiten.CursorModeHidden
	}

	if s.setCursorMode != nil {
		s.setCursorMode(mode)

		return
	}

	ebiten.SetCursorMode(mode)
}

// pageCursorImage asks the page for a cursor picture. It returns early on a
// platform with no cursor and on a page that cannot name one.
func (s *shell) pageCursorImage() (host.CursorBitmap, bool) {
	if !cursorSupported() && s.setCursorMode == nil {
		return host.CursorBitmap{}, false
	}

	picker, ok := s.app.(host.CursorImage)
	if !ok {
		return host.CursorBitmap{}, false
	}

	return picker.CursorImage()
}

// drawCursorOverlay paints the cursor picture over the finished frame. The
// chrome layer is in page pixels and the zoom scales it up, so the picture is
// scaled down by the zoom to keep its device size.
func (s *shell) drawCursorOverlay(screen *ebiten.Image) {
	o := &s.cursorPic
	if !o.active || o.tex == nil || screen == nil {
		return
	}

	x, y := s.rawCursor()
	zoom := s.zoom()
	if zoom <= 0 {
		zoom = 1
	}

	var op ebiten.DrawImageOptions
	op.GeoM.Translate(-o.hotX, -o.hotY)
	op.GeoM.Scale(1/zoom, 1/zoom)
	op.GeoM.Translate(x/zoom, y/zoom)
	if zoom != 1 {
		op.Filter = ebiten.FilterLinear
	}
	screen.DrawImage(o.tex, &op)

	b := o.tex.Bounds()
	s.frameNote(frameRect(x/zoom-o.hotX/zoom, y/zoom-o.hotY/zoom,
		float64(b.Dx())/zoom, float64(b.Dy())/zoom))
}

// rawCursor is the pointer in window pixels below the title bar, unscaled.
func (s *shell) rawCursor() (float64, float64) {
	if x, y, ok := s.nativeCursor.cursor(); ok {
		return float64(x), float64(y - s.titlebarInset())
	}

	x, y := ebiten.CursorPosition()

	return float64(x), float64(y - s.titlebarInset())
}
