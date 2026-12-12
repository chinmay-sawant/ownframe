# DevTools

The window can draw an inspector over the page. It outlines the element under
the cursor, pins one to read its properties as JSON, outlines the display
operations, and prints the frame numbers. The overlay is window chrome, like
the scrollbar thumbs and the fallback badge. It never enters `page.Probe().PNG`, the
display list, or the box list.

## Turning it on

Press F12 or Ctrl+Shift+I. The window owns both keys while a page has an
inspector, so `Handlers.KeyDown` and `Handlers.KeyUp` never see them, and
the matching release is swallowed too. Pressing the key again closes the
overlay and sends one hover for the current cursor, so a stale `:hover` does
not stick.

`Config.DevTools` starts the overlay on, and `Page.Window().SetDevTools` and
`Page.Window().DevTools` read and change the flag at runtime. Use those in a browser
and on a phone: a browser may keep F12 for itself, and a phone has no
keyboard.

```go
page, err := ownframe.New(ownframe.Config{
    HTML:     html,
    Width:    720,
    Height:   560,
    DevTools: true,
})
```

## Mobile metrics

Android uses a bottom metrics panel instead of the desktop side dock. A build bound for iOS uses the same panel; iOS is not a shipped 1.0 host ([platforms.md](platforms.md)). It starts as a 48 dp header and keeps the page at full width. Tap the header to expand to at most 40% of the window height; drag inside the expanded panel to scroll metrics. Tap X to close it and restore the full viewport. X has its own 48 dp touch target and does not send a click to the page.

Closing the panel leaves explicitly enabled perf collection running. Reopen through `Page.Window().SetDevTools(true)`. Mobile shows frame, memory, and pipeline metrics; Elements and Ops remain desktop tools. The Telegram Android demo enables perf collection in its mobile profile. Desktop profiles retain their existing behavior.

## The desktop dock

The panel is a full-height dock on the right edge. It is 340 pixels wide on a
window at least 1180 pixels wide by default; below that the default shrinks to
28% of the window, floored at 220 pixels, so the page keeps usable width.
Drag the strip on its left edge to resize it; a dragged width clamps to leave
at least 320 pixels of page (and to a 220 pixel minimum) and to the window. The
wheel scrolls the dock content while the pointer is over it, and a thumb on
the right edge shows how far the content runs. Opening, closing, or resizing
the dock shrinks or restores the page viewport like a docked browser
inspector, so the page relayouts to the strip left of the dock. The fallback
badge shifts left when the dock is on, so it stays visible.

| Tab | Content |
|---|---|
| Frame | Section headers and right-aligned counters for the window, the frame, the pipeline, and reload. |
| Elements | The picked element as pretty JSON. Click a node opener to fold it to `{...}`. |
| Ops | The outline toggle, the count per kind with a colour chip, and every operation in paint order. Click a row to outline that operation and copy its line to the clipboard. |

The dock opens on the Frame tab. The title bar holds the `Picker` toggle, the
`F12` hint, and the `X` close key. Only `X` closes the dock. The footer holds
a hint for the active tab. `o`
toggles the operation outlines and selects the Ops tab, and it does not type
while the overlay is on.

## Picking

The dock owns pointer input inside its panel. Outside the panel, page hover
and cursor feedback work normally when picking is off. The `Picker` toggle in the title bar arms the element picker: moving the cursor outlines
the innermost box under it, and the page picture stays still. The window
sends no hover, so the pixels the numbers describe do not change. A click
pins the box, opens the Ops tab, selects the operation whose centre sits in
the box, and scrolls its row into view. A click on the same box or on page
space with no box clears the pin. With the picker off, a click inside the
page reaches the page control under the cursor. The Elements tab shows the
pinned box when there is one and the hovered box otherwise. Alt+click
forwards the press, the click, and the release to the page, so a control can
still be exercised while inspecting. Closing the overlay clears the hovered
and pinned boxes and turns the picker off. It stays off when the dock reopens
until you select Picker again. The picker is off when DevTools first opens.
A new generation drops either pick when its id is gone
from `Page.Boxes()`, and clears the operation pick.

The dock hit-tests its own rows, never `Page.Boxes()`. A dock click switches
tabs, folds JSON, toggles the outlines, or picks an operation; it never
reaches the page.

## Frame

The Frame tab refreshes once per second by default. Click **Pause auto refresh**
to stop timed refreshes. Click **Refresh interval** to cycle through 5 seconds,
250 ms, and 1 second. Input still updates the controls while refresh is paused.
Elements and Ops refresh when their page or selection changes; neither tab
schedules periodic frames. These controls affect the panel, not an application
callback or an explicitly enabled background profiler.

**Sample age** identifies the runtime sample used by the panel. **Present FPS**
counts OwnFrame draws, not GPU swaps. **Repaints/sec** counts page repaints, and **Alloc/sec** reports
process allocation throughput. The **Last redraw detail** section describes the
last page redraw; its dirty counters are not ongoing work.

The Frame tab groups counters under section headers and right-aligns each
value:

| Section | Rows |
|---|---|
| WINDOW | window and page size, scroll offset, stretched, fallback, sequence |
| RENDERING | fps, tps, frame gap, frame work, draw time |
| PERFORMANCE | frame average, p95, p99, and the long-frame count |
| PIPELINE | redraws, parses, cascades, layouts, repaints, relayouts, skipped, boxes, ops, last redraw, last draw |
| LAST REDRAW DETAIL | `Template`, `Style`, `Layout`, `Paint`, and `Other` stage times, then `Dirty area`, `Dirty ops`, `Dirty regions`, and `Changed ops` |
| PACING | `Idle`, `MaxFPS`, `Present FPS`, `Presents`, `Repaints/sec`, `Alloc/sec`, `Next`, `Pace skip` |
| MEMORY | alloc per frame, Go heap, RSS, goroutine count |
| RELOAD | reloads and the last reload error |

A zero duration reads as `0.0ms`, and an empty reload error reads as `-`.
`Frame gap` is the time between Draw calls, including idle waits. `Frame work`
measures Update and Draw work with Perf enabled and excludes idle waits;
the PERFORMANCE averages and percentiles use that same work duration. A low
FPS and a gap near 250 ms are expected while an unchanged window is parked.
The panel caches its rows and pixels, refreshing metrics at 4 Hz. Input,
selection, and size changes refresh it immediately. An open dock allows idle
pacing and schedules its next metrics refresh alongside the page's deadline.
Label widths are memoized and each value is a right-aligned span, so a frame
does not rebuild a padding string per row.
Opening DevTools enables the PERFORMANCE, PIPELINE DETAIL, and MEMORY
sampling automatically. Closing it stops that sampling unless the app also
opts in with `Config.Perf`, `ownframe.WithPerf(true)`, `WindowOptions.Perf`,
or `Page.Window().SetPerf(true)`. The other rows always report. RSS reads live
bytes on Linux and Windows; on a platform without a reader it stays `-` even
with Perf on, and `GET /debug/state` omits `rss_bytes` there.

## Elements

The Elements tab prints the picked element as JSON:

```json
{
  "tag": "button",
  "id": "send",
  "action": "submit",
  "text": "Send",
  "rect": {
    "x": 24,
    "y": 96,
    "width": 120,
    "height": 40
  },
  "ops": 2
}
```

Keys, strings, numbers, and booleans take the usual syntax colours. Click a
node opener to fold it to `{...}` and click again to unfold. Text longer than
120 runes is clipped with dots.

## Operations

The first row of the Ops tab toggles the outlines, and `o` does the same
from any tab. The count section names each kind, its colour chip, and its
count, then the total. The colour names the kind:

| Kind | Colour |
|---|---|
| fill | `#1a56db` |
| stroke | `#e5484d` |
| line | `#d97706` |
| text | `#176b45` |
| image | `#7c3aed` |
| grid run | `#0891b2` |
| path | `#1a56db` (fill) / `#e5484d` (stroke) |

The paint order list shows each operation as `#N`, its kind, its bounds, and
the first characters of a text run. Clicking a row outlines that operation
in its kind colour, three pixels wide. Clicking the same row clears the
outline. Clicking a row also writes its text to the OS clipboard, both when
it selects the operation and when it clears the pick. There is no setting to
turn the write off, so keep the dock closed when the rendered text or
coordinates are sensitive.

The bounds are the op's painted box in CSS pixels, from
`replay.PaintBounds`: the same box the replay's partial repaint filter uses,
without its one-pixel slack. Op coordinates are points: divide by
`Display.PointsPerPixel` to reach CSS pixels. A text operation carries its
baseline in `Y`, so its box runs from the face ascent above the baseline to
the ink descent below it, a stroke grows by half its width, a line uses its
inward geometry and stroke width, and a grid run is the union of its
segments. Transformed ops (`XformSet`), paths (`DisplayOpPath`), and projected or
quarter-turned runs are bounded through their transformed geometry; only rotated
glyph runs without a text matrix fall back to their nominal box. `DisplayOpNoop`,
`DisplayOpUnknown`, and `DisplayOpLinkURI` paint nothing and get no outline.
A fallback page has no display list, so the tab prints `bitmap fallback` and
offers no list.

The Ops tab is the costliest of the three: it costs milliseconds per frame to
draw, so an fps or frame time read while the tab is open includes the dock's
own work. The row list is cached per `page.Probe().Generation()`, so a still page
rebuilds nothing and pays only to draw the rows and the outlines in view. Read
fps and frame time on the Frame tab.

## A custom screen

The window type-asserts `host.Inspector` on the screen it already holds:

```go
type Inspector interface {
    DevTools() bool
    SetDevTools(on bool)
    Stats() Stats
}
```

A screen without it gets no overlay and no compile change. `Stats` on that
interface is the snapshot the Frame tab prints. A page reads the same snapshot
with `page.Probe().Stats`. The window calls the inner screen. A screen that also implements
`SetDrawTime(time.Duration)` receives the window's draw time while the
overlay is on, and `Stats().LastDraw` reports it. That hook is separate from
`host.Inspector`, so the interface keeps its three methods.

## Web mode

`GET /debug/state` returns the same data as JSON when built with
`-tags ownframe_debug` and started with
`ServeOptions{InsecureAllowDebugState: true}`: `width` and `height`,
`generation`, `fallback`, `boxes`, `stats`, and `ops`. `stats` is omitted
when the screen has no inspector, and `ops` when there is no display list.
The `ops` map counts each kind and a `total`. The route is in
[web.md](web.md).

## Window debug listener

A desktop window can serve the same data without `-web`. Set
`WindowOptions.DebugAddr` to a loopback address, or pass `-debug-addr` to an
example that takes it, and build with `-tags ownframe_debug`. The window
serves `GET /debug/state` with the page counters plus the native frame ring
(`frame` with average, p95, p99, and long-frame count),
`GET /debug/devtools` with live DevTools frame, pacing, and memory telemetry,
`GET /debug/pprof/*` with the live process profiles,
`GET /debug/frame.png` with the page the window is showing as a PNG (not an OS
capture; `X-Sample-Age-Ms` gives its age; it paints a private copy of the display list taken at the last sample, so a page that replaces its list every frame still paints), and the display-list routes
`GET /debug/ops/all` (every op, optional `?limit=N` and `?noop=1`) and
`GET /debug/ops` (filtered by `?contains=` and `?y0=&y1=`, capped at 200). Each
op carries its box, its recorded overflow clip, the id of the box that owns it
and, for text, whether it has its font; `/debug/ops/all` also reports the owner-table
length and the display scale. See
[ui-rendering-and-debugging.md](ui-rendering-and-debugging.md). The address defaults to
empty, which serves nothing and costs one bool check per frame. Sampling
still follows the Perf opt-in: without `-perf` or an open dock the state
carries boxes, stats, and op counts but no runtime or frame numbers.
Non-loopback addresses are rejected.

For a heap investigation on the Loglens dashboard, run the command from the
repository root and leave the window open while pprof reads it:

```sh
go run -tags ownframe_debug ./examples/builder/loglens -perf -debug-addr 127.0.0.1:8129
go tool pprof -top http://127.0.0.1:8129/debug/pprof/heap
```

The tag is required. Without it the flag still parses but the listener is not
registered; the window only logs that the debug endpoints need
`-tags ownframe_debug`.

## Limits

There are no computed styles to show. The engine styles a document internally
and publishes no per-element reader, so the panel shows geometry and
attributes, not `font-size` or `margin`. Suppressing pointer input freezes
the page's hover and press state at their last value. Responsive pages lay out at the dock-free width, even below the native window
minimum, so CSS media queries can adapt the layout. Locked canvases retain
their configured size and fit the available view. F12 is a browser key in a wasm build, and
`Config.DevTools` or `Page.Window().SetDevTools` is the cross-platform way in.
