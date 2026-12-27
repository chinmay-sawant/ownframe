package window

import (
	"github.com/chinmay-sawant/ownframe/internal/host"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"runtime"
	"time"
)

const (
	scrollbarThickness            = 8
	scrollbarMinThumb             = 24
	scrollbarThumbMidpointDivisor = 2
)

const scrollThumbHex = 0xbdbdbdff

var scrollThumb = devRGBA(scrollThumbHex)

func (s *shell) canvasSize() (int, int) {
	if s.display != nil {
		return s.display.Width, s.display.Height
	}

	if s.img != nil {
		b := s.img.Bounds()

		return b.Dx(), b.Dy()
	}

	if s.srcImg != nil {
		b := s.srcImg.Bounds()

		return b.Dx(), b.Dy()
	}

	return s.app.Size()
}

// scrollbarVisible reports whether content overflows the viewport.
func scrollbarVisible(content, viewport int) bool {
	return content > viewport && viewport > 0
}

// drawScrollbars overlays the scrollbars a page larger than the window needs
// (and any reserved scrollbar-gutter strips). When scrollbar-color is auto,
// only the thumb is painted so the page background stays visible.
func (s *shell) drawScrollbars(dst *ebiten.Image) {
	if !s.scrollbarsEnabled() {
		return
	}

	style := s.scrollbarStyle()
	if style.width <= 0 {
		return
	}

	contentW, contentH := s.contentSize()
	viewW, viewH := s.viewSize()
	thick := float32(style.width)
	vTop := s.verticalScrollbarTop(viewH)
	vTrack := viewH - vTop
	vVisible := scrollbarVisible(contentH, viewH)
	hVisible := scrollbarVisible(contentW, viewW)

	if style.gutterStable {
		gutterCol := style.trackColor
		if !style.hasTrack {
			gutterCol = devRGBA(scrollGutterDefaultHex)
		}

		if !vVisible {
			rx := float32(viewW) - thick
			vector.FillRect(dst, rx, float32(vTop), thick, float32(vTrack), gutterCol, false)
			s.frameNote(frameRect(float64(rx), float64(vTop), float64(thick), float64(vTrack)))
		}

		if style.gutterBoth {
			vector.FillRect(dst, 0, float32(vTop), thick, float32(vTrack), gutterCol, false)
			s.frameNote(frameRect(0, float64(vTop), float64(thick), float64(vTrack)))
		}
	}

	if vVisible {
		x := float32(viewW) - thick
		if style.hasTrack {
			vector.FillRect(dst, x, float32(vTop), thick, float32(vTrack), style.trackColor, false)
			s.frameNote(frameRect(float64(x), float64(vTop), float64(thick), float64(vTrack)))
		}

		pos, length := scrollbarThumb(vTrack, contentH, viewH, s.scrollY)
		thumbY := float32(vTop) + pos
		vector.FillRect(dst, x, thumbY, thick, length, style.thumbColor, false)
		s.frameNote(frameRect(float64(x), float64(thumbY), float64(thick), float64(length)))
	}

	if hVisible {
		y := float32(viewH) - thick
		if style.hasTrack {
			vector.FillRect(dst, 0, y, float32(viewW), thick, style.trackColor, false)
			s.frameNote(frameRect(0, float64(y), float64(viewW), float64(thick)))
		}

		pos, length := scrollbarThumb(viewW, contentW, viewW, s.scrollX)
		vector.FillRect(dst, pos, y, length, thick, style.thumbColor, false)
		s.frameNote(frameRect(float64(pos), float64(y), float64(length), float64(thick)))
	}
}

func (s *shell) dragScrollbar(x, y int) {
	s.smoothScroll.cancel()
	contentW, contentH := s.contentSize()
	viewW, viewH := s.viewSize()

	switch s.dragAxis {
	case dragVertical:
		vTop := s.verticalScrollbarTop(viewH)
		vTrack := viewH - vTop
		pos := float64(y-vTop) - s.dragGrab
		s.scrollY = clampAxis(scrollbarOffset(pos, vTrack, contentH, viewH), contentH-viewH)
	case dragHorizontal:
		pos := float64(x) - s.dragGrab
		s.scrollX = clampAxis(scrollbarOffset(pos, viewW, contentW, viewW), contentW-viewW)
	}
}

const (
	dragNone = iota
	dragVertical
	dragHorizontal
)

// pointerScrollbar handles presses and drags on a scrollbar thumb. It reports
// whether the event was consumed, so content clicks are skipped.
func (s *shell) pointerScrollbar(x, y int, down, pressed bool) bool {
	if !s.scrollbarsEnabled() {
		s.dragAxis = dragNone
		return false
	}

	if !down || s.dragAxis == dragNone {
		if axis, grab, ok := s.scrollbarGrab(x, y); ok {
			s.applyThumbCursor(axis)

			if pressed {
				s.dragAxis = axis
				s.dragGrab = grab

				return true
			}
		} else if pressed {
			if axis, grab, ok := s.scrollbarTrackPress(x, y); ok {
				s.applyThumbCursor(axis)
				s.dragAxis = axis
				s.dragGrab = grab
				s.dragScrollbar(x, y)

				return true
			}
		}
	}

	if !down {
		s.dragAxis = dragNone

		return false
	}

	if s.dragAxis == dragNone {
		return false
	}

	s.dragScrollbar(x, y)

	return true
}

// scrollbarGrab reports the drag axis and the cursor offset inside the thumb
// when the point sits on a scrollbar thumb. The columns end at the viewport
// edge: with the DevTools dock open, the dock and its X key are not scrollbar.
func (s *shell) scrollbarGrab(x, y int) (int, float64, bool) {
	if !s.scrollbarsEnabled() {
		return dragNone, 0, false
	}

	thick := s.scrollbarStyle().width
	if thick <= 0 {
		return dragNone, 0, false
	}

	contentW, contentH := s.contentSize()
	viewW, viewH := s.viewSize()
	vTop := s.verticalScrollbarTop(viewH)
	vTrack := viewH - vTop

	if scrollbarVisible(contentH, viewH) && x >= viewW-thick && x < viewW && y >= vTop && y < viewH {
		pos, length := scrollbarThumb(vTrack, contentH, viewH, s.scrollY)
		thumbY := float64(vTop) + float64(pos)
		if float64(y) >= thumbY && float64(y) <= thumbY+float64(length) {
			return dragVertical, float64(y) - thumbY, true
		}
	}

	if scrollbarVisible(contentW, viewW) && y >= viewH-thick && y < viewH {
		pos, length := scrollbarThumb(viewW, contentW, viewW, s.scrollX)
		if float64(x) >= float64(pos) && float64(x) <= float64(pos+length) {
			return dragHorizontal, float64(x) - float64(pos), true
		}
	}

	return dragNone, 0, false
}

// scrollbarTrackPress reports when a press lands on a scrollbar track outside
// the thumb, returning a centered grab offset so the thumb jumps to the pointer
// and immediately drags.
func (s *shell) scrollbarTrackPress(x, y int) (int, float64, bool) {
	if !s.scrollbarsEnabled() {
		return dragNone, 0, false
	}

	thick := s.scrollbarStyle().width
	if thick <= 0 {
		return dragNone, 0, false
	}

	contentW, contentH := s.contentSize()
	viewW, viewH := s.viewSize()
	vTop := s.verticalScrollbarTop(viewH)
	vTrack := viewH - vTop

	if scrollbarVisible(contentH, viewH) && x >= viewW-thick && x < viewW && y >= vTop && y < viewH {
		_, length := scrollbarThumb(vTrack, contentH, viewH, s.scrollY)
		return dragVertical, float64(length) / scrollbarThumbMidpointDivisor, true
	}

	if scrollbarVisible(contentW, viewW) && y >= viewH-thick && y < viewH && x >= 0 && x < viewW {
		_, length := scrollbarThumb(viewW, contentW, viewW, s.scrollX)
		return dragHorizontal, float64(length) / scrollbarThumbMidpointDivisor, true
	}

	return dragNone, 0, false
}

// verticalScrollbarTop returns the top Y inset of the vertical scrollbar track,
// honoring CSS scroll-padding-top so a fixed top header is not overlapped by
// the scrollbar thumb or track.
func (s *shell) verticalScrollbarTop(viewH int) int {
	top, _, _, _ := resolveScrollPadding(s.boxes())
	inset := int(top)
	if inset <= 0 {
		return 0
	}
	if maxInset := viewH - scrollbarMinThumb; inset > maxInset {
		if maxInset < 0 {
			return 0
		}
		return maxInset
	}
	return inset
}

func (s *shell) scrollbarsEnabled() bool {
	if s.stretched() || !s.allowPageScroll() {
		return false
	}

	mode := host.ScrollbarAuto
	if provider, ok := s.app.(host.ScrollbarModeProvider); ok {
		mode = provider.ScrollbarMode()
	}

	return scrollbarModeEnabled(mode, runtime.GOOS)
}

func scrollbarModeEnabled(mode host.ScrollbarMode, goos string) bool {
	switch mode {
	case host.ScrollbarVisible:
		return true
	case host.ScrollbarHidden:
		return false
	default:
		return goos != "android" && goos != "ios"
	}
}

// scrollbarThumb returns the thumb position and length along a track.
func scrollbarThumb(track, content, viewport, offset int) (float32, float32) {
	length := float32(track) * float32(viewport) / float32(content)
	if length < scrollbarMinThumb {
		length = scrollbarMinThumb
	}

	if length > float32(track) {
		length = float32(track)
	}

	maxOffset := content - viewport
	pos := float32(0)

	if maxOffset > 0 && float32(track) > length {
		pos = (float32(track) - length) * float32(offset) / float32(maxOffset)
	}

	return pos, length
}

// scrollbarOffset maps a thumb position back to a scroll offset.
func scrollbarOffset(pos float64, track, content, viewport int) int {
	_, length := scrollbarThumb(track, content, viewport, 0)
	span := float64(track) - float64(length)
	maxOffset := content - viewport

	if maxOffset <= 0 || span <= 0 {
		return 0
	}

	if pos < 0 {
		pos = 0
	}

	if pos > span {
		pos = span
	}

	return int(pos * float64(maxOffset) / span)
}

// pullScroll clamps the scroll offset to the content the latest relayout
// produced, so a page that got shorter cannot show empty space below it.
func (s *shell) pullScroll() {
	if !s.allowPageScroll() {
		s.scrollX, s.scrollY = 0, 0
		return
	}
	if s.stretched() {
		return
	}

	contentW, contentH := s.contentSize()
	viewW, viewH := s.viewSize()
	s.scrollX, s.scrollY = clampScroll(s.scrollX, s.scrollY, contentW, contentH, viewW, viewH)
}

func (s *shell) allowPageScroll() bool {
	if s.viewLocked() {
		return false
	}
	gate, ok := s.app.(host.ScrollGate)

	if !ok {
		return true
	}

	return gate.AllowScroll()
}

// applyScrollRequest consumes a page scroll request and moves the offset.
// The shell keeps ownership of the offset; the request is clamped to the
// content and cleared either way.
func (s *shell) applyScrollRequest() {
	requester, ok := s.app.(host.ScrollRequester)
	if !ok {
		return
	}

	req, ok := requester.TakeScroll()
	if !ok {
		return
	}
	if !s.allowPageScroll() {
		s.scrollX, s.scrollY = 0, 0
		return
	}

	contentW, contentH := s.contentSize()
	viewW, viewH := s.viewSize()
	var targetX, targetY int
	if req.Absolute {
		targetX, targetY = clampScroll(req.X, req.Y, contentW, contentH, viewW, viewH)
	} else {
		targetX, targetY = clampScroll(
			s.scrollX+req.X, s.scrollY+req.Y, contentW, contentH, viewW, viewH,
		)
	}

	boxes := s.boxes()
	targetX, targetY = resolveScrollSnap(boxes, s.scrollX, s.scrollY, targetX, targetY, viewW, viewH, contentW, contentH)

	if isSmoothScroll(boxes) {
		s.smoothScroll.start(s.scrollX, s.scrollY, targetX, targetY, time.Now())
		return
	}

	s.smoothScroll.cancel()
	s.scrollX, s.scrollY = targetX, targetY
}

// syncScrollWindow reports offset changes to a virtualized page. The shell
// keeps owning the offset; the page slices its rows and redraws only when
// it opted into windowing. Every other page scrolls by blitting, as before.
func (s *shell) syncScrollWindow() error {
	s.syncStickyViewport()
	observer, ok := s.app.(host.ScrollObserver)
	if !ok {
		return nil
	}

	x, y := observer.ScrollOffset()
	if x == s.scrollX && y == s.scrollY {
		return nil
	}

	observer.SetScrollOffset(s.scrollX, s.scrollY)
	if !observer.Windowing() {
		return nil
	}

	if stepper, ok := s.app.(host.ScrollWindowStepper); ok && !stepper.StepScrollWindow() {
		return nil
	}

	if err := s.app.Redraw(s.ctx); err != nil {
		return err
	}
	if s.app.Display() != nil {
		return s.syncImage()
	}
	return nil
}
