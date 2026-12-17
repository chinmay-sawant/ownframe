// Package web shows the application HTML document at /.
// The PNG shell remains the fallback when the page has no executed source
// or the request sets dom=0. Requests deliver mouse, wheel, and keyboard
// events to a host.Screen. The native window is internal/window.
package web

import (
	"context"
	"html/template"
	"sync"

	"github.com/chinmay-sawant/ownframe/internal/host"
)

type shellArea struct {
	Coords string
	Href   string
	Alt    string
	X      float64
	Y      float64
}

type shellData struct {
	Width      int
	Height     int
	Generation uint64
	Areas      []shellArea
	Reload     bool
}

type server struct {
	mu           sync.Mutex
	app          host.Screen
	shell        *template.Template
	lastNote     string
	poll         func(context.Context) error
	perf         bool
	debugEnabled bool
	// redactPasswords blanks type=password values in the live document. It is
	// set for a remote bind, where the plaintext would cross the network.
	redactPasswords bool
	// ticking is true while the frame loop runs. frameGen advances when a
	// dirty tick changes the picture without a page redraw, so /state can
	// tell the shell to fetch a new frame.
	ticking                       bool
	frameGen                      uint64
	scrollY                       int
	viewportPNG                   []byte
	viewportGen                   uint64
	viewportWidth, viewportHeight int
	// subs holds the live GET /events streams. Writes happen only in the
	// subscriber's own handler goroutine; publish only enqueues under s.mu
	// with non-blocking sends, so a slow browser never stalls the tick.
	subs   map[chan []byte]struct{}
	closed bool
	// lastSent is the last broadcast snapshot, without patches. Patches are
	// compared separately: equal scalars plus no new patches means silent.
	lastSent frameState
	// patchCache remembers the last text, style, or geometry sent per id so tick
	// events carry only values that changed since the previous event.
	// patchCacheGen is the page generation the cache was baselined on; a
	// real commit replaces the display, so the cache resets on the next
	// frozen tick instead of diffing new ops against stale values.
	patchCache    map[string][2]string
	patchCacheGen uint64
	patchSource   string
	// patchStyleIDs are the ids whose executed-source tag carries an inline
	// width, baselined alongside the patch cache. Tick style patches only
	// ever override a width the template itself sets.
	patchStyleIDs    map[string]bool
	patchGeometryIDs map[string]bool
	// patchTick counts frozen ticks since the last commit. Every thirtieth
	// one rebases the patch cache so a dropped event can never leave the
	// client stale: the next values re-emit in full.
	patchTick uint64
	// patchContainers are the ids whose executed-source element contains a
	// child element, baselined with the style set. HTML nesting decides
	// what textContent replacement would destroy.
	patchContainers map[string]bool
	patchTextIDs    map[string]string
	// limitMu guards the mutating-route throttle table and semaphore.
	limitMu      sync.Mutex
	throttleHits map[string]*throttleSeen
	inflight     chan struct{}
}

// Serve listens on addr and blocks. The page at / shows the application HTML
// document, or the PNG shell when the page has no executed source or the
// request sets dom=0. It forwards pointer, wheel, and key input to the
// screen. A screen that implements host.Ticker is ticked at about 60 Hz
// while Serve runs.
// Developer endpoints stay off; ServeWithOptions with Options.Perf turns
// on /debug/pprof/*.
func Serve(app host.Screen, addr string) error {
	return ServeWithOptions(app, addr, Options{})
}

// ServeWithContext stops the listener when ctx ends.
func ServeWithContext(ctx context.Context, app host.Screen, addr string) error {
	return ServeWithOptionsContext(ctx, app, addr, Options{})
}
