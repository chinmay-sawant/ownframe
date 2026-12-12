# docs: refresh README version and cross-validate documentation against master

Filled copy of [`skills/PR/PR_TEMPLATE.md`](../../skills/PR/PR_TEMPLATE.md).

- Base: `master`
- Head: `docs/readme-and-docs-audit`

---

## Summary

Updates `README.md` from the stale `v0.0.3` cycle note to the latest tagged `v0.0.15` release, fixes `make test` and `frontend/` local dev commands, and reconciles 44 documentation files across `documentation/`, `examples/readme.md`, and `CONTRIBUTING.md` against current `master`. Every relative markdown link and repo path referenced across active guides now resolves to current files, symbols, and shipped behavior.

---

## Motivation / context

- `README.md` still listed `v0.0.3` as the current library cycle, claimed `make test` runs one package at a time (`TEST_P` defaults to 4), and omitted `npm run build:demo` for local website runs.
- Multiple guides under `documentation/` predate `v0.0.14` and still cited merged or deleted `internal/` and `examples/` paths (`examples/clipboard`, `examples/editing`, `examples/bind-hooks`, `examples/controls`, `internal/render/engine.go`, `internal/viewtransition`, and split `internal/window` / `internal/page` / `internal/motion` files), older CSS property counts (`688` vs `777`), or unshipped statuses for features already on `master` (Android TalkBack bridge, Windows UIA preview, AT-SPI `EditableText`, `ownframe.Springs`, `ownframe.SetLogger`, `Page.PatchElements`, `maxlength`, and multi-line `textarea` navigation).
- Plans: none.
- Issues: none.

---

## Changes

### Root README and overview docs

- `README.md`: Updated `go get` and release cycle notes to `v0.0.15`, cleaned up Wayland clipboard wording, updated `make test` (`TEST_P=4` default) and `make lint` descriptions, and added `npm run build:demo` to the `frontend/` local run instructions.
- `documentation/README.md`: Added `ui-rendering-and-debugging.md` to the architecture and tooling index.
- `CONTRIBUTING.md`, `examples/readme.md`: Replaced removed `examples/controls` reference, updated the maintained set count to 7 (`examples/maintenance.json`), cleared the nonexistent `-web` port on `examples/grid`, and noted Android TalkBack preview support.

### Features, Android, and accessibility docs

- `documentation/features.md`, `documentation/features-examples.md`: Fixed broken `internal/replay/` and `internal/page/` links, removed stale `@media (height)` hole claim, documented `ownframe.Springs`, `ownframe.SetLogger`, and `Page.PatchElements`, and replaced consolidated `examples/` paths with `examples/input-lab`.
- `documentation/accessibility.md`, `documentation/accessibility-native.md`, `documentation/atspi.md`, `documentation/android-app-creation.md`, `documentation/android-runtime.md`, `documentation/play-store.md`, `documentation/platforms.md`: Reconciled TalkBack (`androidaccess`, `AccessibilityBridge`), Windows UIA (`internal/uia`), and AT-SPI `EditableText` preview status, updated APK list to the 8 apps in `examples/android-host/APPS.md`, and noted Ebitengine `v2.10.4`+.

### Input, window, rendering, motion, and tooling docs

- `documentation/window.md`, `documentation/frames.md`, `documentation/interaction.md`, `documentation/keys.md`, `documentation/pointer.md`, `documentation/scrolling.md`, `documentation/forms.md`, `documentation/editing.md`, `documentation/binding.md`, `documentation/clipboard.md`, `documentation/drag-drop.md`, `documentation/desktop-shell-integrations.md`: Updated merged `internal/window` / `internal/page` paths, `MaxFPS: 0` desktop monitor pacing, `OWNFRAME_PACE_DEBUG` / `OWNFRAME_FILEPICK_DEBUG` debug-tag gates, `maxlength` enforcement, post-layout `form.PaintCaret`, `textarea` Up/Down navigation, Picker/DevTools input gating, `components/chadcn/README.md#host-owned-composites`, and `input-lab` links.
- `documentation/screen.md`, `documentation/theming.md`, `documentation/components.md`, `documentation/css-motion.md`, `documentation/springs.md`, `documentation/tricks-tips.md`, `documentation/repaint.md`, `documentation/ui-rendering-and-debugging.md`: Updated replayable ops (`OpPath`, `FakeOblique`, blend groups, 2D transforms), `chadcn` count (112 constructors), `css-motion.md` `MotionStats` fields and perspective/alpha/radius behavior, `springs.md` 10 paint channels and multi-element container relayouts, `repaint.md` cache bounds, and merged `master` status in `ui-rendering-and-debugging.md`.
- `documentation/codegen.md`, `documentation/updates.md`, `documentation/optimizations.md`, `documentation/performance.md`, `documentation/devtools.md`, `documentation/navigation.md`, `documentation/ipc.md`, `documentation/fetch.md`, `documentation/crash.md`, `documentation/web.md`, `documentation/starters.md`: Updated `codegen.md` to 777 properties, `updates.md` for `Springs` layout channels, `optimizations.md` paths and `BenchmarkCostClick*`, `performance.md` per-cache mutex, `devtools.md` and `web.md` `-tags ownframe_debug` gates and `WriteTimeout` / `geometry` patch fields, `navigation.md` enabled button routing, `ipc.md` 256-listener cap, `crash.md` `ownframe-crashes-<uid>` fallback, and `starters.md` relative demo links.

---

## Impact

| Area | Impact |
|---|---|
| **Performance** | None. Documentation only. |
| **Memory** | None. |
| **Behavior / correctness** | None in library or examples; aligns docs with `master`. |
| **API / CLI** | None. |
| **Dependencies** | None. |
| **Binary size / build time** | None. |

---

## Breaking changes / migration

| Item | Migration |
|---|---|
| None | - |

---

## Test plan

- [x] `make docs-check` (46 snippets compiled; 13 external illustrations; 0 broken relative links)
- [x] `make plans-check examples-check tools-check repo-size-check`
- [x] `make lint` (all 10 gates passed)
- [x] `make test` (`go test -p 4 ./... ./examples/...` passed)

---

## Related issues

- None.

---

## PR metadata checklist (author)

- [x] Self-assigned (`--assignee @me`)
- [x] Labels applied (`documentation`)
- [x] Related issues filled (none exist)
- [x] Filled body committed under `plans/PR/pr-readme-and-docs-audit.md`

---

## Follow-ups (out of scope)

- `examples/blinkless-all/props_gen.go` still lists 688 entries (generated from an earlier compatibility matrix snapshot) and was left untouched so code/generated artifacts stay unchanged in this docs PR.

---

## Diff stat by extension

Generated with `bash scripts/pr-diff-stat.sh master` before this file was added.

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.md` | 45 | 289 | 286 |
| **Total** | **45** | **289** | **286** |
