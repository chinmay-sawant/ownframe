# Phase 4: Window tile-bypass heuristic, validation, and benchmarks

> **Parent:** [README.md](README.md)
> **Target files:** `internal/window/replay.go`, `internal/window/replay_tile.go`, `internal/replay/bench_test.go`, `BENCHMARKS.md`
> **Status:** Complete except `P4-5` (full test, race, lint and graphics gates)

---

## Objective

Remove the remaining window-layer bottleneck on animated pages (256x256 tile-grid repaint churn), validate across desktop and mobile targets, and record reproducible before/after benchmarks.

---

## Why tile bypass matters

OwnFrame's 256x256 tile grid (`internal/window/replay_tile.go`) is a win for mostly static, long scrollable documents (such as `code-view` or `loglens`): scrolling only repaints newly exposed edge tiles and blits cached tiles for the rest.

For animated frames where dirty rects cover a large share of the viewport (for example, `examples/animations`, `examples/perf-stress`, or a live dashboard), painting into 15 to 30 separate 256x256 offscreen tile images and then blitting those tiles onto the screen multiplies draw calls and render-target switches. With `rectBatch`, painting the entire viewport directly onto the screen takes `< 0.1 ms` on the GPU.

### Tile-bypass heuristic (`internal/window/replay.go`)

`internal/window/replay.go` currently exposes `s.isTicking()` (line 172) for pages with a `SetTick` callback. CSS `@keyframes` / `transition` motion does not yet have a dedicated `shell` helper, so Phase 4 adds a small motion-active check (or reads the host's active-motion state) alongside `s.isTicking()`:

```go
const (
	// Bypass the 256 px tile grid when a single frame's dirty area covers
	// at least 50% of the viewport and the page is actively ticking or animating.
	directViewportDirtyRatio = 0.50
)

func (s *shell) preferDirectViewport(dirty image.Rectangle, viewW, viewH int) bool {
	if !s.isTicking() && !s.motionActive() {
		return false
	}
	viewArea := viewW * viewH
	if viewArea <= 0 {
		return false
	}
	dirtyArea := dirty.Dx() * dirty.Dy()
	return float64(dirtyArea) >= float64(viewArea)*directViewportDirtyRatio
}
```

- **Static and scrolled pages:** Keep the 256 px tile grid and 5-frame idle park untouched (`SetIdle()` still releases caches and drops CPU to 0% when idle).
- **Heavily animated frames:** Paint straight to the viewport with `rectBatch` in 1 to 3 GPU draw calls, skipping offscreen tile switches and keeping memory flat.

---

## Implementation notes (as built)

- **The decision uses the last frame's damage.** `bypassTiles` in `internal/window/replay.go` measures the previous tile frame's damage (`partial.last`) against the visible viewport. Once the grid is skipped, a bypassed frame consumes its own damage into `directBypass` so the next frame can tell whether the animation still covers the viewport. The page must be ticking (`isTicking`) or running CSS motion (`motionActive`, backed by `Page.MotionActive`), so static and scrolled pages never leave the tile grid.
- **Returning to tiles.** Small damage or a stopped animation clears the bypass; the next frame takes the tile path, and the existing surface switch rebuilds the grid once.
- **Tests.** `replay_bypass_test.go` covers the ratio edge (49.9% stays on tiles, 50% bypasses), the animation requirement, the damage cap for overlapping rects, and the tiles, bypass, tiles lifecycle.

---

## Windows DirectX 11 result

The in-repo benchmark ran on Windows DX11 (`P4-4`); the table and the Linux comparison are in `BENCHMARKS.md` section 3. Batched replay holds about 4.3 to 4.8 ms per frame (210 to 230 FPS) from 240 to 2,400 elements, where legacy replay goes from 80.5 to 1,789.6 ms. Both FPS bars pass on frame time. The Draw CPU and bytes-per-frame bars are not isolated, because every frame ends with a read-back. Bytes per frame are far under the bars (under 1 KB). The visible GUI benchmark is `examples/gpu-bench`: a window with the animated scene and a live FPS readout, where `B` switches painters live (public `Window.SetGPUBatching`) and `-auto` prints both averages. `-maxfps 0`, the default, paces to the monitor refresh rate; `-maxfps -1` is uncapped.

---

## Verification gates and benchmarks

Before marking this plan complete, every gate below must pass:

1. **Unit, race, and lint gates:**
   - `make test`
   - `make test-race`
   - `make lint`
   - `make graphics-check`
2. **Compatibility matrix checks:**
   - `examples/login` (forms, focus, rounded inputs, hover)
   - `examples/codegen` (`ownframegen` views + `PatchBuilder`)
   - `examples/builder/ui-builder`, `examples/builder/loglens`, `examples/builder/excel` (`ui` builder + `components/chadcn`)
   - `examples/animations`, `examples/motion-conformance`, `examples/css-preview` (CSS `@keyframes`, `transition`, transforms, borders)
   - `examples/perf-stress` (`SetTick` retained display-list mutation)
3. **Cross-platform builds:**
   - Linux desktop (`go test` + `make graphics-check`)
   - Windows amd64 (`GOOS=windows GOARCH=amd64`, run benchmark binary on Windows DirectX 11)
   - WebAssembly (`scripts/browser.sh` / `npm --prefix frontend run build`)
   - Android (`scripts/android.sh` without `GOWORK`, verify Kage shader compiles on OpenGL ES)

---

## Target performance bars (Windows DX11, `1280x720`, VSync off)

| Workload | Baseline (`v0.0.12`) | **Target (`v0.0.13`)** |
| --- | ---: | ---: |
| 240 animated rounded rects (`SetTick` retained) | 37.8 FPS (24.81 ms Draw, 2.25 MB/frame) | **>= 180 FPS (< 1.5 ms Draw, < 64 KB/frame)** |
| 1,200 animated rounded rects (`SetTick` retained) | 1.3 FPS (518.42 ms Draw, 62.49 MB/frame) | **>= 120 FPS (< 3.0 ms Draw, < 128 KB/frame)** |
| `examples/animations` active playback | Record baseline before Phase 2 | **>= 2x Draw CPU speedup, 0 visual diffs** |
| `examples/perf-stress` active tick | Record baseline before Phase 2 | **>= 3x Draw CPU speedup, >= 80% fewer allocs/frame** |

---

## Checklist

- [x] `P4-1a` Add `s.motionActive()` in `internal/window` (backed by an optional `internal/host` interface or existing motion/dirty state) so CSS `@keyframes` and `transition` pages without `SetTick` can also trigger the direct-viewport path.
- [x] `P4-1b` Implement `preferDirectViewport` heuristic in `internal/window/replay.go` so dense animated frames bypass 256 px tile-grid baking while idle park and static scroll caching remain intact.
- [x] `P4-2` Add `internal/window/replay_test.go` cases proving tile bypass activates only when animating above `directViewportDirtyRatio` and returns cleanly to tiles on idle.
- [x] `P4-3` Run the in-repo Go benchmarks (added in `P1-6`) comparing `OWNFRAME_GPU_BATCH=0` vs `OWNFRAME_GPU_BATCH=1` for 240 and 1,200 animated rects, borders, and transformed cards.
- [x] `P4-4` Run the Windows DX11 benchmark before and after, appending results to section 3 (`GPU Vector & Shader Replay Benchmarks`) of `BENCHMARKS.md` using its existing table columns (`Replay Benchmark Target | Measured Latency | Measured Memory | Measured Allocs | Pipeline Characteristics`).
- [ ] `P4-5` Run `make test`, `make test-race`, `make lint`, and `make graphics-check`.
- [x] `P4-6` Smoke-test `examples/login`, `examples/codegen`, `examples/animations`, `examples/perf-stress`, and `examples/builder/ui-builder` to verify zero regressions in `ownframegen`, `ui` builder, or Ebiten portability.
