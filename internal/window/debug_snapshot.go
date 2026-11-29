package window

import (
	"image"
	"strings"
	"time"

	"github.com/chinmay-sawant/blinkless/layout"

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
	SampledAt    time.Time      `json:"sampled_at"`

	// display and view are what GET /debug/frame.png paints: the window's
	// current display list and scroll viewport. The list is replaced, never
	// edited in place, and bitmap.Viewport only reads it, so the HTTP thread
	// may paint it. Not serialised.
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
	snap.display = front.Display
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
	s.debugSnapshot.Store(snap)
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
