//go:build ownframe_debug

package window

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"log"
	"net"
	"net/http"
	"net/http/pprof"
	"strconv"
	"strings"
	"time"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/bitmap"
)

const (
	debugReadHeaderTimeout = 5 * time.Second
	debugReadTimeout       = 15 * time.Second
	debugWriteTimeout      = 15 * time.Second
	debugShutdownTimeout   = 3 * time.Second
	// debugProfileSlack is added to a profile's requested duration so the
	// response can still be written after the capture ends.
	debugProfileSlack   = 30 * time.Second
	debugProfileDefault = 30 * time.Second
	debugProfileMax     = 10 * time.Minute
	debugIdleTimeout    = 60 * time.Second
	debugMaxHeaderBytes = 1 << 16
)

// startDebugServer listens on a loopback address and serves the window's
// profiling snapshot with the Go profiler. It runs beside the event loop:
// the game thread publishes immutable copies, the handler only loads them.
// A nil game or an empty address is a programmer error and returns an error.
// A non-loopback address is rejected without a remote opt-in: forward over
// ssh when off the machine. It returns the bound address for logs.
func startDebugServer(ctx context.Context, game *shell, addr string) (string, func(), error) {
	if ctx == nil {
		return "", nil, errors.New("window: nil context")
	}
	if game == nil {
		return "", nil, errors.New("window: nil game")
	}
	if addr == "" {
		return "", nil, errors.New("window: debug address must include a non-empty host and port")
	}
	if err := checkDebugBindAddr(addr); err != nil {
		return "", nil, err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /debug/state", withDebugWriteDeadline(func(w http.ResponseWriter, _ *http.Request) {
		serveWindowDebugState(game, w)
	}))
	mux.HandleFunc("GET /debug/devtools", withDebugWriteDeadline(func(w http.ResponseWriter, _ *http.Request) {
		serveWindowDebugDevtools(game, w)
	}))
	mux.HandleFunc("GET /debug/frame.png", withDebugWriteDeadline(func(w http.ResponseWriter, _ *http.Request) {
		serveWindowDebugFrame(game, w)
	}))
	mux.HandleFunc("GET /debug/ops", withDebugWriteDeadline(func(w http.ResponseWriter, r *http.Request) {
		serveWindowDebugOps(game, w, r)
	}))
	mux.HandleFunc("GET /debug/ops/all", withDebugWriteDeadline(func(w http.ResponseWriter, r *http.Request) {
		serveWindowDebugOpsAll(game, w, r)
	}))
	mux.HandleFunc("GET /debug/pprof/", withDebugWriteDeadline(pprof.Index))
	mux.HandleFunc("GET /debug/pprof/cmdline", withDebugWriteDeadline(pprof.Cmdline))
	mux.HandleFunc("GET /debug/pprof/profile", withDebugWriteDeadline(pprof.Profile))
	mux.HandleFunc("GET /debug/pprof/symbol", withDebugWriteDeadline(pprof.Symbol))
	mux.HandleFunc("GET /debug/pprof/trace", withDebugWriteDeadline(pprof.Trace))
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return "", nil, err
	}
	bound := ln.Addr().String()
	game.debugEnabled = true
	handler := debugPanicRecovery(debugSecurityHeaders(debugRequireLocalHost(debugBindHostName(bound), mux)))
	hs := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: debugReadHeaderTimeout,
		ReadTimeout:       debugReadTimeout,
		// WriteTimeout stays zero: it would cut a 30 s CPU profile mid-capture.
		// withDebugWriteDeadline sets a per-route deadline instead.
		IdleTimeout:    debugIdleTimeout,
		MaxHeaderBytes: debugMaxHeaderBytes,
	}
	go func() {
		if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("window debug serve: %s", sanitizeDebugLine(err.Error()))
		}
	}()
	shutdown := func() {
		shutCtx, cancel := context.WithTimeout(context.Background(), debugShutdownTimeout)
		defer cancel()
		if err := hs.Shutdown(shutCtx); err != nil {
			// A request still running past the grace period must not block exit.
			_ = hs.Close()
		}
	}
	stop := context.AfterFunc(ctx, shutdown)
	log.Printf("window: debug listening on http://%s/debug/state", bound)
	return bound, func() {
		stop()
		shutdown()
	}, nil
}

// debugWriteDeadline is how long a debug route may take to finish writing.
// pprof profile and trace capture for ?seconds=N (default 30) before they
// write, so their deadline is that duration plus slack; everything else is
// short.
func debugWriteDeadline(r *http.Request) time.Duration {
	path := r.URL.Path
	if path != "/debug/pprof/profile" && path != "/debug/pprof/trace" {
		return debugWriteTimeout
	}
	capture := debugProfileDefault
	if n, err := strconv.Atoi(r.URL.Query().Get("seconds")); err == nil && n > 0 {
		maxSeconds := int(debugProfileMax / time.Second)
		if n > maxSeconds {
			n = maxSeconds
		}
		capture = time.Duration(n) * time.Second
	}
	capture = min(capture, debugProfileMax)

	return capture + debugProfileSlack
}

func withDebugWriteDeadline(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Unsupported writers (tests) just keep no deadline.
		rc := http.NewResponseController(w)
		_ = rc.SetWriteDeadline(time.Now().Add(debugWriteDeadline(r)))
		defer func() { _ = rc.SetWriteDeadline(time.Time{}) }()
		next(w, r)
	}
}

// serveWindowDebugState answers one snapshot the game thread published. It
// touches no page: a 503 before the first publish beats a data race.
func serveWindowDebugState(game *shell, w http.ResponseWriter) {
	snap := game.debugSnapshot.Load()
	if snap == nil {
		http.Error(w, "no snapshot yet", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	response := struct {
		*windowDebugState
		SampleAgeMS int64 `json:"sample_age_ms"`
	}{snap, time.Since(snap.SampledAt).Milliseconds()}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("window: write debug state: %s", sanitizeDebugLine(err.Error()))
	}
}

// serveWindowDebugDevtools answers GET /debug/devtools with the dock's state
// (tab, picks, picked element) and the frame, pacing and window numbers its
// Frame tab shows, from the same snapshot as /debug/state.
func serveWindowDebugDevtools(game *shell, w http.ResponseWriter) {
	snap := game.debugSnapshot.Load()
	if snap == nil {
		http.Error(w, "no snapshot yet", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(struct {
		Devtools    *windowDebugDevtools `json:"devtools"`
		Window      map[string]any       `json:"window_info"`
		Rendering   map[string]any       `json:"rendering"`
		Pacing      map[string]any       `json:"pacing"`
		Stats       any                  `json:"stats,omitempty"`
		SampleAgeMS int64                `json:"sample_age_ms"`
	}{snap.Devtools, snap.Window, snap.Rendering, snap.Pacing, snap.Stats,
		time.Since(snap.SampledAt).Milliseconds()}); err != nil {
		log.Printf("window: write debug devtools: %s", sanitizeDebugLine(err.Error()))
	}
}

// serveWindowDebugFrame answers GET /debug/frame.png with the window's current
// page as a PNG: the display list at the current scroll, window-sized, at 1x.
// It is the page as ownframe draws it, not an OS screen capture, so window
// chrome and the GPU's final pixels are not included. The picture is at most
// one publish gap (about 500 ms) old; X-Sample-Age-Ms says how old.
func serveWindowDebugFrame(game *shell, w http.ResponseWriter) {
	snap := game.debugSnapshot.Load()
	if snap == nil || snap.display == nil || snap.view.Empty() {
		http.Error(w, "no frame yet", http.StatusServiceUnavailable)
		return
	}
	img, err := bitmap.Viewport(snap.display, snap.view, 1)
	if err != nil {
		http.Error(w, "render failed", http.StatusInternalServerError)
		return
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		http.Error(w, "encode failed", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Sample-Age-Ms", strconv.FormatInt(time.Since(snap.SampledAt).Milliseconds(), 10))
	if _, err := w.Write(buf.Bytes()); err != nil {
		log.Printf("window: write debug frame: %s", sanitizeDebugLine(err.Error()))
	}
}

// debugOp is one display-list operation as GET /debug/ops reports it. X, Y, W
// and H are CSS pixels of the op's nominal box (a text op's Y is its baseline
// less the line height); Clip is the recorded overflow box in the same unit,
// absent when the op carries none.
type debugOp struct {
	Index int         `json:"index"`
	Kind  string      `json:"kind"`
	Text  string      `json:"text,omitempty"`
	X     float64     `json:"x"`
	Y     float64     `json:"y"`
	W     float64     `json:"w"`
	H     float64     `json:"h"`
	Clip  *[4]float64 `json:"clip,omitempty"`
	Fixed bool        `json:"fixed,omitempty"`
	// Owner is the id of the element box that owns the op ("#<n>" for an
	// unnamed box, empty when the display has no owner entry for the op). Font
	// reports, for a text op, whether it carries its font. A text field's caret
	// finds the field's text through ownership and font, so a missing owner or
	// font explains a caret drawn in the wrong place.
	Owner string `json:"owner,omitempty"`
	Font  *bool  `json:"font,omitempty"`
}

const debugOpsMax = 200

// debugPtToPx converts the display list's points to CSS pixels.
const debugPtToPx = 96.0 / 72.0

// newDebugOp describes op, the i-th entry of the full display list: its box in
// CSS pixels, its text if it paints any, and its recorded overflow clip.
func newDebugOp(display *layout.Display, i int, op *layout.DisplayOp) debugOp {
	y := op.Y
	isText := op.Kind == layout.DisplayOpText || op.Kind == layout.DisplayOpBullet
	if isText {
		y = op.Y + op.InkDescent - op.H
	}
	out := debugOp{Index: i, Kind: debugOpKindName(op.Kind), X: op.X * debugPtToPx, Y: y * debugPtToPx, W: op.W * debugPtToPx, H: op.H * debugPtToPx, Fixed: op.Fixed}
	if isText {
		out.Text = op.Text
		hasFont := op.Font != nil
		out.Font = &hasFont
	}
	if cx, cy, cw, ch, ok := op.OverflowClip(); ok {
		out.Clip = &[4]float64{cx * debugPtToPx, cy * debugPtToPx, cw * debugPtToPx, ch * debugPtToPx}
	}
	if i < len(display.OpOwners) {
		if o := display.OpOwners[i]; o >= 0 && o < len(display.Boxes) {
			out.Owner = display.Boxes[o].ID
			if out.Owner == "" {
				out.Owner = fmt.Sprintf("#%d", o)
			}
		}
	}
	return out
}

// serveWindowDebugOpsAll answers GET /debug/ops/all with every op of the last
// snapshot's display list, unfiltered and uncapped: the same list the developer
// dock's Ops tab shows, each op keeping its index in the full list. Deactivated
// ops are left out unless ?noop=1, and ?limit=N stops after the first N ops
// (truncated says so). counts is the per-kind tally the dock's DISPLAY panel
// shows, so its total matches the dock's; the listing can be longer because it
// also includes ops that paint nothing, such as links. The list follows the
// current screen, refreshed about twice a second. Use /debug/ops to filter.
func serveWindowDebugOpsAll(game *shell, w http.ResponseWriter, r *http.Request) {
	snap := game.debugSnapshot.Load()
	if snap == nil || snap.display == nil {
		http.Error(w, "no frame yet", http.StatusServiceUnavailable)
		return
	}
	q := r.URL.Query()
	withNoop := q.Get("noop") == "1"
	limit, errLimit := strconv.Atoi(q.Get("limit"))
	hasLimit := errLimit == nil && limit > 0
	out := make([]debugOp, 0, len(snap.display.Ops))
	truncated := false
	for i := range snap.display.Ops {
		op := &snap.display.Ops[i]
		if op.Kind == layout.DisplayOpNoop && !withNoop {
			continue
		}
		if hasLimit && len(out) == limit {
			truncated = true
			break
		}
		out = append(out, newDebugOp(snap.display, i, op))
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(struct {
		Ops       []debugOp      `json:"ops"`
		Truncated bool           `json:"truncated"`
		Total     int            `json:"total_ops"`
		Counts    map[string]int `json:"counts"`
		// OwnersLen is len(Display.OpOwners). A value below total_ops means
		// some ops have no owner entry. PointsPerPixel and PixelPerPoint are
		// the display's scale; text-field caret math needs both above zero.
		OwnersLen      int     `json:"op_owners_len"`
		PointsPerPixel float64 `json:"points_per_pixel"`
		PixelPerPoint  float64 `json:"pixel_per_point"`
	}{out, truncated, len(snap.display.Ops), debugOpCountsMap(snap.display),
		len(snap.display.OpOwners), snap.display.PointsPerPixel, snap.display.PixelPerPoint}); err != nil {
		log.Printf("window: write debug ops: %s", sanitizeDebugLine(err.Error()))
	}
}

// serveWindowDebugOps lists display-list ops from the last snapshot, filtered
// by ?contains=<text substring> and/or ?y0=&y1= (CSS pixels, an op is kept when
// its box overlaps the range). It exists to answer why an op paints where a
// clip says it should not: the recorded clip is shown next to the op's box.
func serveWindowDebugOps(game *shell, w http.ResponseWriter, r *http.Request) {
	snap := game.debugSnapshot.Load()
	if snap == nil || snap.display == nil {
		http.Error(w, "no frame yet", http.StatusServiceUnavailable)
		return
	}
	q := r.URL.Query()
	contains := q.Get("contains")
	y0, errLo := strconv.ParseFloat(q.Get("y0"), 64)
	y1, errHi := strconv.ParseFloat(q.Get("y1"), 64)
	out := make([]debugOp, 0, 32)
	truncated := false
	for i := range snap.display.Ops {
		op := &snap.display.Ops[i]
		if op.Kind == layout.DisplayOpNoop {
			continue
		}
		d := newDebugOp(snap.display, i, op)
		if contains != "" && !strings.Contains(op.Text, contains) {
			continue
		}
		if errLo == nil && errHi == nil && (d.Y+d.H < y0 || d.Y > y1) {
			continue
		}
		if len(out) == debugOpsMax {
			truncated = true
			break
		}
		out = append(out, d)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(struct {
		Ops       []debugOp `json:"ops"`
		Truncated bool      `json:"truncated"`
		Total     int       `json:"total_ops"`
	}{out, truncated, len(snap.display.Ops)}); err != nil {
		log.Printf("window: write debug ops: %s", sanitizeDebugLine(err.Error()))
	}
}

// checkDebugBindAddr keeps the wildcard rejection and the loopback rule:
// only localhost and loopback IPs bind. There is no remote opt-in.
func checkDebugBindAddr(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if host == "" || port == "" {
		return errors.New("window: debug address must include a non-empty host and port")
	}
	trimmed := strings.Trim(host, "[]")
	if ip := net.ParseIP(trimmed); ip != nil && ip.IsUnspecified() {
		return errors.New("window: debug address must not use an unspecified or wildcard IP")
	}
	if host == "0.0.0.0" || host == "::" || host == "[::]" {
		return errors.New("window: debug address must not use an unspecified or wildcard IP")
	}
	if strings.ToLower(host) == "localhost" {
		return nil
	}
	if ip := net.ParseIP(trimmed); ip == nil || !ip.IsLoopback() {
		return errors.New("window: debug address must be loopback (127.0.0.1, ::1, or localhost)")
	}
	return nil
}

// debugBindHostName returns the listen host for the Host allowlist.
func debugBindHostName(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return ""
	}
	return host
}

// debugAllowedHost passes loopback request hosts and the configured name.
func debugAllowedHost(host, configuredName string) bool {
	name := host
	if h, _, err := net.SplitHostPort(host); err == nil {
		name = h
	}
	name = strings.ToLower(strings.TrimSpace(name))
	name = strings.Trim(name, "[]")
	switch name {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	return configuredName != "" && name == strings.ToLower(configuredName)
}

// debugRequireLocalHost rejects DNS-rebinding Hosts before the mux runs.
func debugRequireLocalHost(configuredName string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !debugAllowedHost(r.Host, configuredName) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// debugSecurityHeaders sets the same framing and sniffing guards as web.
func debugSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		next.ServeHTTP(w, r)
	})
}

// debugPanicRecovery converts a handler panic into a 500 without ending Serve.
func debugPanicRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("window debug handler panic: %s", sanitizeDebugLine(fmt.Sprint(rec)))
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
