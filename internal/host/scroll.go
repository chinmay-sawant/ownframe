package host

// Scroll is one page scroll request. Absolute reports that X and Y are a
// target offset; otherwise they are a delta.
type Scroll struct {
	X, Y     int
	Absolute bool
}

// ScrollRequester is a screen that wants the window to move its scroll
// offset.
type ScrollRequester interface {
	// TakeScroll returns the pending request and clears it. Reported is
	// false when the page has none.
	TakeScroll() (Scroll, bool)
}

// ScrollViewportObserver consumes logical viewport geometry after host zoom.
// It supplies the scroll space used by engine sticky paint and hit placement.
type ScrollViewportObserver interface {
	SetScrollViewport(x, y, width, height float64)
}

// ScrollGate is a screen that can refuse page scrolling.
// The window still pans a screen that does not implement it.
type ScrollGate interface {
	AllowScroll() bool
}

// ScrollbarMode controls whether the window paints and handles page thumbs.
type ScrollbarMode uint8

const (
	// ScrollbarAuto shows thumbs except on Android and iOS.
	ScrollbarAuto ScrollbarMode = iota
	// ScrollbarVisible shows thumbs on every platform.
	ScrollbarVisible
	// ScrollbarHidden hides thumbs on every platform.
	ScrollbarHidden
)

// ScrollbarModeProvider optionally sets a screen's scrollbar mode.
type ScrollbarModeProvider interface {
	ScrollbarMode() ScrollbarMode
}

// ScrollObserver is a screen that follows the window scroll offset. The
// window owns the offset; it reports every change here so a virtualized
// page can slice its rows before the next draw. Windowing pages opt into
// a redraw on each scroll change; other pages scroll by blitting.
type ScrollObserver interface {
	SetScrollOffset(x, y int)
	ScrollOffset() (int, int)
	Windowing() bool
}

// ScrollWindowStepper lets a screen reuse an unchanged overscan window.
type ScrollWindowStepper interface {
	StepScrollWindow() bool
}

// TouchScrollConfig lets a page tune finger-following and inertial scroll.
type TouchScrollConfig interface {
	TouchScrollSensitivity() float64
	TouchScrollDeceleration() float64
}

// ViewportPinner is a screen whose top layers stay at the viewport while
// the page scrolls. The window draws operations whose z-index is at least
// ViewportPinZ() at the offset the display was built with, so a pinned bar
// needs no redraw on scroll.
type ViewportPinner interface {
	ViewportPinZ() int
}

// ViewLock is a screen that fills the window.
// The window scales it to the screen. It does not scroll or pinch-zoom.
type ViewLock interface {
	ViewLocked() bool
}

// ViewportSizer accepts the available layout size independently of native
// window size limits. Responsive documents use it when a dock or DPI change
// leaves less space than the configured desktop minimum.
type ViewportSizer interface {
	SetViewport(width, height int)
}
