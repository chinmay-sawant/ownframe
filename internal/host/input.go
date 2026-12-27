package host

import (
	"context"
	"github.com/chinmay-sawant/blinkless/layout"
	"image"
	"time"
)

// Pointer is the mouse and touch surface of a screen. Window pointer,
// touch, and drag code takes this instead of the full Screen so fakes
// cover four methods instead of the whole page surface.
type Pointer interface {
	Click(ctx context.Context, x, y float64) error
	Hover(ctx context.Context, x, y float64) error
	Press(ctx context.Context, x, y float64) error
	Release(ctx context.Context) error
}

// Keyboard is the typing surface of a screen. Key, text, and submit
// code takes this so fakes skip pointer and clipboard methods.
type Keyboard interface {
	Type(ctx context.Context, text string) error
	KeyDown(ctx context.Context, key string) error
	KeyUp(ctx context.Context, key string) error
	Backspace(ctx context.Context) error
	DeleteWord(ctx context.Context) error
	Submit(ctx context.Context) error
}

// ForwardDeleter is an optional screen surface for forward Delete and
// Ctrl+Delete editing. Screens that do not implement it ignore Delete.
type ForwardDeleter interface {
	Delete(ctx context.Context) error
	DeleteWordForward(ctx context.Context) error
}

// Clipboard is the edit surface around the OS clipboard. Chord and
// menu code takes this; call logic is unchanged, only the asserted
// type narrows.
type Clipboard interface {
	Copy(ctx context.Context) (string, bool, error)
	Cut(ctx context.Context) (string, bool, error)
	Paste(ctx context.Context, text string) error
	SelectAll(ctx context.Context) error
	Undo(ctx context.Context) error
	Redo(ctx context.Context) error
}

// Focuser is a screen that moves focus between its controls. The window
// consumes Tab and Shift+Tab only when the screen implements it.
type Focuser interface {
	FocusNext(ctx context.Context) error
	FocusPrev(ctx context.Context) error
	Focus(ctx context.Context, id string) error
	FocusID() string
}

// KeyClaimer is a screen that keeps a Tab or Escape press for itself. The
// name is the one KeyDown gets. For a claimed Tab the window leaves focus
// where it is. For a claimed Escape it does not blur the field before
// KeyDown, so the handler still sees which field had focus.
type KeyClaimer interface {
	ClaimKey(key string) bool
}

// Hoverer is a screen that reports the element it paints as hovered. The
// window reads it to tell its own cursor hover from one the page set, so a
// page that moves its hover itself keeps it until the pointer moves.
type Hoverer interface {
	HoverID() string
}

// Selector places the caret from a click point. A screen without it keeps
// the old click behavior.
type Selector interface {
	SelectAt(ctx context.Context, x, y float64) error
}

// RangeSelector is the drag surface the window drives while the pointer is
// down: caret, drag, word, and line selection.
type RangeSelector interface {
	Selector
	Drag(ctx context.Context, x, y float64) error
	SelectWordAt(ctx context.Context, x, y float64) error
	SelectLineAt(ctx context.Context, x, y float64) error
}

// PointerDragger can claim a gesture before the window scrolls or clicks.
// Coordinates are CSS pixels. EndDrag also ends a cancelled gesture.
type PointerDragger interface {
	BeginDrag(ctx context.Context, x, y float64) (bool, error)
	MoveDrag(ctx context.Context, x, y float64) error
	EndDrag(ctx context.Context) error
}

// Drop is one file or directory dropped on the window.
type Drop struct {
	Name  string
	Size  int64
	IsDir bool
	// Path is the local desktop path and is empty in a browser. It is a
	// sensitive local path. Copy bytes from Read during the Drop callback;
	// do not keep Path after return. A later Read fails closed.
	Path string
	Read func() ([]byte, error)
}

// Dropper is a screen that accepts dropped files.
type Dropper interface {
	Drop(ctx context.Context, files []Drop) error
}

// LongPresser is a screen that handles a press held in place, such as a
// long press on a touch screen. The window fires LongPress once after a
// press stays within a small slop for the hold delay. A true answer claims
// the press: the rest of the gesture, including the lift, belongs to the
// screen instead of a page scroll or a tap.
type LongPresser interface {
	LongPress(ctx context.Context, x, y float64) (bool, error)
}

// Swiper is a screen that handles a one-finger swipe: a touch that moved
// past the tap slop and lifted without a tap or a claimed long press.
// dx and dy are the movement in window pixels; dy is positive downward.
type Swiper interface {
	Swipe(ctx context.Context, dx, dy float64) error
}

// WheelHandler is a screen that can scroll a region under the cursor. The
// coordinates are CSS pixels in page space. Returning true consumes the
// wheel so the window does not move the page.
type WheelHandler interface {
	Wheel(ctx context.Context, x, y, dx, dy float64) (bool, error)
}

// Shape is a window cursor shape.
type Shape int

const (
	// ShapeDefault is the plain arrow.
	ShapeDefault Shape = iota
	// ShapeText is the I-beam over a text field.
	ShapeText
	// ShapePointer is the hand over a link or control.
	ShapePointer
	// ShapeResizeEW is the horizontal resize over a scrollbar thumb.
	ShapeResizeEW
	// ShapeResizeNS is the vertical resize over a scrollbar thumb.
	ShapeResizeNS
	// ShapeCrosshair is the crosshair named by CSS cursor: crosshair.
	ShapeCrosshair
	// ShapeMove is the four-way arrow named by CSS cursor: move.
	ShapeMove
	// ShapeNotAllowed is the barred circle named by CSS cursor: not-allowed.
	ShapeNotAllowed
	// ShapeResizeNWSE is the diagonal resize over a CSS resize: both grip.
	ShapeResizeNWSE
)

// CursorShape is a screen that names the cursor shape for the element the
// pointer is over.
type CursorShape interface {
	CursorShape() Shape
}

// IME is a screen that takes platform text input, such as the Android or
// iOS soft keyboard. The window drives one session for the focused text
// control and hands committed text back to the screen.
type IME interface {
	// IMEContext returns the focused text control's display box, its caret
	// as a byte offset into the value, and the value around the caret. ok is
	// false when no text control is focused.
	IMEContext() (box layout.Box, caret int, before, after string, ok bool)

	// IMEReplace replaces the focused value's bytes [start, end) with
	// insert and puts the caret at the byte offset caret within insert. It
	// draws again.
	IMEReplace(ctx context.Context, start, end int, insert string, caret int) error
}

// IMECaretAnchor optionally provides the focused glyph's caret box. Hosts use
// it for candidate-window placement when the screen can measure text runs.
type IMECaretAnchor interface {
	IMEAnchor() (layout.Box, bool)
}

// IMEPreeditor receives temporary composition text without changing the
// committed control value.
type IMEPreeditor interface {
	SetIMEComposition(ctx context.Context, text string, start, end int) error
}

// MenuItem is one row of the window's context menu. ID names the action:
// cut, copy, paste, select-all, undo, or redo, or a custom id the screen
// handles through MenuActioner. Hint is an optional shortcut label the page
// paints right-aligned, such as Ctrl+C; the shell menu ignores it.
type MenuItem struct {
	ID      string
	Label   string
	Enabled bool
	Hint    string
}

// ContextMenu is a screen that reports the context menu rows for its current
// state.
type ContextMenu interface {
	ContextMenu() []MenuItem
}

// ContextMenuFor is a screen that reports rows for one hit-tested element.
// The window prefers it over ContextMenu when the screen implements it; the
// id is the innermost box under the pointer, or "" when no box was hit.
type ContextMenuFor interface {
	ContextMenuFor(id string) []MenuItem
}

// MenuActioner is a screen that runs the custom rows it reported. The window
// calls it for an id that is not one of the built-in cut, copy, paste,
// select-all, undo, or redo rows.
type MenuActioner interface {
	MenuAction(ctx context.Context, id string) error
}

// MenuPresenter is a screen that paints the context menu itself. PresentMenu
// reports whether the screen took the rows. The window then skips its chrome.
type MenuPresenter interface {
	PresentMenu(x, y int, items []MenuItem) bool
}

// RepeatRate selects an interval after a held duration.
type RepeatRate struct {
	After    time.Duration
	Interval time.Duration
}

// RepeatPolicy schedules repeats after the caller's initial action.
type RepeatPolicy struct {
	Delay time.Duration
	Rates []RepeatRate
}

// RepeatScheduler advances on the host's frame loop; it starts no goroutines.
type RepeatScheduler struct {
	policy  RepeatPolicy
	started time.Time
	next    time.Time
	active  bool
}

// Start arms a schedule. Rates must have ascending After values and positive
// intervals. Invalid policies leave the scheduler stopped.
func (s *RepeatScheduler) Start(p RepeatPolicy, now time.Time) bool {
	s.Stop()
	if p.Delay < 0 || len(p.Rates) == 0 {
		return false
	}
	for i, rate := range p.Rates {
		if rate.After < 0 || rate.Interval <= 0 || i > 0 && rate.After <= p.Rates[i-1].After {
			return false
		}
	}
	p.Rates = append([]RepeatRate(nil), p.Rates...)
	s.policy, s.started, s.next, s.active = p, now, now.Add(p.Delay), true
	return true
}

// Stop cancels repeats and clears the active policy.
func (s *RepeatScheduler) Stop() {
	s.policy, s.started, s.next, s.active = RepeatPolicy{}, time.Time{}, time.Time{}, false
}

// Tick reports whether one repeat is due. Missed intervals do not burst; the
// next repeat is scheduled from now using the rate for the current hold time.
func (s *RepeatScheduler) Tick(now time.Time) bool {
	if !s.active || now.Before(s.next) {
		return false
	}
	interval := s.policy.Rates[0].Interval
	held := now.Sub(s.started)
	for _, rate := range s.policy.Rates {
		if held < rate.After {
			break
		}
		interval = rate.Interval
	}
	s.next = now.Add(interval)
	return true
}

// CursorBitmap is a decoded CSS cursor image and its hotspot in image pixels.
// Image is the same value on every call while the source and its bytes stay
// unchanged, so the window can cache a texture keyed by it.
type CursorBitmap struct {
	Image      image.Image
	HotX, HotY float64
}

// CursorImage is a screen that can name a custom cursor picture for the
// element the pointer is over. ok is false when the hovered element declares
// no usable cursor url(); the window then falls back to CursorShape.
type CursorImage interface {
	CursorImage() (CursorBitmap, bool)
}
