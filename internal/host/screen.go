// Package host is the window and the browser page.
// Both talk to a screen. The program supplies that screen.
package host

import (
	"context"
	"errors"
	"github.com/chinmay-sawant/blinkless/layout"
	"image"
	"time"
)

// Ticker is a screen that wants one call per frame. The window calls Tick
// before it draws the frame. A screen without Tick is skipped.
type Ticker interface {
	Tick(ctx context.Context) error
}

// Screen is one HTML page the hosts can show.
// The page owns the template, the data, and what a click or a key does.
// It composes Boxer with the Pointer, Keyboard, and Clipboard roles plus
// the window and picture surface; selection, reload, and devtools
// stay optional host interfaces. Screen stays for compat: entry points
// take it while sinks narrow to one role at the call site.
type Screen interface {
	Boxer
	Pointer
	Keyboard
	Clipboard
	Title() string
	Size() (int, int)
	MinSize() (int, int)
	Clamp(width, height int) (int, int)
	SetSize(width, height int)
	Redraw(ctx context.Context) error
	Image() image.Image
	Display() *layout.Display
	PNG() []byte
	Generation() uint64
}

// ErrNilContext means an API entry point received a nil context.
var ErrNilContext = errors.New("ownframe: nil context")

// Boxer lists the clickable boxes on a screen, innermost last. web/areas
// takes only this so its fakes stay one method.
type Boxer interface {
	Boxes() []layout.Box
}

// BoxSlicer provides a read-only view of clickable boxes without allocating
// a defensive copy.
type BoxSlicer interface {
	BoxesSlice() []layout.Box
}

// Fronter is the front-half surface every sink needs: the display list or
// the picture, its size, and its generation. A screen satisfies it, so
// sinks pass their screen straight in.
type Fronter interface {
	Display() *layout.Display
	Image() image.Image
	Size() (int, int)
	Generation() uint64
}

// Front is one display-else-image snapshot. Display is set for a
// display-list page, Image for a bitmap page, and neither before the first
// draw, when Width and Height fall back to the frame size. Fallback reports
// a bitmap page.
type Front struct {
	Display    *layout.Display
	Image      image.Image
	Width      int
	Height     int
	Fallback   bool
	Generation uint64
}

// SelectFront prefers the display list, then the picture bounds, then the
// frame size. It calls only Display, Image, Size, and Generation, so the
// window and the browser share one preference and keep only sink delivery.
func SelectFront(s Fronter) Front {
	gen := s.Generation()
	if display := s.Display(); display != nil {
		return Front{
			Display:    display,
			Width:      display.Width,
			Height:     display.Height,
			Generation: gen,
		}
	}
	if img := s.Image(); img != nil {
		b := img.Bounds()

		return Front{
			Image:      img,
			Width:      b.Dx(),
			Height:     b.Dy(),
			Fallback:   true,
			Generation: gen,
		}
	}
	w, h := s.Size()

	return Front{Width: w, Height: h, Generation: gen}
}

// FrameWanter is a screen that can say when it next needs a frame. The
// desktop window reads NextFrameAt once per frame, before it draws, and
// schedules its idle wake for that time. A zero time means the screen does
// not ask: the window keeps its keep-alive fallback. A time at or before now
// asks for the next frame at once, which keeps a per-frame animation on the
// active drawing loop. NextFrameAt may clear the request when it reads it, so a screen
// that wants more frames must ask again on every frame; Page does. A screen
// without this interface behaves exactly as before.
type FrameWanter interface {
	NextFrameAt() time.Time
}

// FrameScheduler adds event-driven idle to a screen. Notifications wake a
// parked host; FramePolling retains the compatibility tick for callbacks or
// reload sources that cannot yet supply their own notifications.
type FrameScheduler interface {
	FrameWanter
	FrameEvents() <-chan struct{}
	FramePolling() bool
}

// HoverPatchFailureCount summarizes failed scoped attempts for one stage,
// reason, and target. Counts are cumulative for the page lifetime.
type HoverPatchFailureCount struct {
	Stage  string `json:"stage"`
	Reason string `json:"reason"`
	Target string `json:"target"`
	Count  uint64 `json:"count"`
}

// Stats is one snapshot of the page counters an inspector shows. The zero
// value is a page that has drawn nothing.
type Stats struct {
	// FullLayouts counts full placement attempts; HoverPatches counts successful
	// scoped hover paths. HoverFallbacks counts eligible retained hover changes
	// that required full placement.
	// HoverPatchErrors counts refused or failed scoped attempts, including retries.
	FullLayouts      uint64
	HoverPatches     uint64
	HoverFallbacks   uint64
	HoverPatchErrors uint64
	// HoverPatchFailures counts failed scoped attempts by phase, reason, and
	// target ID. It is populated only in an inspector snapshot.
	HoverPatchFailures []HoverPatchFailureCount

	Redraws    uint64
	Parses     uint64
	Cascades   uint64
	Layouts    uint64
	Repaints   uint64
	Boxes      int
	Ops        int
	LastRedraw time.Duration
	LastDraw   time.Duration
	// LastTemplate, StyleTime, LayoutTime, and PaintTime split the
	// last Redraw into template execution, CSS styling, placement/list emission,
	// and software paint. OtherTime covers form sync, dirty diff, callbacks,
	// and remaining bookkeeping. Stages describe this call, including cache hits.
	LastTemplate time.Duration
	StyleTime    time.Duration
	LayoutTime   time.Duration
	PaintTime    time.Duration
	OtherTime    time.Duration
	// DirtyOps counts each op intersecting any changed region once. DirtyRegions
	// and DirtyArea describe the unpadded display-diff rectangles in CSS pixels.
	// The host may pad, merge, or tile these regions before repainting.
	DirtyOps     int
	DirtyRegions int
	DirtyArea    int
	ChangedOps   int
	// AllocFrame is the bytes allocated during the last sampled Redraw.
	// Sampling runs about twice a second. Unsampled redraws keep the
	// previous value.
	AllocFrame uint64
	Reloads    uint64
	// LastReloadError is the most recent failed hot reload, empty when none.
	LastReloadError string
}

// Inspector is a screen with a devtools overlay. The window draws the
// overlay; the page reports the stats because only the page can measure a
// parse.
type Inspector interface {
	DevTools() bool
	SetDevTools(on bool)
	Stats() Stats
}

// RedrawBatcher is a screen that can defer its draws across a pointer
// sequence. BeginRedrawBatch starts the deferral and EndRedrawBatch draws the
// final state once. A screen without it draws every step.
type RedrawBatcher interface {
	BeginRedrawBatch()
	EndRedrawBatch(ctx context.Context) error
}

// Batch runs fn inside one redraw batch when screen supports it. The final
// draw includes every state change fn made, so a focus step followed by a
// click no longer rebuilds the page twice.
//
// The screen is any value and the batch role is what counts: a screen that
// does not batch draws every step, so fn runs on its own. A fake that
// implements the role alone can use the batch too.
//
// A panic inside fn ends the batch without a draw and keeps travelling, so
// the crash report sees the panic the caller raised.
func Batch(ctx context.Context, screen any, fn func() error) (err error) {
	batcher, ok := screen.(RedrawBatcher)
	if !ok {
		return fn()
	}

	batcher.BeginRedrawBatch()

	completed := false

	defer func() {
		if !completed {
			// fn panicked. The batch ends without a draw, so the panic
			// that is travelling reaches the crash report unchanged.
			endQuietly(ctx, batcher)

			return
		}

		if endErr := batcher.EndRedrawBatch(ctx); err == nil {
			err = endErr
		}
	}()

	err = fn()
	completed = true

	return err
}

// endQuietly ends a batch that must not draw. The end runs with a dead
// context, so a screen that checks the context first paints nothing, and a
// panic inside the end cannot replace the panic that is travelling.
func endQuietly(ctx context.Context, batcher RedrawBatcher) {
	if ctx == nil {
		return
	}

	dead, cancel := context.WithCancel(ctx)
	cancel()

	defer func() { _ = recover() }()

	_ = batcher.EndRedrawBatch(dead)
}

// Reloader is a screen whose source files are watched. The window polls it;
// a true return means the page changed and the window should show the new
// generation.
type Reloader interface {
	PollReload(ctx context.Context) (bool, error)
}

// Watcher is a watched screen: it polls for file changes and reports
// whether a poll can reread a source file.
type Watcher interface {
	Reloader
	Watching() bool
}

// SelectOption is one choice of a select control for the web preview.
type SelectOption struct {
	Value    string
	Label    string
	Selected bool
	Disabled bool
}

// WebControl is one live control for the browser document.
// Value is the stored value, including a password. Never the painted bullets.
type WebControl struct {
	ID             string
	Tag            string
	Type           string
	Name           string
	Value          string
	Checked        bool
	Disabled       bool
	Focused        bool
	SelectionStart int
	SelectionEnd   int
	Options        []SelectOption
}

// WebDOM is an optional screen capability exposing executed HTML, theme CSS,
// and live form controls to the web preview.
type WebDOM interface {
	ExecutedSource() string
	ThemeSource() string
	WebControls() []WebControl
	SelectControls() map[string][]SelectOption
}

// MaxSizeProvider optionally reports the largest window a screen wants.
// Window-only: the desktop window clamps to it; the browser sink has no
// window to clamp and ignores it.
type MaxSizeProvider interface {
	MaxSize() (int, int)
}

// FallbackDisplayProvider optionally exposes the retained operations
// behind a bitmap page. Window-only: the desktop window repaints viewport
// tiles from them; the browser sink serves PNG bytes and ignores them.
type FallbackDisplayProvider interface {
	FallbackDisplay() *layout.Display
}
