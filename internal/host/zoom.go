package host

// KeyZoomPolicy reports whether Ctrl+=, Ctrl++, Ctrl+-, and Ctrl+0 may scale
// the page. A screen that does not implement it keeps the default key zoom.
type KeyZoomPolicy interface {
	KeyZoomAllowed() bool
}

// TouchZoomPolicy reports whether a screen accepts two-finger touch zoom.
// Hosts that do not implement it keep the default touch zoom behavior.
type TouchZoomPolicy interface {
	TouchZoomAllowed() bool
}

// WheelZoomPolicy reports whether Ctrl+wheel or Command+wheel may scale the
// page. A screen that does not implement it keeps the default wheel zoom.
type WheelZoomPolicy interface {
	WheelZoomAllowed() bool
}
