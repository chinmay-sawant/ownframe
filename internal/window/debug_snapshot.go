package window

import (
	"image"
	"slices"
	"strings"
	"time"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/chinmay-sawant/ownframe/internal/host"
)

// debugPublishGap bounds snapshot copies to about twice a second, the same
// cadence as the runtime sampler. A GUI window with no debug listener never
// reaches the clock call: maybePublishDebug returns on the enabled flag.
const debugPublishGap = 500 * time.Millisecond

// windowDebugState is the JSON body of GET /debug/state on the window's
// debug listener. It mirrors the web endpoint's names so one sampler reads
// both, and adds the native frame ring the web snapshot lacks.
type windowDebugState struct {
	Width        int            `json:"width"`
	Height       int            `json:"height"`
	WindowWidth  int            `json:"window_width"`
	WindowHeight int            `json:"window_height"`
	ScrollX      int            `json:"scroll_x"`
	ScrollY      int            `json:"scroll_y"`
	Cursor       image.Point    `json:"cursor"`
	Generation   uint64         `json:"generation"`
	Fallback     bool           `json:"fallback"`
	Boxes        []layout.Box   `json:"boxes"`
	Stats        *host.Stats    `json:"stats,omitempty"`
	Ops          map[string]int `json:"ops,omitempty"`
	Runtime      map[string]any `json:"runtime,omitempty"`
	Frame        map[string]any `json:"frame,omitempty"`
	// Window, Rendering, Pacing and Devtools mirror the dock's Frame, Elements
	// and Ops tabs. They are published whether or not Perf is on.
	Window    map[string]any       `json:"window_info"`
	Rendering map[string]any       `json:"rendering"`
	Pacing    map[string]any       `json:"pacing"`
	Devtools  *windowDebugDevtools `json:"devtools"`
	SampledAt time.Time            `json:"sampled_at"`

	// display and view are what GET /debug/frame.png paints: a private copy of
	// the window's display list and its scroll viewport. The copy is needed
	// because the page releases a superseded list to the engine pool, which
	// clears its ops, on every frame of a layout-driven motion. The HTTP
	// thread paints it later, and bitmap.Viewport only reads it. Not
	// serialised.
	display *layout.Display
	view    image.Rectangle
}

// maybePublishDebug copies one profiling snapshot for the debug listener.
// It runs on the game thread at the end of Update. With no listener it is one
// bool check and no clock call, so a shipped window pays nothing.
func (s *shell) maybePublishDebug() {
	if !s.debugEnabled {
		return
	}
	now := time.Now()
	if !s.debugLast.IsZero() && now.Sub(s.debugLast) < debugPublishGap {
		return
	}
	s.debugLast = now
	s.publishDebug()
}

// debugDisplayCopy returns a display the snapshot owns. The slices are cloned
// because the engine's Release clears a list and hands its arrays back to a
// pool: a snapshot that kept the live slices would paint an empty page once the
// page replaced the list. Only a debug listener pays for the copy.
func debugDisplayCopy(d *layout.Display) *layout.Display {
	if d == nil {
		return nil
	}

	c := *d
	c.Ops = slices.Clone(d.Ops)
	c.OpOwners = slices.Clone(d.OpOwners)
	c.Order = slices.Clone(d.Order)
	c.Boxes = slices.Clone(d.Boxes)
	c.Keyframes = slices.Clone(d.Keyframes)

	return &c
}

// publishDebug builds a fresh immutable snapshot and stores it for the HTTP
// thread. Unchanged geometry shares the previous immutable copy; runtime
// counters are fresh. The handler loads without a mutex.
func (s *shell) publishDebug() {
	snap := &windowDebugState{}
	snap.SampledAt = time.Now()
	front := host.SelectFront(s.app)
	snap.Width = front.Width
	snap.Height = front.Height
	snap.WindowWidth, snap.WindowHeight = s.screenW, s.screenH
	snap.ScrollX, snap.ScrollY = s.scrollX, s.scrollY
	snap.display = debugDisplayCopy(front.Display)
	snap.view = image.Rect(s.scrollX, s.scrollY, s.scrollX+s.screenW, s.scrollY+s.screenH)
	snap.Cursor = image.Pt(s.cursorX, s.cursorY)
	snap.Generation = front.Generation
	snap.Fallback = front.Fallback
	previous := s.debugSnapshot.Load()
	if s.debugGeometryUnchanged(previous, front) {
		snap.Boxes, snap.Ops = previous.Boxes, previous.Ops
	} else {
		snap.Boxes = s.boxes()
		if front.Display != nil {
			snap.Ops = debugOpCountsMap(front.Display)
		}
	}
	s.debugDisplay = front.Display
	if insp, ok := s.app.(host.Inspector); ok {
		stats := insp.Stats()
		stats.LastReloadError = sanitizeDebugLine(stats.LastReloadError)
		snap.Stats = &stats
	}
	if s.perf {
		snap.Runtime = s.runtimeSnapshot()
		avg, p95, p99, long := s.perfSummary()
		snap.Frame = map[string]any{
			"work_ns":          int64(s.dev.stages.work),
			"gap_ns":           int64(s.dev.frame),
			"idle":             s.pace.idle,
			"event_driven":     s.pace.eventDriven,
			"next_at":          s.pace.next,
			"devtools":         s.dev.on,
			"avg_ns":           int64(avg),
			"p95_ns":           int64(p95),
			"p99_ns":           int64(p99),
			"long_frames":      long,
			"presents":         s.pace.presents,
			"present_fps":      s.pace.presentFPS,
			"repaints_per_sec": s.dev.sampler.repaintsPerSec,
		}
	}
	snap.Window = map[string]any{
		"stretched": s.stretched(), "sequence": s.seq,
		"relayouts": s.commits, "skipped": s.skipped,
	}
	snap.Window["page_width"], snap.Window["page_height"] = s.app.Size()
	batch := s.renderer.BatchStats()
	snap.Rendering = map[string]any{
		"batched_quads": batch.BatchedQuads, "batch_flushes": batch.BatchFlushes,
		"batch_fallback_ops": batch.FallbackOps, "batch_quads_per_flush": batch.QuadsPerFlush(),
		"fps": ebiten.ActualFPS(), "tps": ebiten.ActualTPS(),
		"frame_gap_ns": int64(s.dev.frame), "draw_ns": int64(s.dev.draw),
		"work_ns": int64(s.dev.stages.work),
	}
	snap.Pacing = map[string]any{
		"idle": s.pace.idle, "event_driven": s.pace.eventDriven,
		"max_fps": s.pace.maxFPS, "present_fps": s.pace.presentFPS,
		"presents": s.pace.presents, "pace_skipped": s.pace.skipped,
		"next_ms":          paceNextMS(s.pace.next),
		"repaints_per_sec": s.dev.sampler.repaintsPerSec,
		"alloc_per_sec":    s.dev.sampler.allocPerSec,
	}
	snap.Devtools = s.debugDevtools()
	s.debugSnapshot.Store(snap)
}

// paceNextMS is the time to the next scheduled idle wake, or -1 when none.
func paceNextMS(next time.Time) int64 {
	if next.IsZero() {
		return -1
	}
	return max(time.Until(next).Milliseconds(), 0)
}

// windowDebugDevtools is the dock's own state: tab, picks, and the element.
type windowDebugDevtools struct {
	On         bool            `json:"on"`
	Tab        string          `json:"tab"`
	Picker     bool            `json:"picker"`
	Paused     bool            `json:"paused"`
	OutlineOps bool            `json:"outline_ops"`
	DockWidth  float64         `json:"dock_width"`
	Scroll     float64         `json:"scroll"`
	RefreshGap string          `json:"refresh_gap"`
	Mobile     bool            `json:"mobile"`
	OpPick     *int            `json:"op_pick,omitempty"`
	Target     string          `json:"target,omitempty"`
	Element    *devElementJSON `json:"element,omitempty"`
	Pinned     bool            `json:"pinned"`
}

func (s *shell) debugDevtools() *windowDebugDevtools {
	d := &windowDebugDevtools{
		On: s.dev.on, Picker: s.dev.picker, Paused: s.dev.paused,
		OutlineOps: s.dev.ops, DockWidth: s.dev.panel.W, Scroll: s.dev.scroll,
		RefreshGap: s.dev.refreshGap.String(), Mobile: s.dev.mobile,
		Pinned: s.dev.havePin,
	}
	if int(s.dev.tab) < len(devTabNames) {
		d.Tab = devTabNames[s.dev.tab]
	}
	if s.dev.haveOp {
		n := s.dev.opPick
		d.OpPick = &n
	}
	if box, ok := s.devBox(); ok {
		d.Target = devBoxName(box)
		el := s.devElementPayload(box)
		d.Element = &el
	}
	return d
}

func (s *shell) debugGeometryUnchanged(previous *windowDebugState, front host.Front) bool {
	if previous == nil || front.Generation == 0 {
		return false
	}
	return previous.Generation == front.Generation && s.debugDisplay == front.Display &&
		previous.Width == front.Width && previous.Height == front.Height && previous.Fallback == front.Fallback
}

// debugOpCountsMap counts the operations that paint, keyed by the web
// endpoint's kind names so one agent reads both servers.
func debugOpCountsMap(display *layout.Display) map[string]int {
	counts := map[string]int{}
	if display == nil {
		return counts
	}
	for i := range display.Ops {
		name := debugOpKindName(display.Ops[i].Kind)
		if name == "" {
			continue
		}
		counts[name]++
		counts["total"]++
	}
	return counts
}

// debugOpKindName names one operation kind with the web endpoint's words.
// Noop, unknown, and link operations paint nothing and stay uncounted.
func debugOpKindName(kind layout.DisplayKind) string {
	switch kind {
	case layout.DisplayOpFillRect:
		return "fill"
	case layout.DisplayOpStrokeRect:
		return "stroke"
	case layout.DisplayOpLine:
		return "line"
	case layout.DisplayOpText:
		return "text"
	case layout.DisplayOpBullet:
		return "bullet"
	case layout.DisplayOpImage:
		return "image"
	case layout.DisplayOpGridRun:
		return "grid"
	case layout.DisplayOpPath:
		return "path"
	}
	return ""
}

// sanitizeDebugLine strips CR/LF so error text cannot forge log or JSON
// lines, and truncates reload errors that may carry file paths.
func sanitizeDebugLine(s string) string {
	const sanitizeMaxLen = 500
	s = strings.ReplaceAll(s, "\r", "_")
	s = strings.ReplaceAll(s, "\n", "_")
	if len(s) > sanitizeMaxLen {
		s = s[:sanitizeMaxLen]
	}
	return s
}
