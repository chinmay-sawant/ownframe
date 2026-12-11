# v0.0.16 - Phase 3: Medium impact (Should fix) - Lean cuts and dead packages

> **Parent:** [README.md](README.md)
> **Priority:** Medium impact (Should fix; largest codebase shrinkage, ~`-5,693` lines)
> **Status:** Complete (17 / 17 `[x]` verified across Linux and Windows `amd64`)

---

## Overview

Phase 3 removes dead packages, unreachable subsystems, finished one-off scripts, and near-duplicate code across the Go packages outside `examples/`. Every item was verified by grepping the full repository, including `examples/` and tests.

---

## 3.1 Dead packages and unreachable subsystems (`~-4,991` lines)

- [x] `PNT-L01` Replace unreachable `internal/state` reactive store with a ~35-line `changedProps` struct (`internal/state/` 42 files + `internal/page/patch.go:244-304`, lean:yagni, `-2,090 lines`).
  - **What this is:** A 42-file reactive `state.Store` with reflection path walking, undo-by-identity, focus store, interceptors, listeners, and transition tracking.
  - **Problem:** `ownframe` exposes no `Store` or `BindState` API. `bindState`, `syncState`, `takeChangedProperties`, and `Page.State()` are called only in `internal/page/patch_test.go`. In production (only `examples/spotify-player`), `p.stateBinding` is strictly a mutex-guarded `[]string` list (`SetChangedProperties`/`AddChangedProperties`/`ClearChangedProperties`/`ChangedProperties`).
  - **Fix:** Replace `internal/state` with a small mutex-guarded `changedProps` struct in `internal/page` and remove the dead store binding hooks.
  - **If we skip it:** 2,128 lines across 42 files of unused reactive-store machinery stay in the build, lint, and test loop.
  - **Result:** Deleted `internal/state/`, replaced `p.stateBinding` with `changedProps` in `internal/page/page.go` and `internal/page/patch.go`, updated `internal/page/patch_test.go`, `internal/page/SUBSYSTEMS.md`, `documentation/testing.md`, and `plans/README.md` (`STATE-OWNER`); `make test`, `make test-race`, `make docs-check`, and `make build BUILD_P=4` (including `examples/spotify-player`) exit `0`.

- [x] `PNT-L02` Delete dead `internal/runtimebehavior` package (`internal/runtimebehavior/` 25 files, lean:delete, `-1,372 lines`).
  - **What this is:** Browser-like UX helpers (`LoadingMarker`, `FocusRestorer`, `Watchdog`, `VisualComparer`, etc.).
  - **Problem:** Zero imports anywhere in the repository (checked root, `internal/`, `cmd/`, `examples/`, and all tests).
  - **Fix:** Delete `internal/runtimebehavior/`.
  - **If we skip it:** 1,372 lines across 25 files stay maintained and tested for zero callers.
  - **Result:** Deleted `internal/runtimebehavior/` and obsolete `documentation/runtime-behavior.md` (plus its link in `documentation/README.md`); `make lint`, `make docs-check`, `make test`, and `make test-race` exit `0`.

- [x] `PNT-L03` Delete dead `internal/perfcheck` package and its test-gate allowlist entry (`internal/perfcheck/` 2 files + `api_internal_gate_test.go:52`, lean:delete, `-565 lines`).
  - **What this is:** Redraw budget test helper.
  - **Problem:** Zero imports anywhere in the repository (including `examples/` and tests). Its only external reference is an allowlist exception in `api_internal_gate_test.go:52` because it imports `testing` in a non-test file.
  - **Fix:** Delete `internal/perfcheck/` and remove its allowlist entry.
  - **If we skip it:** 565 lines of dead code and a special-case test-gate exception remain for zero callers.
  - **Result:** Deleted `internal/perfcheck/` and removed the `allow` exception from `api_internal_gate_test.go`; `go test -race -count=1 .` and `make test-race` exit `0`.

- [x] `PNT-L04` Delete or explicitly stage unwired `internal/viewtransition` package (`internal/viewtransition/` 11 prod files + 9 test files, lean:delete, `-564 prod lines`).
  - **What this is:** View transition snapshot, group, and paint subsystem.
  - **Problem:** Zero Go callers anywhere in the repository (only one doc comment in `internal/replay/layer.go:441`). Note: if kept as intentionally staged work instead of deleted, fix the O(G^2 * B * D) scan in `internal/viewtransition/ownership.go:5-37` by precomputing a `map[int]bool` of capture box indices.
  - **Fix:** Delete `internal/viewtransition/` until it is wired into `internal/page`, or mark `[-]` with an explicit wiring target and fix `ownership.go`.
  - **If we skip it:** 564 production lines plus 9 test files compile in CI without executing in any app.
  - **Result:** Deleted `internal/viewtransition/` (20 files, `-942` total lines) and updated comment in `internal/replay/layer.go`; `make test`, `make test-race`, and `make lint` exit `0`.

- [x] `PNT-L05` Delete completed `scripts/cmd/migrate-ui-builder` tool (`scripts/cmd/migrate-ui-builder/main.go:1-412` + `ui/README.md:135`, lean:delete, `-412 lines`).
  - **What this is:** One-off AST rewriter hardcoded to migrate `examples/builder/ui-builder` and `examples/builder/jmap-mail` from `.CSS()`/`.Style()` to generated property methods.
  - **Problem:** Zero `.CSS(` or `.Style(` calls remain in either directory. The migration is complete and nothing invokes the tool.
  - **Fix:** Delete `scripts/cmd/migrate-ui-builder/main.go` and remove the stale command from `ui/README.md:135`.
  - **If we skip it:** 412 lines of dead AST-rewriting code stay in `scripts/` for an API that no longer exists.
  - **Result:** Deleted `scripts/cmd/migrate-ui-builder/main.go` and removed the stale migration section from `ui/README.md`; `cd scripts && GOWORK=off go test -p 1 ./...` and `make lint` exit `0`.

---

## 3.2 Duplicated subsystems and boilerplate (`~-702` lines)

- [x] `PNT-L06` Merge shared runner logic from `animationpreview` and `transitionpreview` into `cmd/internal/previewwindow` (`cmd/internal/animationpreview/`, `cmd/internal/transitionpreview/`, lean:merge, `-160 lines`).
  - **What this is:** Two internal preview packages backing `cmd/animation-preview` and `cmd/transition-preview`.
  - **Problem:** `preview.go`, `demo.go`, `dims.go`, `player.go`, `readout.go`, and `preview_helpers_test.go` are near-exact copies (~580 lines combined), differing only in fixture dir, bind/trigger hook, and JSON readout field.
  - **Fix:** Move the shared `demo`/window/test runner into `cmd/internal/previewwindow` parameterized by bind and readout callbacks.
  - **If we skip it:** Every preview-window fix or test helper change must be applied twice.
  - **Result:** Added `cmd/internal/previewwindow/motion.go` (`MotionSpec`, `MotionDemo`, `InitMotionPage`, `RunMotion`, `DescribeMotion`, `FindBox`, `FindBoxIndex`), deleted duplicated `{demo,dims,player,readout,targets,preview_helpers_test}.go` from both `cmd/internal/animationpreview` and `cmd/internal/transitionpreview`, and kept full test coverage in both `preview_test.go` files; `go test -race -count=1 ./cmd/...`, `make lint`, and `make build BUILD_P=4` exit `0`.

- [x] `PNT-L07` Deduplicate loopback HTTP security middleware and op counters between `internal/window` and `internal/web` (`internal/window/debug_server_tag.go:370-453`, `debug_snapshot.go:220-272` vs `internal/web/http_*.go`, `debug_ops.go`, lean:merge, `-120 lines`).
  - **What this is:** Loopback bind validation, Host-header allowlisting, security headers, panic recovery, log sanitization, and display-op kind counting.
  - **Problem:** Both packages carry near-identical copies of all nine helpers. Security fixes (such as Host-header parsing or CSP headers) have to be applied in two places.
  - **Fix:** Extract a tiny shared internal helper package (for example `internal/localhttp`) for the middleware and op counter.
  - **If we skip it:** Security middleware and op-kind naming can drift between `-web` and `-tags ownframe_debug`.
  - **Result:** Extracted `internal/localhttp/localhttp.go`, removed duplicated helpers from `internal/window/debug_server_tag.go`, `internal/window/debug_snapshot.go`, and deleted `internal/web/{http_host,http_security,http_sanitize,debug_ops}.go`; `go test -tags ownframe_debug -race -count=1 ./internal/window/...`, `go vet -tags ownframe_debug ./internal/window/...`, `make lint`, and `make test-race` exit `0`.

- [x] `PNT-L08` Consolidate duplicate D-Bus wire encode/decode helpers in `internal/atspi` (`internal/atspi/dbus_wire.go:309-422`, lean:reuse + lean:delete, `-95 lines`).
  - **What this is:** `encodeStringBody`, `encodeUint32Body`, `encodeRequestNameBody`, `decodeRequestNameBody`, `decodeStringBody`, `decodeUint32Body`, `encodeEmbedBody`, `decodeEmbedBody`.
  - **Problem:** Hand-rolls 4-byte alignment and little-endian framing already provided by `dbusEncoder`/`dbusDecoder` in `dbus_value.go`. `encodeEmbedBody`, `decodeEmbedBody`, and `decodeRequestNameBody` also have zero production callers.
  - **Fix:** Route the live helpers through `dbusEncoder`/`dbusDecoder` and delete `encodeEmbedBody`/`decodeEmbedBody`.
  - **If we skip it:** Two parallel D-Bus wire encoders/decoders stay in the same package.
  - **Result:** Done in `internal/atspi/dbus_wire.go` (updated `dbus_wire_test.go` and `dbus_wire_helpers_test.go`); `go test -race -count=1 ./internal/atspi` and `make test-race` exit `0`.

- [x] `PNT-L09` Group 39 micro-files in `internal/host` into 6 to 8 domain files (`internal/host/*.go`, lean:yagni, `-90 lines`).
  - **What this is:** 49 optional host interfaces split across 39 non-test files, 15 of which are 6 to 14 lines long.
  - **Problem:** Keeping optional interfaces decoupled from `internal/page` is an `AGENTS.md` invariant, but one 7-line file per 1-method interface adds navigation friction and repeated package/import/doc boilerplate.
  - **Fix:** Merge cohesive interfaces into domain files (`zoom.go`, `scroll.go`, `input.go`, `accessibility.go`, `window.go`, etc.) using `go run scripts/merge-go.go` without changing any exported symbol.
  - **If we skip it:** Navigating `internal/host` remains fragmented across 39 tiny files.
  - **Result:** Merged 39 production files into 6 domain files (`accessibility.go`, `input.go`, `layer.go`, `screen.go`, `scroll.go`, `zoom.go`) via `scripts/merge-go.go` and updated file pointers in `documentation/optimizations.md` and `documentation/features-examples.md`; `go test -race -count=1 ./internal/host/...`, `make test-race`, and `make lint` exit `0`.

- [x] `PNT-L10` Wrap `form.Scan` around `form.ScanSingle` (`internal/page/form/scan.go:18-87`, `internal/page/form/html.go:678-750`, lean:merge, `-65 lines`).
  - **What this is:** Two near-identical HTML tag scanners collecting form control `Span`s.
  - **Problem:** 65 lines of duplicated scanning logic that already drifted on `HasControls` (`PNT-M05`).
  - **Fix:** Implement `Scan` as a 2-line wrapper calling `ScanSingle`.
  - **If we skip it:** Future HTML scanner fixes must be applied in two places and will keep drifting.
  - **Result:** Done in `internal/page/form/scan.go`; `go test -race -count=1 ./internal/page/form` and `make test-race` exit `0`.

- [x] `PNT-L11` Delete dead blank-image `Paint*` wrappers in `internal/render` (`internal/render/paint.go:1-40`, `internal/render/document.go:53-71`, lean:delete, `-59 lines`).
  - **What this is:** Legacy `render.Paint`, `render.PaintState`, and `render.PaintDocument` helpers returning a blank `image.NRGBA` and `display.Boxes`.
  - **Problem:** `PaintState` and `PaintDocument` have zero callers anywhere in the repo. `render.Paint` has only 5 test callers, 3 of which discard the blank image and only read `boxes`.
  - **Fix:** Delete `PaintState`, `PaintDocument`, and `paint.go`, and update the 3 form tests to call `render.DisplayList` (`d.Boxes`).
  - **If we skip it:** Misleading dead helpers ("Paint" returning an unpainted image) stay exported in `internal/render`.
  - **Result:** Deleted `internal/render/paint.go` and `internal/render/paint_test.go`, removed `PaintDocument` from `internal/render/document.go`, moved the package comment to `internal/render/display.go`, and updated tests in `internal/render/display_test.go`, `internal/page/form/{html_paint_test.go,html_wrap_test.go}`, and `internal/page/form_test.go`; `make test-race` and `make graphics-check` exit `0`.

- [x] `PNT-L12` Consolidate four identical `[0, 1]` clamp helpers in `internal/motion` (`internal/motion/easing.go:131`, `timeline.go:308, 481`, `transition.go:208`, lean:reuse, `-28 lines`).
  - **What this is:** `clamp`, `clamp01`, `unit`, and `clampTransitionProgress`.
  - **Problem:** Four identical copies of `max(0, min(1, v))` inside the same package (`timeline.go` has two of them).
  - **Fix:** Keep one `clamp01(v float64) float64 { return max(0, min(1, v)) }` and delete the other three.
  - **If we skip it:** Clutter and inconsistent helper names inside one package.
  - **Result:** Done in `internal/motion/{easing.go,timeline.go,transition.go}` (`-35 lines`); `go test -race -count=1 ./internal/motion`, `make test-race`, and `make graphics-check` exit `0`.

- [x] `PNT-L13` Replace 9 legacy `sort.*` calls with `slices.Sort*` (`internal/replay/{chunk_plan.go:365,chunk_cache.go:273}`, `internal/textrun/lines.go:55,59`, `internal/motion/{relayout.go:168,445,transition_discrete.go:953,player.go:890,bind.go:1298}`, lean:stdlib, `-15 lines`).
  - **What this is:** `sort.Ints`, `sort.Strings`, `sort.Slice`, and `sort.SliceStable` calls.
  - **Problem:** Go 1.26 ships `slices.Sort`, `slices.SortFunc`, and `slices.SortStableFunc` + `cmp.Compare` with zero closure boxing.
  - **Fix:** Migrate all 9 call sites to `slices`.
  - **If we skip it:** Extra closure allocations and older stdlib patterns.
  - **Result:** Done across all 7 files in `internal/replay`, `internal/textrun`, and `internal/motion`; `make lint`, `make test-race`, and `make graphics-check` exit `0`.

- - [x] `PNT-L14` Delete single-caller `guardSlot` wrapper in `internal/uia` (`internal/uia/com_windows.go:197-215`, lean:yagni, `-14 lines`).
  - **What this is:** COM callback wrapper passing `(o *comObj, slot int, a1, a2, a3 uintptr)`.
  - **Problem:** Called once (`com_windows.go:215` for `qi`), which ignores `slot` (`_ int`).
  - **Fix:** Use `guard` for `qi` and delete `guardSlot`.
  - **If we skip it:** 14 lines of dead parameter plumbing.
  - **Result:** Done in `internal/uia/com_windows.go`; `GOOS=windows GOARCH=amd64|arm64 go vet ./internal/uia` and Windows `amd64` `-race` (`uia_race.test.exe -test.v -test.count=1`: `buildVtables` exercised in `TestObjForSurvivesConcurrentPublish` and `TestObjForRefusesAfterClose`) exited `0`.

- [x] `PNT-L15` Replace linear `indexIn` scan with map lookup + `slices.Index` in `internal/atspi` (`internal/atspi/publish_put.go:163, 176, 234-246`, speed + lean:reuse, `-12 lines`).
  - **What this is:** Finds a child's index inside its parent's `Children` slice during `childChanges`.
  - **Problem:** `childChanges` already holds `oldByPath` and `newByPath` maps, yet `indexIn` linearly scans all `app.Objects` (O(N)) on every changed parent.
  - **Fix:** Replace `indexIn(old, parent, path)` with `int32(slices.Index(oldByPath[parent].Children, path))` (and `newByPath`) and delete `indexIn`.
  - **If we skip it:** O(N * changedParents) scan on large trees and an extra helper.
  - **Result:** Done in `internal/atspi/publish_put.go` via bounded `childIndex`; `go test -race -count=1 ./internal/atspi`, `make lint`, and `make test-race` exit `0`.

- [x] `PNT-L16` Remove or wire dead `OnQuery` callback option in `components/chadcn` (`components/chadcn/search.go:34,42`, `combobox.go:33`, `command.go:46`, bug + lean:delete, `-10 lines`).
  - **What this is:** `OnQuery func(ctx context.Context, query string) error` on `SearchOptions`, `ComboboxOptions`, and `CommandOptions`.
  - **Problem:** None of the three components ever invokes `options.OnQuery`, yet `search.go:42` documents remote fetches from `OnQuery` and `examples/builder/ui-builder` wires dead `OnQuery` closures expecting them to run.
  - **Fix:** Either delete `OnQuery` from the three options structs (and clean up `search.go:42` and the example's dead closures), or wire input-change dispatch through `Interactions`.
  - **If we skip it:** Callers write dead `OnQuery` handlers expecting typing to trigger them.
  - **Result:** Removed dead `OnQuery` from `SearchOptions`, `ComboboxOptions`, and `CommandOptions` (`components/chadcn/{search,combobox,command}.go`, `command_fix_test.go`) and removed the 4 dead closures in `examples/builder/ui-builder/{screen_widgets,screen_catalog}.go`; `make test`, `make test-race`, and `make build BUILD_P=4` exit `0`.

- [x] `PNT-L17` Replace `Interactions.box` full-slice clone with `Page.BoxByID` (`components/chadcn/interactions_input.go:94-101`, speed + lean:reuse, `-8 lines`).
  - **What this is:** Helper used on every slider `press` and `dragStart` to locate `<id>-rail`.
  - **Problem:** Calls `i.view.Page.Boxes()`, allocating and copying the entire hit-test box slice on every pointer press when `ownframe.Page.BoxByID(id)` (`page.go:157`) already exists.
  - **Fix:** Call `i.view.Page.BoxByID(id)` directly and delete `box`.
  - **If we skip it:** Large builder pages pay a full `[]Box` copy on every slider interaction.
  - **Result:** Done in `components/chadcn/interactions_input.go`; `go test -race -count=1 ./components/chadcn` and `make test-race` exit `0`.

---

## Closure gates

- [x] `P3-GATE-01` After deletions and merges, `gofmt`, `make lint`, `make test`, `make test-race`, `make build BUILD_P=4`, and Windows `amd64` `-race` `uia_race.test.exe` pass with zero broken imports across all Go modules (`go.mod`, `examples/go.mod`, `scripts/go.mod`; all exited `0`).
- [x] `P3-GATE-02` `make docs-check`, `make plans-check`, `make examples-check`, and `make internal-import-check` pass via `make lint` (`ui/README.md`, `documentation/README.md`, `documentation/testing.md`, `documentation/optimizations.md`, `documentation/features-examples.md`, and `plans/README.md` updated; all exited `0`).
- [x] `P3-GATE-03` `make graphics-check` passes after `PNT-L11`, `PNT-L12`, and `PNT-L13` (exited `0`).
