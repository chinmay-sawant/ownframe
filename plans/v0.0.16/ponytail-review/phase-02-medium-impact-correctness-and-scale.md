# v0.0.16 - Phase 2: Medium impact (Should fix) - Correctness, scale, speed and tests

> **Parent:** [README.md](README.md)
> **Priority:** Medium impact (Should fix after Phase 1)
> **Status:** Linux items verified (17 / 18 `[x]`, 1 `[-]` blocked on Windows host)

---

## Overview

Phase 2 covers concurrency hazards under contention, unbounded in-memory queues and GPU textures, silent behavioral mismatches, hot-path waste, and missing regression tests for risky parsing and IME paths.

---

## 2.1 Clipboard and accessibility (`internal/clipboard`, `internal/atspi`, `internal/uia`)

- [x] `PNT-M01` Serialize concurrent X11 `Read()` calls in `xClient.pull()` (`internal/clipboard/x11_sel.go:58-86`, bug).
  - **What this is:** `pull()` stores a one-shot reply channel in `x.note` and sends `ConvertSelection`.
  - **Problem:** Two goroutines calling `clipboard.Read()` concurrently on X11 overwrite `x.note`. The first times out after `xWait` (1 s) with `ErrUnavailable`, and the second can receive the first's reply.
  - **Fix:** Serialize `pull()` with a dedicated mutex on `xClient` (separate from `x.mu` so `gotSel` cannot deadlock).
  - **If we skip it:** Concurrent X11 clipboard reads intermittently stall for 1 s and fail with `ErrUnavailable`.
  - **Result:** Done in `internal/clipboard/x11_conn.go` (`pullMu`) and `internal/clipboard/x11_sel.go`; `go test -race -count=1 ./internal/clipboard/...` and `make test-race` exit `0`.

- [x] `PNT-M02` Pass the failing `net.Conn` into `disconnect` from `liveBus.reply` (`internal/atspi/live_linux.go:439-441`, bug).
  - **What this is:** Tears down the D-Bus connection when writing a reply fails.
  - **Problem:** `b.send` does not report which `net.Conn` failed. If `readLoop` already disconnected C1 and `connect()` installed C2 before `b.connSnapshot()` runs, `reply()` disconnects the healthy C2.
  - **Fix:** Return the `net.Conn` used by `send`, or call `disconnect(conn, ...)` inside `send` on write error.
  - **If we skip it:** A transient disconnect during an incoming D-Bus call can tear down the newly reconnected bus.
  - **Result:** Done in `internal/atspi/live_linux.go` (`send` calls `disconnect(conn, ...)` directly and dead `connSnapshot()` was removed); `go test -race -count=1 ./internal/atspi/...` and `make test-race` exit `0`.

- [-] `PNT-M03` Bound `h.pending.Props` in Windows UIA `Host.queue` (`internal/uia/host_windows.go:224-241`, scale).
  - **What this is:** Coalesces accessibility `Change` updates for `eventLoop` to raise on UIA.
  - **Problem:** `h.pending.Props = append(h.pending.Props, ch.Props...)` grows without bound if `eventLoop` blocks in a slow COM call while `Publish` runs every frame, even though `raise()` (`host_windows.go:266`) discards all `Props` once `h.pending.Structure || len(h.pending.Props) > maxPropEvents` (64).
  - **Fix:** Once `h.pending.Structure` is true or `len(h.pending.Props) > maxPropEvents`, set `h.pending.Structure = true` and `h.pending.Props = nil` instead of appending.
  - **If we skip it:** A stalled screen reader or UIA client causes unbounded memory growth in `h.pending.Props`.
  - **Result:** Code landed in `internal/uia/host_windows.go` and regression test `TestQueueCollapsesPropsPastLimit` added in `internal/uia/host_race_windows_test.go`; `GOOS=windows GOARCH=amd64 go test -c ./internal/uia`, `GOOS=windows GOARCH=arm64 go test -c ./internal/uia`, and `go vet` for both Windows arches exit `0`. Runtime Windows test not run on Linux (no Windows host or `wine`). **Reconsideration gate:** run `go test -race ./internal/uia` on a Windows runner (`P2-GATE-03`).

- [x] `PNT-M04` Bound `wlSession.offers` on long-lived Wayland clipboard ownership (`internal/clipboard/wayland_datacontrol.go:205-227`, scale).
  - **What this is:** `wlSession.serve()` stays connected as long as this process owns the Wayland clipboard.
  - **Problem:** Every `wlEvDataOffr`/`wlEvOffer` event (for example primary selection changes on `s.device`) appends to `s.offers` without eviction. Line 219 also inserts `s.offers[r.u32()] = nil` without checking `r.err == nil`.
  - **Fix:** Ignore incoming `data_offer`/`offer` events once in `serve()` mode (or evict old offers on new selection), and guard `r.u32()`/`r.str()` with `r.err == nil`.
  - **If we skip it:** Long-lived clipboard ownership accumulates `s.offers` entries on every primary-selection change.
  - **Result:** Done in `internal/clipboard/wayland_datacontrol.go` (`wlMaxOffers` bound + `r.err` guard); regression test `TestWLOffersBounded` in `internal/clipboard/clipboard_regress_linux_test.go`; `make test-race` exits `0`.

---

## 2.2 Page, forms, navigation, and dirty tracking (`internal/page/...`)

- [x] `PNT-M05` Make `HasControls` handle mixed-case HTML tags so `Scan` and `ScanSingle` agree (`internal/page/form/scan.go:8-21` vs `internal/page/form/html.go:678-750`, bug).
  - **What this is:** Fast pre-filter before `Scan` walks HTML form controls; `ScanSingle` skips `HasControls`.
  - **Problem:** `HasControls` checks only all-lowercase (`"<input"`) and all-uppercase (`"<INPUT"`). Mixed-case tags like `<Input id="u">`, `<Button id="b">`, or `tabIndex="0"` make `HasControls` return `false`, so `Scan` returns `nil` while `ScanSingle` finds them.
  - **Fix:** Fold ASCII case in `HasControls` (or drop it and delegate `Scan` to `ScanSingle`, paired with `PNT-L10`).
  - **If we skip it:** Mixed-case HTML form controls vanish in `Scan` while appearing in `ScanSingle`.
  - **Result:** Done in `internal/page/form/scan.go` (mixed-case ASCII check in `HasControls` + `Scan` delegates to `ScanSingle`); test added in `internal/page/form/scan_test.go`; `make test-race` exits `0`.

- [x] `PNT-M06` Drop the redundant `HasControls` scan inside `ScanCached` (`internal/page/form/html.go:757-787`, speed).
  - **What this is:** Memoizes form-control scan results per HTML body hash.
  - **Problem:** On every cache miss, lines 769-771 run `HasControls(source)` (up to 10 `strings.Contains` scans over the entire HTML) and then unconditionally run `ScanSingle(source)` even when `has == false`.
  - **Fix:** Derive `has = len(spans) > 0 || buttons` from the single `ScanSingle` pass (or gate `ScanSingle` on `has` after `PNT-M05`).
  - **If we skip it:** Every cache miss on large HTML pages pays up to 10 wasted full-string scans.
  - **Result:** Done in `internal/page/form/html.go`; `go test -race -count=1 ./internal/page/form` and `make test-race` exit `0`.

- [x] `PNT-M07` Hit-test `DisplayOpLinkURI` in reverse paint order in `linkTargetAt` (`internal/page/nav.go:208-222`, bug).
  - **What this is:** Finds the link URL under a click coordinate.
  - **Problem:** Loops forward (`for i := range d.Ops`) and returns the first match. When a modal or popover link overlaps a background link, clicking the overlap opens the occluded background link instead of the topmost painted link.
  - **Fix:** Iterate in reverse (`for i := len(d.Ops) - 1; i >= 0; i--`).
  - **If we skip it:** Clicking a link inside an overlay positioned over another link opens the wrong URL.
  - **Result:** Done in `internal/page/nav.go`; `go test -race -count=1 ./internal/page` and `make test-race` exit `0`.

- [x] `PNT-M08` Cap `nav.History.past` and clear truncated forward entries (`internal/page/nav/history.go:64-68`, scale).
  - **What this is:** Stores full HTML `Entry` values for `Back`/`Forward` navigation.
  - **Problem:** `Push` appends to `h.past` with no cap, retaining up to `MaxBytes` (8 MiB) per navigation forever. Slicing `h.past[:h.at+1]` also leaves discarded `Entry.HTML` strings pinned in the backing array.
  - **Fix:** Cap history length (for example 64 or 128 entries) and call `clear(h.past[h.at+1:])` before truncating.
  - **If we skip it:** Long-running multi-screen desktop apps accumulate unbounded HTML history in memory.
  - **Result:** Done in `internal/page/nav/history.go` (`MaxEntries = 128` with monotonic `base` offset so `Doc()`/`At()`/`GoTo()` indexes stay stable, plus `clear()` on truncated entries); test `TestHistoryCapKeepsDocIndexesStable` in `internal/page/nav/history_cap_test.go`; `make test-race` exits `0`.

- [x] `PNT-M09` Clear `dirty.Tracker.last` when replacing document source (`internal/page/dirty/tracker.go:10, 50-57`, scale).
  - **What this is:** Remembers the previous bounding rect per element ID for `MarkDirty(id)`.
  - **Problem:** `Note(id, r)` inserts into `d.last`, and `Take` clears `d.Pending`, but nothing ever clears `d.last`, even on `Load` or `ReplaceHTML`.
  - **Fix:** Add `Reset()` on `dirty.Tracker` that calls `clear(d.last)` and invoke it when document source is replaced.
  - **If we skip it:** Dynamic element IDs and navigated pages leak map entries for the lifetime of the `Page`.
  - **Result:** Done in `internal/page/dirty/tracker.go` and `internal/page/render.go` (`invalidateSourceState`); test `TestTrackerReset` in `internal/page/dirty/tracker_reset_test.go`; `make test-race` exits `0`.

---

## 2.3 Window and web (`internal/window`, `internal/web`)

- [x] `PNT-M10` Deallocate `zoomLayer` GPU texture on `disposeSurfaces` and when zoom returns to 100% (`internal/window/zoom.go:36-52`, `internal/window/game.go:318-332`, scale).
  - **What this is:** Offscreen Ebiten image allocated by `beginZoomedFrame` when page zoom != 100%.
  - **Problem:** `disposeSurfaces()` deallocates every other window image but omits `s.zoomLayer`. Returning zoom to 100% (`zoom.go:39-43`) clears `s.zoomDst` while keeping `s.zoomLayer` allocated on the GPU for the rest of the session.
  - **Fix:** Deallocate and nil `s.zoomLayer` in `disposeSurfaces()`, and deallocate it in `beginZoomedFrame` when `zoom == 1`.
  - **If we skip it:** Every zoomed window leaks a full-viewport GPU texture on shutdown and holds VRAM after zooming back to 100%.
  - **Result:** Done in `internal/window/zoom.go` and `internal/window/game.go`; test added in `internal/window/zoom_draw_test.go`; `make test-race` and `make graphics-check` exit `0`.

- [x] `PNT-M11` Add IME cancel-while-composing regression test (`internal/window/ime_desktop_test.go:61-65`, missing-test).
  - **What this is:** Desktop IME unit tests for preedit clearing.
  - **Problem:** The existing test calls `s.imeDrop()` directly instead of `s.imeCancelSession()` or changing `FocusID` via `s.imeUpdate()` while `composing == true`, which hid `PNT-H15`.
  - **Fix:** Add a test that enters preedit via `s.imePreedit(...)`, triggers `s.imeCancelSession()` / focus change, and asserts `s.ime.composing == false` and `app.text == ""`.
  - **If we skip it:** Regressions in IME focus-change cancellation pass CI silently.
  - **Result:** Done in `internal/window/ime_desktop_test.go` (verified failing before `PNT-H15` and passing after); `go test -race -count=1 ./internal/window/...` and `make test-race` exit `0`.

- [x] `PNT-M12` Reset `s.hover.batched` on error path in batched `Update()` (`internal/window/update.go:127-136`, bug).
  - **What this is:** Clears `s.hover.batched` on panic (via `defer` at line 99) or on normal flush (line 113).
  - **Problem:** On a stage error (lines 131-135), `Update()` sets `batched = false` and calls `s.endBatchQuiet(batcher)` without resetting `s.hover.batched = false`; because `batched` is now `false`, the `defer` skips clearing it.
  - **Fix:** Set `s.hover.batched = false` alongside `batched = false` on line 132.
  - **If we skip it:** Any caller or test recovering from an `Update()` stage error carries stale hover-batch state into the next frame.
  - **Result:** Done in `internal/window/update.go`; regression test added in `internal/window/batching_test.go`; `make test-race` and `make graphics-check` exit `0`.

- [x] `PNT-M13` Collapse four HTML source scans in `tickOnce` into one single-pass indexer (`internal/web/tick_loop.go:160-166`, `internal/web/tick_patch.go:352-531`, speed, `-55 lines`).
  - **What this is:** Refreshes `patchStyleIDs`, `patchGeometryIDs`, `patchContainers`, and `patchTextIDs` whenever `source != s.patchSource`.
  - **Problem:** `inlineWidthIDs`, `inlineGeometryIDs`, `containerIDs`, and `sourceTextByID` each walk the entire executed HTML string from byte 0 with near-identical `parseTag` loops.
  - **Fix:** Combine the four scans into one single-pass `indexPatchSource(source)` function returning all four maps.
  - **If we skip it:** 4x HTML parsing cost on every redraw of a ticking `-web` page plus duplicated tag-scanning loops.
  - **Result:** Done in `internal/web/tick_patch.go`, `internal/web/tick_loop.go`, and `internal/web/tick_patch_test.go` (`+74/-163` lines in `tick_patch.go`); `make test-race` exits `0`.

---

## 2.4 Frame, backdrop, masking, pagetest, and components (`internal/frame`, `internal/backdrop`, `internal/masking`, `pagetest`, `components/chadcn`)

- [x] `PNT-M14` Use pixel rest band for margin and padding springs (`internal/frame/spring.go:97-102`, bug/speed).
  - **What this is:** Default rest-threshold selection per spring channel.
  - **Problem:** `Channel.config()` assigns `pixelDelta = 0.05, pixelSpeed = 0.5` to `SpringX/Y/Rotate/Width/Height/SkewX/SkewY`, but omits `SpringMarginTop..SpringPaddingLeft`. Those 8 CSS-pixel channels fall back to `unitDelta = 0.001, unitSpeed = 0.01`, staying awake long after movement drops below `layoutEpsilon = 0.01` px.
  - **Fix:** Include `c >= SpringMarginTop && c <= SpringPaddingLeft` (or `_, isLayout := c.layoutDim(); isLayout`) in the pixel-band check.
  - **If we skip it:** Margin and padding springs keep waking frames and delaying idle park after movement is invisible.
  - **Result:** Done in `internal/frame/spring.go`; test added in `internal/frame/spring_test.go`; `go test -race -count=1 ./internal/frame`, `make test-race`, and `make graphics-check` exit `0`.

- [x] `PNT-M15` Add direct unit tests and case-insensitive units for `backdrop.Parse` (`internal/backdrop/filter.go:1-113`, missing-test).
  - **What this is:** Shared CSS `backdrop-filter` parser used by both GPU (`internal/replay`) and CPU (`internal/bitmap`) paths.
  - **Problem:** `internal/backdrop` has zero `*_test.go` files and `backdrop.Parse` has no direct tests anywhere in the repo. Uppercase units like `blur(10PX)` currently fail because `strings.HasSuffix(value, "px")` is case-sensitive.
  - **Fix:** Lowercase units in `parseLength` and add `internal/backdrop/filter_test.go` covering valid, clamped, case-variant, `NaN`/`Inf`, negative, and malformed inputs.
  - **If we skip it:** Regressions in `backdrop-filter` parsing go undetected across both GPU and CPU renderers.
  - **Result:** Done in `internal/backdrop/filter.go` (`strings.EqualFold`) and `internal/backdrop/filter_test.go`; `go test -race -count=1 ./internal/backdrop` and `make graphics-check` exit `0`.

- [x] `PNT-M16` Remove `[]rune` allocations in `LeadingAutospaceGap` (`internal/masking/text_shaping.go:179-181`, speed).
  - **What this is:** Hot-path helper called between adjacent text ops during both replay and bitmap text painting.
  - **Problem:** `[]rune(prev.Text)` and `[]rune(cur.Text)` allocate two full rune slices per call just to inspect the last and first rune.
  - **Fix:** Use `last, _ := utf8.DecodeLastRuneInString(prev.Text)` and `first, _ := utf8.DecodeRuneInString(cur.Text)`.
  - **If we skip it:** Unnecessary heap allocations per text op on pages using `text-autospace`.
  - **Result:** Done in `internal/masking/text_shaping.go`; `go test -race -count=1 ./internal/masking`, `make test-race`, and `make graphics-check` exit `0`.

- [x] `PNT-M17` Guard empty ID in `pagetest.BoxByID` and nil page in `pagetest.Click` / `ClickAction` (`pagetest/box.go:6-8`, `pagetest/click.go:10-25`, bug).
  - **What this is:** Test helpers for locating and clicking elements on an `ownframe.Page`.
  - **Problem:** `BoxByID` does not reject `id == ""` (unlike `BoxByAction`), so `BoxByID(p, "")` matches the last anonymous box on the page. `Click(ctx, nil, "id")` and `ClickAction(ctx, nil, "act")` also return `ErrNoBox` instead of `ErrNilPage`, contradicting `Type(ctx, nil, "x")` and `ErrNilPage`'s doc comment.
  - **Fix:** Return `ownframe.Box{}, false` when `id == ""` in `BoxByID`, and check `if p == nil { return ErrNilPage }` at the top of `Click` and `ClickAction`.
  - **If we skip it:** Tests with an accidentally empty ID variable silently click a random anonymous box, and nil-page checks return the wrong sentinel.
  - **Result:** Done in `pagetest/box.go` and `pagetest/click.go`; test `TestEmptyIDAndNilPageGuards` in `pagetest/box_test.go`; `make test-race` exits `0`.

- [x] `PNT-M18` Reject non-finite `Min`/`Max`/`Step` in `chadcn.Slider` (`components/chadcn/slider.go:88-98`, bug).
  - **What this is:** `sliderRange` normalizes `SliderOptions.Min`, `Max`, and `Step` before computing fill width and clamping values.
  - **Problem:** `maximum <= minimum` and `step <= 0` evaluate to `false` for `NaN`, so `SliderOptions{Min: math.NaN()}` or `Step: math.NaN()` flows into `ui.Percent(NaN)` and breaks `ui.Render`.
  - **Fix:** Guard with `!finite(minimum)`, `!finite(maximum)`, and `!finite(step)` (reusing `finite` from `components/chadcn/scrollbar.go:240`).
  - **If we skip it:** Any computed `NaN` bound or step breaks rendering of the entire `ui.View` instead of falling back to defaults.
  - **Result:** Done in `components/chadcn/slider.go`; test `TestSliderNonFiniteRangeFallsBack` in `components/chadcn/pnt_fix_test.go`; `make test-race` exits `0`.

---

## Closure gates

- [x] `P2-GATE-01` All 17 Linux items land with unit/race tests and pass `gofmt`, `make lint`, `make test`, `make test-race`, and `make build BUILD_P=4` (all exited `0`). Windows-only `PNT-M03` remains `[-]` under `P2-GATE-03`.
- [x] `P2-GATE-02` `make graphics-check` passes after `PNT-M10`, `PNT-M12`, `PNT-M14`, `PNT-M15`, and `PNT-M16` (exited `0`).
- [ ] `P2-GATE-03` Windows-only item `PNT-M03` passes `GOOS=windows GOARCH=amd64 go vet ./internal/uia` locally (exited `0`), and requires `go test -race ./internal/uia` on a Windows runner before flipping `PNT-M03` to `[x]`.
