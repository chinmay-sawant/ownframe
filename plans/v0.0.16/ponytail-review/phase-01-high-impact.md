# v0.0.16 - Phase 1: High impact (Must fix)

> **Parent:** [README.md](README.md)
> **Priority:** High impact (Must fix before lower-priority refactors)
> **Status:** Open (0 / 21 `[x]`)

---

## Overview

Phase 1 covers every confirmed crash, panic, resource leak, security bypass, data/state corruption bug, and severe UI or server stall found across the Go packages outside `examples/`.

---

## 1.1 Clipboard and accessibility (`internal/clipboard`, `internal/atspi`)

- [ ] `PNT-H01` Guard nil `x.wait` map in `xClient.round` after X11 disconnect (`internal/clipboard/x11_loop.go:35-44`, bug).
  - **What this is:** `round()` registers a reply channel in `x.wait[seq]` under `x.mu` before writing an X11 request.
  - **Problem:** `x.fail()` (`x11_loop.go:16`) sets `x.wait = nil`. If the X11 connection dies after `xOpen()` returns and another goroutine calls `round()`, `x.wait[seq] = ch` panics with `assignment to entry in nil map`.
  - **Fix:** Inside `x.mu.Lock()` in `round()`, check `if x.wait == nil { x.mu.Unlock(); return nil, ErrX11 }` before writing to the map.
  - **If we skip it:** Any X11 disconnect racing a clipboard read or write crashes the process.
  - **Proof:** Unit test in `internal/clipboard` calling `round()` after `fail()` under `go test -race ./internal/clipboard`.

- [ ] `PNT-H02` Close queued `SCM_RIGHTS` file descriptors when `wlConn` closes (`internal/clipboard/wayland_wire.go:76-78, 160-187`, bug).
  - **What this is:** Wayland `ReadMsgUnix` wraps received pipe FDs with `os.NewFile` in `w.fds`, and `wlConn.close()` shuts down the socket.
  - **Problem:** `wlConn.close()` only closes `w.c` and never closes unpopped `*os.File` entries still sitting in `w.fds`. If a `wlEvSend` FD arrives right before `wlEvCancel` or before `wlNativeWrite`/`wlNativeClear` closes `old.conn`, those FDs leak until GC finalization.
  - **Fix:** Drain and close all remaining `w.fds` when `serve()` exits and on `wlConn.close()` (synchronized with `takeFDs`/`popFD`), and nil `w.fds[0]` in `popFD()` so closed pointers are not retained.
  - **If we skip it:** Unpopped paste pipe FDs stay open, stalling the pasting peer until timeout and leaking file descriptors.
  - **Proof:** Unit test verifying queued FDs in `wlConn.fds` are closed when `wlConn.close()` runs.

- [ ] `PNT-H03` Reject negative length/padding in `wlReader.str()` on 32-bit Linux (`internal/clipboard/wayland_wire.go:207-216`, bug).
  - **What this is:** Decodes a length-prefixed Wayland string from an incoming event body.
  - **Problem:** `n := int(r.u32())` and `pad := (n + wlPadMask) &^ wlPadMask`. On 32-bit Linux (`386`/`arm`), any `uint32 >= 0x80000000` wraps `n` and `pad` negative, passes `pad > len(r.b)`, and panics on `r.b[:n]`.
  - **Fix:** Check `if r.err != nil || n < 0 || pad < 0 || pad > len(r.b)`.
  - **If we skip it:** A malformed Wayland event crashes 32-bit Linux builds.
  - **Proof:** Unit test feeding a `0x80000000` string length to `wlReader.str()`.

- [ ] `PNT-H04` Cap `GlobalSize` allocation on Windows clipboard read (`internal/clipboard/clipboard_windows_read.go:31-38`, scale).
  - **What this is:** Reads `CF_UNICODETEXT` from the Windows clipboard by allocating a `[]uint16` of length `GlobalSize(h) / 2`.
  - **Problem:** Unlike Linux (`maxWLOut = 16 MiB`, `wlReadLimit = 32 MiB`), Windows places no upper bound on `n`. A huge clipboard payload from another app triggers an unbounded `make([]uint16, int(n/2))` allocation and can OOM the app.
  - **Fix:** Reject `n > maxWinClipBytes` (matching Linux's 32 MiB limit) and unlock before returning `"", false`.
  - **If we skip it:** Reading a very large Windows clipboard entry can OOM the process.
  - **Proof:** Unit test for the size-guard helper plus `GOOS=windows go vet ./internal/clipboard`.

- [ ] `PNT-H05` Return empty text at boundaries in AT-SPI `GetTextBeforeOffset` and `GetTextAfterOffset` (`internal/atspi/serve.go:828-846`, bug).
  - **What this is:** AT-SPI `Text` boundary navigation returning the token before or after a rune offset.
  - **Problem:** Line 827 computes `chunk, start, end := textChunk(text, offset, granularity)` first. At offset `0` on `"one two three"`, `GetTextBeforeOffset` skips `if pos >= 0` and returns `("one", 0, 3)` instead of `("", 0, 0)`. At the last word `"three"`, `GetTextAfterOffset` skips `if pos < n` and returns `("three", 8, 13)` instead of `("", 13, 13)`.
  - **Fix:** Add `else { chunk, start, end = "", 0, 0 }` for `GetTextBeforeOffset` and `else { chunk, start, end = "", n, n }` for `GetTextAfterOffset`.
  - **If we skip it:** Screen readers like Orca querying before the start or after the end of a field repeat the boundary word instead of getting empty text.
  - **Proof:** Boundary unit tests in `internal/atspi/serve_test.go` at offset 0 and end-of-string.

---

## 1.2 Rendering, masking, bitmap, and motion (`internal/masking`, `internal/bitmap`, `internal/motion`, `internal/render`)

- [ ] `PNT-H06` Enforce `PixelsTooBig` before decoding CSS `mask-image` assets (`internal/masking/mask_validate.go:37-47`, `internal/masking/mask_layer.go:35-42`, risk).
  - **What this is:** Validation and pixel decoding for CSS `mask-image` shared by both CPU (`bitmap`) and GPU (`replay`) painters.
  - **Problem:** `validateSources` calls `image.DecodeConfig` and discards `cfg` without checking `PixelsTooBig(cfg.Width, cfg.Height)`. `maskLayerPixels` then calls `image.Decode` directly with no size guard, unlike `DecodeImage` (`image_decode.go:27-31`). A small crafted PNG claiming 30,000 x 30,000 pixels passes validation and allocates ~3.6 GB during decode.
  - **Fix:** Check `cfg.Width <= 0 || cfg.Height <= 0 || PixelsTooBig(cfg.Width, cfg.Height)` in both `validateSources` and before `image.Decode` in `maskLayerPixels`.
  - **If we skip it:** Any untrusted or malformed `mask-image` PNG/JPEG can OOM the process even though `MaxImagePixels` already exists in the same package.
  - **Proof:** Regression test in `internal/masking` feeding an oversized PNG header to `validateSources` and `maskLayerPixels`.

- [ ] `PNT-H07` Guard nil display and fix zoomed overflow-clip math in `bitmap.Viewport` (`internal/bitmap/viewport.go:12-36`, bug).
  - **What this is:** Software viewport renderer used for scrolled and zoomed bitmap painting.
  - **Problem:** Line 13 dereferences `*d` with no nil check (unlike `bitmap.Paint` at `bitmap.go:19`), panicking on `nil`. Also, when `zoom != 1` and `rect.Min != (0,0)`, lines 22-27 scale `m.E, m.F` by `zoom` before subtracting `rect.Min / pxPerPt`, while lines 29-35 subtract `rect.Min / pxPerPt` before multiplying by `zoom`. At `zoom = 2.0` and `rect.Min.Y = 100`, overflow clips drift by 100 px relative to painted elements. `zoom <= 0` or `NaN` is also unchecked.
  - **Fix:** Guard `if d == nil || zoom <= 0 || math.IsNaN(zoom)` at entry, and scale `cx, cy` by `zoom` before subtracting `rect.Min / pxPerPt` to match `m.E, m.F`.
  - **If we skip it:** Zoomed and scrolled bitmap renders clip content in the wrong location, and a nil display crashes.
  - **Proof:** Unit test in `internal/bitmap` covering `Viewport(nil, ...)` and a zoomed scrolled overflow clip.

- [ ] `PNT-H08` Fix vertical single-keyword `mask-position` axes and reject `NaN%`/`Inf%` (`internal/masking/mask_values.go:46-70, 150-155`, bug).
  - **What this is:** CSS `mask-position` value parser.
  - **Problem:** For 1-token values, `maskPosition` calls `parseMaskPosPair(parts[0], "50%")`. `mask-position: bottom` puts `1.0` on X and `50%` on Y, placing the mask at right-center instead of center-bottom. Same bug for `top` (left-center) and swapped 2-token pairs like `top left`. Also `cssLength`'s `%` branch omits `math.IsNaN`/`math.IsInf` checks (unlike `cssNumber` at line 172).
  - **Fix:** Route 1-token `"top"`/`"bottom"` to `("50%", parts[0])`, swap 2-token pairs when token 0 is vertical and token 1 is horizontal, and reject `NaN`/`Inf` in `cssLength`'s `%` branch.
  - **If we skip it:** `mask-position: top` and `mask-position: bottom` render in the wrong quadrant, and `NaN%` slips past validation.
  - **Proof:** Unit tests in `internal/masking` for `top`, `bottom`, `top left`, `NaN%`, and `Inf%`.

- [ ] `PNT-H09` Preserve explicit first stop in CSS `linear()` easing and reject non-finite numbers (`internal/motion/easing.go:98, 122, 198-218`, bug).
  - **What this is:** CSS timing-function parser for `@keyframes` and `transition`.
  - **Problem:** `parseLinearStops` unconditionally overwrites `positions[0] = 0` without checking `if !set[0]`, clobbering author-supplied stops like `linear(0 25%, 1 75%)`. `steps(4, START)` falls through to `"end"` because line 98 does not lowercase `v[1]`. `commaNumbers` and `parseLinearStops` also accept `NaN`/`Inf` floats.
  - **Fix:** Guard `if !set[0] { positions[0], set[0] = 0, true }`, lowercase `pos` in `steps()`, and reject `NaN`/`Inf` in `commaNumbers` and `parseLinearStops`.
  - **If we skip it:** `linear()` curves with a non-zero first stop animate along the wrong curve, and `NaN` timing values poison animation progress.
  - **Proof:** Unit tests in `internal/motion/easing_test.go` for `linear(0 25%, 1 75%)`, `steps(4, START)`, and `NaN`/`Inf` inputs.

- [ ] `PNT-H10` Forward `RetainState`/`CullWindow` in `DisplayListState` and align `Cache` nil guards (`internal/render/display.go:41`, `cache_edit.go:138-152`, `cache_relayout.go:20-39`, bug).
  - **What this is:** Core layout entry points in `internal/render`.
  - **Problem:** `DisplayListState` calls `layout.DisplayListOptions` with only `Images: state.Images`, silently dropping `state.RetainState` and `state.CullWindow`. Meanwhile `Cache.RelayoutFor` omits the `ctx == nil` guard used by sibling methods, and `Cache.Relayout` omits the `c.styled == nil` guard present in `Cache.RelayoutFor`.
  - **Fix:** Forward `RetainState: state.RetainState, CullWindow: state.CullWindow` in `DisplayListState`, and check both `ctx == nil` and `c.styled == nil` in both `Relayout` and `RelayoutFor`.
  - **If we skip it:** `DisplayListState` callers silently lose viewport culling and retained layout state, and nil contexts or empty caches fail inconsistently.
  - **Proof:** Unit tests in `internal/render` verifying forwarded options and nil `ctx`/styled guards.

---

## 1.3 Page, element registry, and source guards (`internal/page`, `internal/element`)

- [ ] `PNT-H11` Stop `PatchElements` from clearing unrelated `formDirty` and missing removed controls (`internal/page/patch.go:420-463`, bug).
  - **What this is:** Batch DOM patcher that tries to skip full template re-execution on trailing `RedrawIfChanged`.
  - **Problem:** Two bugs: (1) If a handler calls `SetValue` or mutates `p.data` in place (relying on `p.formDirty == true`) and also calls `PatchElements` for a non-structural badge edit, `PatchElements` calls `clearFormDirty(p)` and drops the data/form update on the next `Redraw`. (2) If a structural `PatchElements` removes an `<input>` via `InnerHTML: ""`, `editsTouchFormControls` only scans the new `InnerHTML`, returns `false`, and clears `formDirty`. Singular `PatchElement` (`patch.go:151-153`) never clears `formDirty` and marks dirty on any structural edit, so 1-element `PatchElements` and `PatchElement` disagree.
  - **Fix:** Remove `clearFormDirty(p)` from `PatchElements` and mark `formDirty` on any structural edit, matching `PatchElement`.
  - **If we skip it:** Handlers mixing data/form changes with `PatchElements`, or removing inputs via `InnerHTML`, silently lose updates or leave stale form controls on screen.
  - **Proof:** Unit tests in `internal/page` mixing `SetValue` + `PatchElements` and removing an `<input>` with `InnerHTML: ""`.

- [ ] `PNT-H12` Remove disposed keys from `Registry.order` in `internal/element` (`internal/element/registry_retain.go:24-35`, `internal/element/registry.go:35-44`, bug/scale).
  - **What this is:** `element.Registry` tracks insertion order in `r.order []string` alongside `r.nodes map[string]*Node`.
  - **Problem:** `Dispose(key)` deletes `key` from `r.nodes` but leaves `key` in `r.order`. Calling `GetOrCreate("row-1", "div")`, then `Dispose("row-1")`, then `GetOrCreate("row-1", "div")` appends `"row-1"` a second time, causing `r.All()` to return the same `*Node` twice. Churning lists also leak `r.order` without bound.
  - **Fix:** Remove `key` from `r.order` inside `Dispose`.
  - **If we skip it:** Re-created element keys duplicate in `Registry.All()`, and transient lists leak memory in `r.order`.
  - **Proof:** Unit test in `internal/element` asserting `All()` has length 1 after `GetOrCreate -> Dispose -> GetOrCreate`.

- [ ] `PNT-H13` Fix `CheckDOM` depth-guard bypass on unmatched close tags (`internal/page/source/dom.go:13-55`, risk).
  - **What this is:** Pre-parse `MaxDOMDepth` (256) guard (`GEN-29`) preventing adversarial HTML from overflowing the stack during layout recursion.
  - **Problem:** Any close tag (`lines 30-35`) unconditionally decrements `depth` without checking whether it matches an open tag. Input `strings.Repeat("<div>", 200) + strings.Repeat("</span>", 200) + strings.Repeat("<div>", 200)` reports max depth 200 and passes `CheckDOM`, while the HTML5 parser ignores unmatched `</span>` and builds a 400-deep `<div>` tree.
  - **Fix:** Track open tag byte spans in a fixed-size stack `[MaxDOMDepth][2]int` (zero heap allocations) and only pop when the close tag matches an open element on the stack.
  - **If we skip it:** Untrusted or expanded templates can bypass `MaxDOMDepth` and crash the process with an unrecoverable stack overflow.
  - **Proof:** Regression test in `internal/page/source` asserting the 200-open / 200-mismatched-close / 200-open payload is rejected.

- [ ] `PNT-H14` Check `maxBytes` before lowercasing `data:image/` URLs in `ImageSrc` (`internal/page/source/asset.go:57-77`, risk/scale).
  - **What this is:** Allowlist and size cap (`MaxDataImageBytes`, `GEN-30`) for image `src` attributes.
  - **Problem:** Line 67 runs `strings.HasPrefix(strings.ToLower(src), "data:image/")` before line 70 checks `len(src) > maxBytes`. A 50 MB `data:image/...` string allocates a 50 MB lowercase copy on the heap before rejection, and every valid 1 MB data URL allocates a 1 MB copy on every resolve.
  - **Fix:** Check `len(src) > maxBytes` first, then compare only the 11-byte prefix with `len(src) >= len("data:image/") && strings.EqualFold(src[:len("data:image/")], "data:image/")`.
  - **If we skip it:** Oversized data URLs cause heap spikes before the size cap runs, and valid data URLs churn memory on every resolve.
  - **Proof:** Unit/alloc test in `internal/page/source` checking `ImageSrc` on oversized and mixed-case `DATA:IMAGE/png;base64,...` strings.

---

## 1.4 Window and web server (`internal/window`, `internal/web`)

- [ ] `PNT-H15` Clear IME composing state and preedit text in `imeCancelSession` (`internal/window/ime_session.go:11-16`, `internal/window/ime_desktop.go:38-43`, bug).
  - **What this is:** Cancels Ebiten's `textinput.Composer` when focus moves to another field or Escape cancels composition.
  - **Problem:** `imeCancelSession()` resets `s.ime.field` and `s.ime.last`, but never calls `s.imeDrop()` and never sets `s.ime.composing = false`. Blurring a field mid-composition leaves stale preedit text painted on the page, and `s.ime.composing` stays `true`, causing `imeResize()` (`ime_session.go:78`) to return early on subsequent layout moves.
  - **Fix:** Call `s.imeDrop()` inside `imeCancelSession()` before clearing `s.ime.field` and `s.ime.last` (ensuring `s.ime.composing = false`).
  - **If we skip it:** Desktop IME users who blur a field mid-composition keep stuck preedit text and broken candidate-window positioning.
  - **Proof:** Regression test in `internal/window/ime_desktop_test.go` (paired with `PNT-M11`).

- [ ] `PNT-H16` Parse CSS property names in `inlineWidthIDs` instead of substring matching `"width"` (`internal/web/tick_patch.go:464-495`, bug).
  - **What this is:** Scans executed HTML for elements carrying an inline CSS `width` property so `-web` tick patches only rewrite progress bars that already declare `width`.
  - **Problem:** Line 485 checks `strings.Contains(strings.ToLower(a.value), "width")` instead of parsing declarations like `hasInlineGeometry` right below it. Any leaf element with `style="border-width: 1px"`, `min-width`, `max-width`, `outline-width`, or `stroke-width` gets added to `patchStyleIDs` and has its entire inline `style` overwritten with `"width:NN.N%"` on the next tick.
  - **Fix:** Split `a.value` on `";"` and check `strings.TrimSpace(strings.ToLower(prop)) == "width"` via `strings.Cut(decl, ":")`.
  - **If we skip it:** Any `-web` preview leaf element using `border-width`, `min-width`, or `max-width` inline CSS gets its styling corrupted during tick updates.
  - **Proof:** Unit test in `internal/web` asserting `border-width: 1px` and `min-width: 10px` are excluded from `inlineWidthIDs`.

- [ ] `PNT-H17` Release `s.mu` before socket writes in all six remaining `-web` POST handlers (`internal/web/input_http.go:18-48`, `input_key_http.go:112-149`, `input_wheel_http.go:36-54`, `viewport.go:51-71`, `dom_http.go:199-293`, scale).
  - **What this is:** Mutating HTTP handlers `/type`, `/backspace`, `/key`, `/wheel`, `/hover`, and `/change`.
  - **Problem:** All six handlers use `defer s.mu.Unlock()` and write HTTP responses (`http.Redirect`, `w.WriteHeader`, `http.Error`) while still holding `s.mu`. `TestHandlersReleaseLockBeforeSocketWrite` (`slow_writer_test.go:36-87`) enforces releasing `s.mu` before socket writes because `http.Server.WriteTimeout` is 0, but those six routes were omitted from the test table.
  - **Fix:** Call `s.mu.Unlock()` explicitly before writing the response in all six handlers (matching `click_http.go:126` and `page_http.go:55`), and add all six routes to `TestHandlersReleaseLockBeforeSocketWrite`.
  - **If we skip it:** One slow or stalled client on any of those six routes freezes the 60 Hz tick loop and blocks every other browser request.
  - **Proof:** Expanded `TestHandlersReleaseLockBeforeSocketWrite` under `go test -race ./internal/web`.

- [ ] `PNT-H18` Add negative caching and move `powershell.exe` probe off the mutex in `wslgHostWorkareaLocked` (`internal/window/placement.go:1248-1273`, scale).
  - **What this is:** Queries Windows screen working areas on WSLg by running `powershell.exe` with an inline C# `Add-Type` script.
  - **Problem:** `cmd.Output()` runs synchronously (500 ms to 2 s) while holding the `manualMax` mutex on the window loop. If `matchHostWorkarea` returns `false` (for example on scaled monitor geometry), lines 1252-1256 fall through and spawn `powershell.exe` again on every call instead of honoring `hostWorkareaCacheTime`.
  - **Fix:** Treat a recent `manualMax.hostAreasAt` timestamp as a cache hit even when `matchHostWorkarea` returns `false`, and run the PowerShell probe outside the mutex (or asynchronously with cached fallback, matching `minimizeWSLg`).
  - **If we skip it:** WSLg users with unmatched monitor dimensions hit repeated multi-hundred-millisecond UI freezes while maximizing or dragging windows.
  - **Proof:** Unit test in `internal/window` verifying a negative cache hit does not re-invoke the probe within `hostWorkareaCacheTime`.

---

## 1.5 Template compiler (`cmd/ownframegen`)

- [ ] `PNT-H19` Break recursion cycles in `pkgTypes.resolveNameIn` (`cmd/ownframegen/gotmpl.go:257-290`, bug).
  - **What this is:** Resolves defined non-struct types (`pt.named`, `pt.extNamed`) by recursing into `resolveExprIn`.
  - **Problem:** Unlike `lookupStructField` (line 305), `resolveNameIn` tracks no visited set. Any recursive named type in `bindDir` (such as `type JSON map[string]JSON` or `type Nodes []*Nodes`) overflows the stack and crashes `ownframegen`.
  - **Fix:** Thread a `visited map[string]bool` through `resolveExprIn`/`resolveNameIn` and return `&goTypeInfo{kind: tkUnknown}` when a name is already on the stack.
  - **If we skip it:** Running `ownframegen -bind` against any package containing a recursive slice, map, or pointer type crashes the generator.
  - **Proof:** Unit test in `cmd/ownframegen` compiling a template against a package with `type JSON map[string]JSON`.

- [ ] `PNT-H20` Fix `range` over maps emitting uncompilable `&m[k]` and hardcoded `int` keys (`cmd/ownframegen/gotmpl.go:640-657`, bug).
  - **What this is:** `*parse.RangeNode` code generation for bound templates.
  - **Problem:** When ranging over `map[K]Struct`, line 643 emits `item := &v.Items[i]`, which does not compile in Go (`cannot take the address of map element`). Line 655 also hardcodes the key variable type to `tkInt`, so `$k` on `map[string]V` is emitted with `strconv.AppendInt` instead of `html.EscapeString`.
  - **Fix:** Check `sliceType.kind == tkMap` so maps never take `&m[k]`, and carry the map key `ast.Expr` from `resolveExprIn` (line 233) into `goTypeInfo` for `rangeKeyValDecls`.
  - **If we skip it:** Any `-bind` template ranging over `map[string]Struct` or using `{{range $k, $v := .Map}}` emits Go code that fails to compile.
  - **Proof:** Unit test in `cmd/ownframegen` that generates and `go vet`s a template ranging over `map[string]Struct` with `$k, $v`.

- [ ] `PNT-H21` Deduplicate PascalCase Go identifiers in `emitConstants` and `emitPatchBuilder` (`cmd/ownframegen/emit.go:195-217, 454-500`, bug).
  - **What this is:** Generates Go constant and `PatchBuilder` method names from HTML `id` attributes via `toPascalCase(id)`.
  - **Problem:** Two distinct HTML IDs like `id="user-name"` and `id="user_name"` both map to `UserName`. `emitPatchBuilder` has no deduplication and emits duplicate methods (compile error). `emitConstants` only avoids the first collision, and punctuation-only IDs like `id="---"` yield an empty prefix `""`.
  - **Fix:** Track seen PascalCase prefixes in both `emitConstants` and `emitPatchBuilder`; skip empty prefixes and append a numeric suffix on collision.
  - **If we skip it:** Templates with hyphen/underscore ID variants produce generated Go files that fail to compile.
  - **Proof:** Unit test in `cmd/ownframegen` compiling a template with `id="user-name"`, `id="user_name"`, and `id="---"` and checking `go/parser` + duplicate method checks.

---

## Closure gates

- [ ] `P1-GATE-01` Every `PNT-H*` fix lands with a failing-first regression test (or `-race` reproducer) and passes `gofmt`, `make lint`, `make test`, and `make test-race`.
- [ ] `P1-GATE-02` `make graphics-check` passes after `PNT-H06`..`PNT-H10` and `PNT-H15` land.
- [ ] `P1-GATE-03` Windows-only item `PNT-H04` passes `GOOS=windows GOARCH=amd64 go vet ./internal/clipboard` locally and `go test -race ./internal/clipboard` on a Windows runner before marking `[x]`.
