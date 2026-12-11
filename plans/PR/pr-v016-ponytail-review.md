# fix(v0.0.16): resolve 76 ponytail Go code review items across internal packages, cmd, ui, and components

Filled copy of [`skills/PR/PR_TEMPLATE.md`](../../skills/PR/PR_TEMPLATE.md).

- Base: `master`
- Head: `review/ponytail`

---

## Summary

Fixes all 76 items from the `v0.0.16` global ponytail Go code review (excluding `examples/`, except removing dead `OnQuery` closures in `examples/builder/ui-builder`), deletes 4 unused internal/tooling packages, deduplicates loopback HTTP and preview runners, and records Linux and Windows `amd64` `-race` verification across [plans/v0.0.16/ponytail-review/](../v0.0.16/ponytail-review/README.md).

---

## Motivation / context

- Plans: [plans/v0.0.16/ponytail-review/README.md](../v0.0.16/ponytail-review/README.md) and [plans/README.md](../README.md)
- Issues: none (whole-repo Go quality, safety, scale, test, and lean audit)

---

## Changes

### 1. High-impact safety, crash, concurrency, and codegen fixes (`PNT-H01`..`PNT-H21`)
- **Clipboard & AT-SPI (`internal/clipboard`, `internal/atspi`):** Guarded nil `x.wait` after X11 disconnect, drained queued `SCM_RIGHTS` FDs in `wlConn.close()`, rejected negative 32-bit string lengths in `wlReader.str()`, capped Windows `GlobalSize` reads (`clipTooBig`), and fixed boundary returns in `GetTextBeforeOffset` / `GetTextAfterOffset`.
- **Masking, Bitmap, Motion, Render (`internal/masking`, `internal/bitmap`, `internal/motion`, `internal/render`):** Enforced `PixelsTooBig` before decoding `mask-image`, guarded nil display and fixed zoomed overflow-clip coordinates in `bitmap.Viewport`, routed single vertical `mask-position` keywords to Y and rejected `NaN%`/`Inf%`, preserved explicit first stops in `linear()` easing, and forwarded `RetainState`/`CullWindow` in `DisplayListState` while aligning `Cache` nil checks.
- **Page, Element, Window, Web, Codegen (`internal/page`, `internal/element`, `internal/window`, `internal/web`, `cmd/ownframegen`):** Stopped `PatchElements` from clearing unrelated `formDirty`, removed disposed keys from `Registry.order`, checked balanced open/close tags in `CheckDOM`, checked `maxBytes` before lowercasing `data:image/` URLs, cleared desktop IME preedit and composing state on `imeCancelSession`, parsed inline CSS `width` properties cleanly, released `s.mu` before socket writes in `/type`, `/backspace`, `/key`, `/wheel`, `/hover`, and `/change`, moved the WSLg workarea PowerShell probe off `chromeMu` with negative caching, and fixed recursive named types, map range codegen, and PascalCase identifier collisions in `ownframegen`.

### 2. Medium-impact concurrency, scale, speed, and test fixes (`PNT-M01`..`PNT-M18`)
- Serialized concurrent X11 `pull()`, fixed `liveBus.send` disconnect targeting, bounded Windows UIA `h.pending.Props` (`maxPropEvents`), bounded `wlSession.offers`, unified `form.HasControls` and dropped the redundant scan in `ScanCached`, hit-tested `DisplayOpLinkURI` in reverse paint order, capped `nav.History` at 128 entries with stable `base` offsets, reset `dirty.Tracker.last` on source replacement, deallocated `zoomLayer` on `disposeSurfaces` and 100% zoom, added desktop IME cancel regression tests, reset `s.hover.batched` on `Update()` errors, collapsed four `-web` HTML scans into single-pass `indexPatchSource`, moved margin/padding springs onto the pixel rest band, added `backdrop.Parse` tests and case-insensitive units, removed `[]rune` allocations in `LeadingAutospaceGap`, guarded empty ID / nil page in `pagetest`, and rejected non-finite slider bounds.

### 3. Lean cuts, dead package removals, and low-impact cleanups (`PNT-L01`..`PNT-L17`, `PNT-N01`..`PNT-N20`)
- Replaced unreachable `internal/state` (42 files) with `changedProps` in `internal/page/patch.go` and removed dead `internal/runtimebehavior` (25 files), `internal/perfcheck` (2 files + allowlist entry), `internal/viewtransition` (20 files), `scripts/cmd/migrate-ui-builder`, and `internal/render/paint.go`.
- Extracted shared loopback HTTP security middleware and op counters into `internal/localhttp`, merged 39 `internal/host` micro-files into 6 domain files, consolidated `cmd/internal/previewwindow/motion.go` for `animationpreview` and `transitionpreview`, removed dead `OnQuery` options in `components/chadcn`, and replaced legacy `sort.*`, endian, clamp, slice-clone, and abs helpers with Go stdlib calls.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | Single-pass HTML indexing in `internal/web/tick_patch.go`, zero-alloc `LeadingAutospaceGap`, zero-copy `Page.BoxByID` in `Interactions`, pixel-band rest threshold for margin/padding springs, and O(1) `childIndex` in `internal/atspi`. |
| **Memory** | Caps `nav.History`, `wlSession.offers`, `h.pending.Props`, and Windows clipboard read sizes; drains Wayland `SCM_RIGHTS` FDs; frees `zoomLayer` and `renderer.zoom`; clears `dirty.Tracker.last` on reload. |
| **Behavior / correctness** | Fixes panics, DOM depth bypass, IME stuck composition, `PatchElements` form-state loss, `-web` POST mutex stalls, mask/easing edge cases, and `ownframegen` compile errors. |
| **API / CLI** | Preserves all `ownframe.Page` wrapper invariants (`AGENTS.md`); removes dead `OnQuery` option from `chadcn.SearchOptions` / `ComboboxOptions` / `CommandOptions` and internal-only `Page.State()` / `render.Paint*`. |
| **Dependencies** | No new dependencies (`go.mod` unchanged). |
| **Binary size / build time** | Net reduction of ~4,393 lines across 324 files (removes 4 dead packages and 1 finished migration tool). |

---

## Breaking changes / migration

| Item | Migration |
|------|-----------|
| `components/chadcn`: removed dead `OnQuery` field on `SearchOptions`, `ComboboxOptions`, and `CommandOptions` | Remove unused `OnQuery` callbacks (updated in `examples/builder/ui-builder`). |

---

## Test plan

- [x] `make lint` (Go library + examples, docs-check, plans-check, repo-size-check, example inventory, internal-import-check, ui-gen-check, website ESLint)
- [x] `make test` (`./... ./examples/...`)
- [x] `make test-race` (`go test -race -p 1 ./...`)
- [x] `make graphics-check`
- [x] `make build BUILD_P=4`
- [x] `GOOS=windows GOARCH=amd64|arm64 go vet` and Windows `amd64` `-race` tests (`clip_race.test.exe`, `uia_race.test.exe`, `filepick_race.test.exe`)

### Commands

```sh
make lint
make test
make test-race
make graphics-check
make build BUILD_P=4
make plans-check docs-check examples-check tools-check repo-size-check
```

---

## Screenshots / sample output

```text
PASS maintenance tooling
PASS linter version regression
PASS Go library and examples (v2.15.0)
PASS documentation snippets
PASS plan states
PASS tracked file size guardrail
PASS example maintenance inventory
PASS example internal imports
PASS ui generated properties drift
PASS website ESLint
```

---

## Related issues

- None (internal quality and complexity audit under `plans/v0.0.16/ponytail-review/`).

---

## PR metadata checklist (author)

- [x] Self-assigned (`--assignee @me`)
- [x] Labels applied (`bug`, `enhancement`, `refactor`, `documentation`)
- [x] Related issues filled with real ticket IDs (none applicable; noted above)
- [x] Filled body committed under `plans/PR/pr-v016-ponytail-review.md`

---

## Follow-ups (out of scope)

- Run live-desktop `OWNFRAME_UIA_LIVE=1` probe (`TestLiveEventDelivery`) and `windows-arm64` hardware check via CI (`[ci only=windows-arm64]` / `master`).

---

## Reviewer checklist

- [x] Behavior matches summary and test plan
- [x] No unrelated changes in diff (`go.work` and `go.work.sum` left out)
- [x] Public API / CLI changes documented
- [x] No new root aliases, synonym methods, or example `internal/` imports
- [x] PR has assignee and labels
- [x] No secrets or generated artifacts committed
- [x] Diff-stat-by-extension table pasted at the bottom

---

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.go` | 311 | 3187 | 8260 |
| `.md` | 14 | 871 | 53 |
| **Total** | **325** | **4058** | **8313** |
