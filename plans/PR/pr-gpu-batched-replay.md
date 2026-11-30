## Summary

- Draws fills, rounded fills, per-corner radii, borders, masked borders, lines and 2D rotate/scale shapes through batched Kage SDF shaders in `internal/replay`, one `DrawTrianglesShader` call per run instead of one to nine draws per op. Anything the batcher cannot take flushes it and uses the legacy painters, so paint order is unchanged.
- Adds a window-level tile-grid bypass for dense animations and `examples/gpu-bench`, a visible benchmark. The benchmark scene was 18.6x to 375x faster on a Windows GPU (offscreen) and 2.5x to 316.8x faster in a presented window.

---

## Motivation / context

- Plans: `plans/v0.0.13/gpu-batched-replay/` (README plus phases 1 to 4) and `documentation/gpu-rendering-architecture.md`.
- Dense animations spent their time in `Draw`: the per-op corner and raster caches thrash when sizes change every frame, and each op costs several draw calls. The Windows baseline in the plan measured 24.8 ms of `Draw` for 240 animated elements and 518 ms for 1,200.
- Issues: see **Related issues**.

---

## Changes

### Batcher (`internal/replay`)

- `sdf_rect.kage` and `sdf_rect_corners.kage`: analytic signed-distance shaders for rects, rounded rects, centred strokes, and four independent circular radii (packed in quarter pixels, up to 127.75 px).
- `gpu_batch.go` and `gpu_batch_ops.go`: `rectBatch` (zero-allocation vertex arena, chunked at 4,096 quads, clip containment, 2D similarity transforms on the CPU) and a pure op classifier shared with the chunk planner.
- Flush barriers at scope ends, chunk blits, layer composites and group boundaries. A chunk whose ops are all batchable skips its baked texture.
- Sharp edges that sit on a pixel centre move 1/8 px so they match the legacy non-anti-aliased fill on desktop OpenGL and WebGL.
- `OWNFRAME_GPU_BATCH=0`, `Renderer.SetBatching` and `Renderer.BatchStats` (also in `/debug/state` in `ownframe_debug` builds).

### Window (`internal/window`, `internal/page`)

- Skip the 256 px tile grid after two dense repaint frames in a row while a tick or CSS motion is changing the page; static and scrolled pages keep the grid.
- The window applies `Page.GPUBatching` each frame; `Page.MotionActive` reports running CSS motion.

### Public API and example

- `Window.SetGPUBatching(bool)` and `Window.GPUBatching()` on the existing `Window` door.
- `examples/gpu-bench`: animated scene with a live FPS readout; `B` switches painters, `-auto` prints both averages, `-maxfps` picks the present cap.

### Tests and docs

- Unit, pixel-parity (whole displays batched against legacy, rotated, clipped), tie-edge, tile-bypass lifecycle, and `BenchmarkGPUBatchedReplay`.
- `TestGPUVisibleParity` runs its legacy-pinned checks with batching off; the scroll comparison stays batched. Three `loglens` calendar tests failed on `master` because they only passed while today was in November; they now rebuild the view.
- Plans, `documentation/gpu-rendering-architecture.md` and `BENCHMARKS.md` updated.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | Android OpenGL ES (Pixel 7, 240 elements): 9.8 to 88.3 FPS (9.0x). |
| **Performance (desktop)** | Windows DirectX 11, 1280x720, offscreen frames completed: 240 elements 80.5 to 4.34 ms (18.6x), 1,200 502.2 to 4.35 ms (115x), 2,400 1,789.6 to 4.77 ms (375x), 240 rotating cards 174.2 to 4.72 ms (36.9x). Visible window, uncapped: 240 elements 58.7 to 147.4 FPS at the monitor cap and 66.8 to 809.7 FPS uncapped; 1,136 elements 2.4 to 751.4 FPS uncapped. Full tables in `BENCHMARKS.md`. |
| **Memory** | Heap per frame drops from 5 to 38 MB to under 1 KB on the benchmark scene. |
| **Behavior / correctness** | Rounded edges and rotated shapes are anti-aliased analytically instead of from cached masks, so they differ from the legacy painters by a few colour levels at edges. Straight borders and sharp fills match pixel for pixel. Elliptical corners, dashed borders, diagonal lines, paths, text, images, grids, skewed or projective transforms, `box-shadow`, gradients and `clip-path` still use the legacy painters. |
| **API / CLI** | New `Window.SetGPUBatching` and `Window.GPUBatching`; new example `gpu-bench`. |
| **Dependencies** | None. |
| **Binary size / build time** | Two small Kage sources and about 1,000 lines of Go. |

---

## Breaking changes / migration

| Item | Migration |
|------|-----------|
| None | - |

---

## Library freeze (until Page wrap)

- [x] No new `type X =` at the module root except documented re-exports
- [ ] No new `func (p *Page)` on `internal/page` that exists only so `ownframe.Page` grows. **Not clean:** `Page.SetGPUBatching`, `Page.GPUBatching` and `Page.MotionActive` are added on `internal/page`. They are read by the window host through optional interfaces (like `Perf` and `Ticking`), and `ownframe` exposes only the two `Window` delegates, not `Page` methods. Reviewer to confirm that is acceptable.
- [x] No new example `ownframe/internal/` imports (`make internal-import-check` is clean)
- [x] No synonym names
- [x] New exported methods return `bool` or nothing, no internal types
- [x] Library code panics only for invariants; no new user-facing failure path
- [x] No new `time.After` that ignores a caller context
- [x] No new example that resembles Telegram, Teams, Spotify or Wispr

## Test plan

- [ ] `make test` (not run locally by request; CI runs it on this PR)
- [ ] `make lint` (CI). `golangci-lint` is clean on `internal/replay`, `internal/window`, `internal/page`, the root module and `examples/gpu-bench`.
- [ ] `make test-race` (CI)
- [ ] `make graphics-check` (CI where a display is available). Run locally: `TestGPUVisibleParity`, `TestLayerPixels`, `TestGPURectBatchParity` and `TestGPUTieEdgesMatchLegacyFill`, each in its own Xvfb process, all pass; the last two also pass in a `js/wasm` build in headless Chrome.
- [x] `go vet` for `windows/amd64`, `windows/arm64`, `js/wasm` and `darwin/arm64` on the touched packages
- [x] Android OpenGL ES: the scene runs on a Pixel 7 (`examples/gpu-bench/android`); the shaders compile and draw and the picture matches.
- [x] Example smoke runs: `login`, `codegen`, `ui-builder` and `loglens` ran 8 s each with the batcher on and off, one at a time; page pixels match.

### Commands

```sh
OWNFRAME_REPLAY_GPU_TEST=1 go test -run '^TestGPURectBatchParity$' ./internal/replay
OWNFRAME_REPLAY_GPU_TEST=1 go test -run '^$' -bench GPUBatchedReplay -benchtime=1x ./internal/replay
go run ./examples/gpu-bench -auto
```

---

## Screenshots / sample output

```
Windows DirectX 11, visible window, -maxfps -1 (examples/gpu-bench -auto)
240 elements:   legacy 66.8 FPS    batched 809.7 FPS   12.1x
1,136 elements: legacy  2.4 FPS    batched 751.4 FPS  316.8x
```

---

## Related issues

- None. Tracked in `plans/v0.0.13/gpu-batched-replay/`.

---

## PR metadata checklist (author)

- [x] Self-assigned (`--assignee @me`)
- [x] Labels applied
- [x] Related issues filled (none exist; the plan is linked above)
- [x] Filled body committed under `plans/PR/pr-gpu-batched-replay.md`

---

## Follow-ups (out of scope)

- Straight borders that sit on fractional pixels show one-pixel jogs where they meet the corner arcs (the legacy painters have a milder version). Seen on a Pixel 7; anti-aliasing fractional straight edges would remove it.
- Text ops flush the batch, so on the example pages Phase 3 (transforms, per-corner radii, masked borders) saves no flushes: 6.5 vs 6.5 per frame on `animations`, 23.3 vs 23.7 on `motion-conformance`. Batching text would be the next lever.
- `box-shadow`, gradients and `clip-path` on the batched path, and per-corner borders.

---

## Reviewer checklist

- [ ] Behavior matches summary and test plan
- [ ] No unrelated changes in diff
- [ ] Public API / CLI changes documented
- [ ] No new root aliases, synonym methods, or example `internal/` imports
- [ ] New exported methods return named `ownframe` types
- [ ] New rules have fixture coverage when applicable
- [ ] PR has assignee and labels
- [ ] Related issues use correct Closes/Relates keywords
- [ ] No secrets or generated artifacts committed
- [ ] Diff-stat-by-extension table pasted at the bottom

---

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.bat` | 1 | 92 | 0 |
| `.go` | 40 | 2903 | 80 |
| `.gradle` | 4 | 42 | 0 |
| `.jar` | 1 | Binary | Binary |
| `.java` | 1 | 37 | 0 |
| `.json` | 1 | 1 | 0 |
| `.kage` | 2 | 100 | 0 |
| `.md` | 12 | 1026 | 0 |
| `.properties` | 2 | 7 | 0 |
| `.sh` | 1 | 2 | 0 |
| `.xml` | 1 | 19 | 0 |
| No extension | 2 | 256 | 0 |
| **Total** | **68** | **4485** | **80** |
