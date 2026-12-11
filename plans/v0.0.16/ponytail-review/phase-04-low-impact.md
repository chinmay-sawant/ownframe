# v0.0.16 - Phase 4: Low impact (Nice to have)

> **Parent:** [README.md](README.md)
> **Priority:** Low impact (Nice to have; opportunistic edge-case fixes and stdlib/boilerplate cleanup, ~`-226` lines)
> **Status:** Linux items verified (19 / 20 `[x]`, 1 `[-]` blocked on Windows host)

---

## Overview

Phase 4 collects smaller edge-case bugs, minor per-frame allocation wins, and straightforward Go 1.26 standard-library cleanups that can be batched safely alongside other work.

---

## 4.1 Minor edge cases and small speed-ups

- [x] `PNT-N01` Guard `int64` overflow in `chartNumber` for large finite floats (`components/chadcn/chart.go:242-251`, bug).
  - **What this is:** Formats summary values on `Chart` with thousand-separator commas.
  - **Problem:** For finite floats above `math.MaxInt64` (such as `1e20`), `int64(rounded)` overflows to `math.MinInt64` and renders `"-9,223,372,036,854,775,808"`.
  - **Fix:** Guard `math.Abs(rounded) <= 1e15` before converting to `int64`; otherwise format with `strconv.FormatFloat(value, 'g', -1, 64)`.
  - **If we skip it:** Charts with huge values render a negative 19-digit garbage number.
  - **Result:** Done in `components/chadcn/chart.go`; test `TestChartHugeValueDoesNotOverflow` in `components/chadcn/pnt_fix_test.go`; `make test-race` exits `0`.

- [x] `PNT-N02` Decode UTF-8 runes in `extractIdentifier` (`internal/page/draw/hover_risk.go:186-197`, bug).
  - **What this is:** Extracts a CSS class or ID name after `.` or `#` for hover-risk scoping.
  - **Problem:** `r := rune(s[end])` iterates bytes instead of runes, splitting multi-byte UTF-8 names (`.café` becomes invalid UTF-8 `"caf\xc3"`).
  - **Fix:** Use `utf8.DecodeRuneInString(s[end:])` and advance by `size`.
  - **If we skip it:** Non-ASCII class or ID names in escaping `:hover` rules produce corrupt scope strings.
  - **Result:** Done in `internal/page/draw/hover_risk.go`; test added in `internal/page/draw/hover_utf8_test.go`; `make test-race` exits `0`.

- [x] `PNT-N03` Preserve `Epoch` and guard nil `Metadata` in `element` undo helpers (`internal/element/undo_ref.go:10-35`, bug).
  - **What this is:** Attaches and reads `UndoRef{Identity, Epoch}` on `element.Node`.
  - **Problem:** Line 26 returns `UndoRef{Identity: n.UndoRef.Identity}` (dropping `Epoch`), and line 14 writes `n.Metadata["undo"]` without checking `n.Metadata == nil`.
  - **Fix:** Return `n.UndoRef, true` on line 26 and initialize `n.Metadata` if nil in `AttachUndo`.
  - **If we skip it:** Manually constructed `element.Node` values lose `Epoch` or panic on `AttachUndo`.
  - **Result:** Done in `internal/element/undo_ref.go`; test `TestAttachUndoNilMetadataKeepsEpoch` added in `internal/element/registry_test.go`; `make test-race` exits `0`.

- [x] `PNT-N04` Return `gen == 0` from `Page.Audio()` after clearing a clip (`internal/page/audio.go:34-36, 140-152`, bug).
  - **What this is:** Returns current audio bytes, content type, generation, and presence flag.
  - **Problem:** After `SetAudio(data, ct)` then `SetAudio(nil, "")`, `AudioGen()` returns `0`, but `Audio()` returns `(nil, "", 2, false)`, contradicting its doc comment ("Generation 0 and ok false mean there is no clip").
  - **Fix:** Return `nil, "", 0, false` on line 148 when `len(data) == 0`.
  - **If we skip it:** Callers checking `gen == 0` treat a cleared clip as present.
  - **Result:** Done in `internal/page/audio.go` (and `internal/page/audio_test.go`); `make test-race` exits `0`.

- [x] `PNT-N05` Nil `renderer.zoom` in `replay.Renderer.Close()` and `SetIdle()` (`internal/replay/renderer.go:60-150`, bug).
  - **What this is:** GPU and memory teardown on `replay.Renderer`.
  - **Problem:** After `DrawZoomed`, `renderer.zoom` retains a pointer to the last `*layout.Display` (`src`) and struct copy (`view`); neither `Close()` nor `SetIdle()` clears it.
  - **Fix:** Set `renderer.zoom = nil` in both `Close()` and `SetIdle()`.
  - **If we skip it:** One old `*layout.Display` stays reachable while parked or after `Close()`.
  - **Result:** Done in `internal/replay/renderer.go` (`releasePixelCaches()`); test added in `internal/replay/renderer_test.go`; `make test-race` and `make graphics-check` exit `0`.

- [x] `PNT-N06` Reject `NaN`/`Inf` from `strconv.ParseFloat` in `internal/motion` (`internal/motion/relayout.go:881`, `timeline.go:477`, bug).
  - **What this is:** CSS length and percentage parsers in `internal/motion`.
  - **Problem:** Unlike `values.go:368, 1097`, these two sites accept `NaN`/`Inf` strings.
  - **Fix:** Add `|| math.IsNaN(v) || math.IsInf(v, 0)` at both sites.
  - **If we skip it:** Malformed CSS like `NaNpx` or `Inf%` can inject `NaN` into layout overrides or timeline progress.
  - **Result:** Done in `internal/motion/relayout.go` and `internal/motion/timeline.go`; tests added in `internal/motion/easing_test.go`; `make test-race` and `make graphics-check` exit `0`.

- [x] `PNT-N07` Reuse slice capacity in `inputWatch.changed()` (`internal/window/idle.go:498-500`, speed).
  - **What this is:** Per-tick input change detector in the desktop pacing loop.
  - **Problem:** `inpututil.AppendJustPressedKeys(w.tap[:0])` and `AppendJustReleasedKeys(w.tap[:0])` discard the returned slice, keeping `w.tap` at cap 0 and reallocating on every key tap; `ebiten.AppendTouchIDs(nil)` also allocates on every active touch.
  - **Fix:** Reassign `w.tap = inpututil.AppendJustPressedKeys(w.tap[:0])` and keep a reusable `touches []ebiten.TouchID` slice on `inputWatch`.
  - **If we skip it:** Minor per-tap heap allocations in `Update()`.
  - **Result:** Done in `internal/window/idle.go`; `make test-race` and `make graphics-check` exit `0`.

- [x] `PNT-N08` Check `host.Dropper` before scanning dropped files in `dropPass` (`internal/window/drop.go:13-33`, speed).
  - **What this is:** Handles OS drag-and-drop file events each frame.
  - **Problem:** Calls `dropFiles(fsys)` (`fs.ReadDir` + `entry.Info()` on up to 32 entries) before checking `screen, ok := s.app.(host.Dropper)`.
  - **Fix:** Check `s.app.(host.Dropper)` right after `fsys == nil`.
  - **If we skip it:** Wasted filesystem syscalls when files are dropped onto screens that do not accept drops.
  - **Result:** Done in `internal/window/drop.go`; `make test-race` exits `0`.

---

## 4.2 Stdlib replacements and minor cleanup (`~-226` lines)

- [x] `PNT-N09` Replace hand-rolled endian helpers in `internal/clipboard` with `encoding/binary` (`internal/clipboard/x11_bin.go:9-28`, `x11_auth_pick.go:47,76`, lean:stdlib, `-20 lines`).
  - **What this is:** `put16`/`put32`/`get16`/`get32` and big-endian shifts.
  - **Problem:** Duplicates `binary.LittleEndian` / `binary.BigEndian` (already used in `wayland_wire.go`) and needs 4 `//nolint:gosec` comments.
  - **Fix:** Use `binary.LittleEndian` and `binary.BigEndian` directly.
  - **If we skip it:** Minor boilerplate and nolint noise.
  - **Result:** Done in `internal/clipboard/{x11_bin.go,x11_auth_pick.go,x11_const.go}`; `make lint` and `make test-race` exit `0`.

- [-] `PNT-N10` Replace hand-rolled `slices`/`cmp` helpers in `internal/uia` (`internal/uia/provider.go:186-196,237`, `snapshot.go:116-123`, `com_windows.go:304-309`, lean:stdlib, `-25 lines`).
  - **What this is:** `sameIDs`, `hasAction`, `errOr`, and `append([]T(nil), ...)` slice cloning.
  - **Problem:** Duplicates `slices.Equal`, `slices.Contains`, `cmp.Or`, and `slices.Clone`.
  - **Fix:** Use stdlib functions and delete the helpers.
  - **If we skip it:** 25 lines of boilerplate.
  - **Result:** Code landed in `internal/uia/{provider.go,snapshot.go,com_windows.go}`; `GOOS=windows GOARCH=amd64 go vet ./internal/uia/...` exits `0`. Runtime Windows test not run on Linux. **Reconsideration gate:** run `go test -race ./internal/uia` on a Windows runner (`P2-GATE-03`).

- [x] `PNT-N11` Replace hand-rolled string search/split in `internal/filepick` (`internal/filepick/pick_wsl_path_safe.go:29-49`, `pick_wsl_path.go:55-66`, lean:stdlib, `-14 lines`).
  - **What this is:** `indexOfSep`, `FieldsFunc` single-rune split, and manual prefix slicing in `uncToWSL`.
  - **Problem:** Duplicates `strings.IndexByte`, `strings.CutPrefix`, `strings.Cut`, and `strings.SplitSeq`.
  - **Fix:** Use stdlib `strings` helpers and delete `indexOfSep`.
  - **If we skip it:** Minor boilerplate.
  - **Result:** Done in `internal/filepick/{pick_wsl_path_safe.go,pick_wsl_path.go}`; `GOOS=windows GOARCH=amd64 go vet ./internal/filepick`, `make lint`, and `make test-race` exit `0`.

- [x] `PNT-N12` Replace manual slice clones and map-key sorting in `internal/atspi` and `internal/ipc` (`internal/atspi/{fake_query.go:4-22,publish.go:72-76,dbus_value.go:267-271,serve.go:342-346}`, `internal/ipc/send.go:21`, lean:stdlib, `-18 lines`).
  - **What this is:** Manual `make+copy` slice clones and `make+append+sort.Strings` loops.
  - **Problem:** Duplicates `slices.Clone` and `slices.Sorted(maps.Keys(...))`.
  - **Fix:** Replace with `slices.Clone` and `slices.Sorted(maps.Keys(...))`.
  - **If we skip it:** Minor boilerplate.
  - **Result:** Done in `internal/atspi/{fake_query.go,publish.go,dbus_value.go,serve.go}` and `internal/ipc/send.go`; `GOOS=windows GOARCH=amd64 go vet ./internal/ipc`, `make lint`, and `make test-race` exit `0`.

- [x] `PNT-N13` Trim single-caller wrappers and redundant rune checks in `internal/crash`, `internal/filepick`, and `internal/fetch` (`internal/crash/{crash.go:66-74,validate.go:39-42}`, `internal/filepick/pick_wsl_path_safe.go:18-21`, `internal/fetch/do.go:44-58`, lean:yagni + lean:shrink, `-18 lines`).
  - **What this is:** `location()` wrapper in `crash.go`, explicit control-character checks that are a strict subset of `unicode.IsControl || Zl || Zp`, and a 5-branch `errors.Is` chain in `fetch/do.go`.
  - **Problem:** Unnecessary indirection and repetitive branches.
  - **Fix:** Inline `locate()` in `Dir()`, keep only `unicode.IsControl || Zl || Zp`, and loop over the sentinel slice in `fetch/do.go`.
  - **If we skip it:** Minor readability clutter.
  - **Result:** Done in `internal/crash/{crash.go,validate.go}`, `internal/filepick/pick_wsl_path_safe.go`, and `internal/fetch/do.go`; `GOOS=windows GOARCH=amd64 go vet ./internal/crash ./internal/filepick ./internal/fetch`, `make lint`, and `make test-race` exit `0`.

- [x] `PNT-N14` Move test-only `renderTree` and `escape` out of production `ui` files (`ui/mount.go:251-261`, `ui/builder.go:617-622`, lean:delete, `-17 prod lines`).
  - **What this is:** Unexported helpers called only by `ui/builder_alloc_test.go`.
  - **Problem:** Zero production callers.
  - **Fix:** Move both helpers into `ui/builder_alloc_test.go`.
  - **If we skip it:** Minor dead-code clutter in `ui/mount.go` and `ui/builder.go`.
  - **Result:** Done in `ui/mount.go`, `ui/builder.go`, and `ui/builder_alloc_test.go`; `make lint` and `make test-race` exit `0`.

- [x] `PNT-N15` Delete duplicate `areaChartColumns` in `components/chadcn` (`components/chadcn/area_chart.go:151-157`, lean:reuse, `-7 lines`).
  - **What this is:** Byte-for-byte duplicate of `chartGroups` in `components/chadcn/chart.go:201-207`.
  - **Problem:** Two identical 7-line loops in the same package.
  - **Fix:** Call `chartGroups(options.Series)` and delete `areaChartColumns`.
  - **If we skip it:** Minor duplication.
  - **Result:** Done in `components/chadcn/area_chart.go`; `make lint` and `make test-race` exit `0`.

- [x] `PNT-N16` Delete dead `formChecker` interface in `internal/web/dom_http.go` (`internal/web/dom_http.go:47-50, 269-275`, lean:delete, `-9 lines`).
  - **What this is:** Type assertion `s.app.(formChecker)` after already asserting `s.app.(changeWriter)`.
  - **Problem:** `changeWriter` already requires `SetFormChecked`, making `formChecker` always true and its `else` branch unreachable.
  - **Fix:** Delete `formChecker` and call `writer.SetFormChecked(id, checked)` directly.
  - **If we skip it:** Dead interface and misleading branch.
  - **Result:** Done in `internal/web/dom_http.go`; `make lint` and `make test-race` exit `0`.

- [x] `PNT-N17` Deduplicate `requireOrigin` and `validPatchID` in `internal/web` (`internal/web/http_origin.go:36-49`, `tick_patch.go:665-676`, lean:reuse, `-18 lines`).
  - **What this is:** `requireOrigin` copies `sameOrigin` verbatim; `validPatchID` hand-rolls `strings.ContainsAny` already used in `dom_http.go:170`.
  - **Problem:** Duplicated validation logic that can drift.
  - **Fix:** Have `requireOrigin` call `sameOrigin(r)` after checking `Origin != ""`, and share one `validDOMID` helper.
  - **If we skip it:** Minor duplication.
  - **Result:** Done in `internal/web/http_origin.go`, `internal/web/tick_patch.go`, and `internal/web/dom_http.go`; `make lint` and `make test-race` exit `0`.

- [x] `PNT-N18` Simplify `resetTimer` and remove `LoopInterval` alias in `internal/window` (`internal/window/idle.go:643-654`, `run.go:352-356`, lean:stdlib + lean:delete, `-13 lines`).
  - **What this is:** Pre-Go-1.23 `time.Timer` channel-drain dance and 1-line `LoopInterval` synonym for `PresentInterval`.
  - **Problem:** Go 1.23+ guarantees `Timer.Stop`/`Reset` leave no stale tick, and `LoopInterval` has no distinct behavior.
  - **Fix:** Replace `resetTimer` with `t.Stop(); if d > 0 { t.Reset(d) }` and call `PresentInterval` directly.
  - **If we skip it:** Minor obsolete boilerplate.
  - **Result:** Done in `internal/window/idle.go`, `internal/window/run.go`, `internal/window/idle_test.go`, `internal/window/game_draw_test.go`, `internal/window/monitor_hz_test.go`, and `internal/window/chrome.go`; `make lint`, `make test-race`, and `make graphics-check` exit `0`.

- [x] `PNT-N19` Replace hand-rolled `abs` and `hasID` in `internal/masking`, `internal/textrun`, and `internal/viewtransition` (`internal/masking/text_shaping.go:186-192`, `internal/textrun/lines.go:104-110`, `internal/viewtransition/ownership.go:60-67`, lean:stdlib, `-22 lines`).
  - **What this is:** Hand-rolled `abs(float64)` (twice) and `hasID` linear search.
  - **Problem:** Duplicates `math.Abs` and `slices.Contains`.
  - **Fix:** Replace with `math.Abs` and `slices.Contains` (skip `ownership.go` if `PNT-L04` deletes `internal/viewtransition`).
  - **If we skip it:** Minor boilerplate.
  - **Result:** Done in `internal/masking/text_shaping.go`, `internal/textrun/lines.go`, and `internal/textrun/visual.go` (`viewtransition/ownership.go` deleted under `PNT-L04`); `make lint` and `make test-race` exit `0`.

- [x] `PNT-N20` Delegate `replay.Renderer.Close()` to `releaseIdle()` and deduplicate FNV-1a string hash (`internal/replay/renderer.go:63-104`, `internal/page/nav/history.go:15-22`, `internal/page/form/html.go:608-616`, lean:reuse, `-37 lines`).
  - **What this is:** `Renderer.Close()` repeats the cache teardown loops already in `releaseIdle()`, and `nav` + `form` carry identical 12-line zero-alloc FNV-1a string hashers.
  - **Problem:** Cache fields have to be updated in two teardown paths; minor hash duplication.
  - **Fix:** Call `releaseIdle()` from `Close()` (plus clearing `fonts`, `backdrop.close()`, and `zoom = nil`), and share one FNV-1a helper if desired.
  - **If we skip it:** Minor teardown and helper duplication.
  - **Result:** Extracted `releasePixelCaches()` shared by `Renderer.Close()` and `Renderer.SetIdle()` in `internal/replay/renderer.go` (removing unused `cornerCache.close()` in `internal/replay/corner_cache.go`, `-51 lines`). Skipped deduplicating the 12-line FNV-1a hash between `internal/page/nav` and `internal/page/form` because neither sibling package imports the other and adding a shared package for 12 lines would add unnecessary structure. `make lint`, `make test-race`, and `make graphics-check` exit `0`.

---

## Closure gates

- [x] `P4-GATE-01` Every edited Linux package passes `gofmt`, `make lint`, `make test`, `make test-race`, and `make build BUILD_P=4` (all exited `0`). Windows-only `PNT-N10` remains `[-]` under `P2-GATE-03`.
- [x] `P4-GATE-02` `make graphics-check` passes after `PNT-N05`, `PNT-N06`, `PNT-N07`, `PNT-N18`, and `PNT-N20` (exited `0`).
