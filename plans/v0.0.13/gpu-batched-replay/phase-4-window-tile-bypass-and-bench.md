# Phase 4: Window tile-bypass heuristic, validation, and benchmarks

> **Parent:** [README.md](README.md)
> **Target files:** `internal/window/replay.go`, `internal/window/replay_tile.go`, `internal/replay/bench_test.go`, `BENCHMARKS.md`
> **Status:** Open

---

## Objective

Remove the remaining window-layer bottleneck on animated pages (256x256 tile-grid repaint churn), validate across desktop and mobile targets, and record reproducible before/after benchmarks.

---

## Why tile bypass matters

OwnFrame's 256x256 tile grid (`internal/window/replay_tile.go`) is a win for mostly static, long scrollable documents (such as `code-view` or `loglens`): scrolling only repaints newly exposed edge tiles and blits cached tiles for the rest.

For animated frames where dirty rects cover a large share of the viewport (for example, `examples/animations`, `examples/perf-stress`, or a live dashboard), painting into 15 to 30 separate 256x256 offscreen tile images and then blitting those tiles onto the screen multiplies draw calls and render-target switches. With `rectBatch`, painting the entire viewport directly onto the screen takes `< 0.1 ms` on the GPU.

### Tile-bypass heuristic (`internal/window/replay.go`)

```go
const (
	// Bypass the 256 px tile grid when a single frame's dirty area covers
	// at least 50% of the viewport and the page is actively ticking or animating.
	directViewportDirtyRatio = 0.50
)

func (s *shell) preferDirectViewport(dirty image.Rectangle, viewW, viewH int) bool {
	if !s.isTicking() && !s.hasActiveMotion() {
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

- [ ] `P4-1` Implement `preferDirectViewport` heuristic in `internal/window/replay.go` so dense animated frames bypass 256 px tile-grid baking while idle park and static scroll caching remain intact.
- [ ] `P4-2` Add `internal/window/replay_test.go` cases proving tile bypass activates only when animating above `directViewportDirtyRatio` and returns cleanly to tiles on idle.
- [ ] `P4-3` Add Go benchmarks in `internal/replay/bench_test.go` comparing `OWNFRAME_GPU_BATCH=0` vs `OWNFRAME_GPU_BATCH=1` for 240 and 1,200 animated rects, borders, and transformed cards.
- [ ] `P4-4` Run the Windows DX11 benchmark binary before and after, recording FPS, Draw CPU ms, and allocs/frame in `BENCHMARKS.md`.
- [ ] `P4-5` Run `make test`, `make test-race`, `make lint`, and `make graphics-check`.
- [ ] `P4-6` Smoke-test `examples/login`, `examples/codegen`, `examples/animations`, `examples/perf-stress`, and `examples/builder/ui-builder` to verify zero regressions in `ownframegen`, `ui` builder, or Ebiten portability.
