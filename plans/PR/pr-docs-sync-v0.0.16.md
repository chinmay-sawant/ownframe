# docs: sync rasterizer paths and release checklist for skialess extraction

Filled copy of [`skills/PR/PR_TEMPLATE.md`](../../skills/PR/PR_TEMPLATE.md).

- Base: `master`
- Head: `docs/sync-v0.0.16`

---

## Summary

After PR #160 extracted `internal/replay`, `internal/bitmap`, `internal/masking`, `internal/backdrop`, and `internal/render/replayable.go` into `github.com/chinmay-sawant/skialess` and `skialess/ebiten`, several guides still pointed at the deleted `internal/*` packages, two relative links in `documentation/features.md` broke, and `documentation/testing.md` and `documentation/android-build.md` still referenced the moved `internal/replay` GPU test commands. This PR updates those references to `skialess` / `skialess/ebiten/replay`, fixes the broken links, and adds `skialess` to `documentation/release-checklist.md` and `documentation/why-ownframe.md`.

---

## Motivation / context

- Plans: `plans/README.md` (updated the active `plans/v0.0.13/gpu-batched-replay/` row).
- Issues: none.
- PR #159 audited documentation right before PR #160 extracted the rasterizer and Kage replay packages into `skialess` and PR #161 pinned `blinkless v0.2.0` and `skialess v0.1.0`.
- `v0.0.15` remains the latest tagged release on `master`, so `go get github.com/chinmay-sawant/ownframe@v0.0.15` in `README.md` and the website stays unchanged. Historical baselines (`documentation/performance-baseline.md`, `documentation/codegen.md`, `documentation/lint-findings.md`, `documentation/what-we-learned.md`) are left untouched.

---

## Changes

### Extracted `skialess` package paths and broken links

- `documentation/screen.md`: point replayability, corner masking, line, and text replay notes to `skialess/replayable` (via `render.Replayable` in `internal/render/display.go`), `skialess/masking`, and `skialess/ebiten/replay`.
- `documentation/features.md`: replace deleted `internal/replay/*`, `internal/bitmap/*`, and `internal/masking/` paths and fix the two broken relative links (`../internal/replay/blend.go`, `../internal/masking`); mention `skialess` alongside `ownframe`, `blinkless`, and Ebiten in the pprof note.
- `documentation/repaint.md`: point layer caching, `DrawRect`, raster caching, and `BenchmarkDrawRectScan` notes to `skialess/ebiten/replay`.
- `documentation/gpu-rendering-architecture.md`: update `internal/replay` references to `skialess/ebiten/replay` while preserving historical benchmark numbers.
- `documentation/property-profiling.md`: update the `ownframe/replay+bitmap` triage row to `skialess/bitmap` and `skialess/ebiten/replay`.
- `documentation/features-examples.md`: update `internal/bitmap/` and `internal/replay/` references to `skialess/bitmap` and `skialess/ebiten/replay`.
- `plans/README.md`: note `skialess/ebiten/replay (formerly internal/replay)` on the active `plans/v0.0.13/gpu-batched-replay/` row.

### Test commands, release checklist, and overview

- `documentation/testing.md`: update the `make graphics-check` test list to include `TestWindowZoomedFramePixels` and note that `TestGPUVisibleParity` moved into `github.com/chinmay-sawant/skialess/ebiten/replay`.
- `documentation/android-build.md`: replace the broken `go test ./internal/replay -run TestGPUVisibleParity` diagnostic command with `make graphics-check`.
- `documentation/release-checklist.md`: extend step 1 of the release tag sequence to verify `skialess` and `skialess/ebiten` semver pins alongside `blinkless`.
- `documentation/why-ownframe.md`: include `skialess` alongside Blinkless and Ebitengine in the architecture summary.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | None (documentation only). |
| **Memory** | None. |
| **Behavior / correctness** | Fixes broken relative links and stale package/test paths in documentation. |
| **API / CLI** | None. |
| **Dependencies** | None. |
| **Binary size / build time** | None. |

---

## Breaking changes / migration

| Item | Migration |
|------|-----------|
| None | - |

---

## Test plan

- [x] `make docs-check`
- [x] `make plans-check`
- [x] `make examples-check`
- [x] `make tools-check`
- [x] `make repo-size-check`

### Commands

```sh
make docs-check plans-check examples-check tools-check repo-size-check
```

---

## Related issues

- Relates to #160
- Relates to #161

---

## PR metadata checklist (author)

- [x] Self-assigned (`--assignee @me`)
- [x] Labels applied (`documentation`)
- [x] Related issues filled
- [x] Filled body committed under `plans/PR/pr-docs-sync-v0.0.16.md`

---

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.md` | 11 | 39 | 37 |
| **Total** | **11** | **39** | **37** |
