# Phase 2: `internal/replay` integration and fallback contract

> **Parent:** [README.md](README.md)
> **Target files:** `internal/replay/renderer.go`, `internal/replay/draw.go`, `internal/replay/shapes.go`, `internal/replay/borders.go`
> **Status:** Complete

---

## Objective

Hook `rectBatch` into `Renderer`'s display replay loops (`paintDisplay`, `paintRun`, `drawRunDirect`, `drawOpAt`) so every contiguous sequence of eligible `DisplayOpFillRect`, `DisplayOpStrokeRect`, and axis-aligned `DisplayOpLine` ops merges into one GPU draw call, while non-batchable ops flush first and execute the existing painter in exact paint order.

---

## Eligibility and flush rules

Strict CSS paint order (`z-index`, stacking contexts, DOM order) must never change. A batcher stays exact by following one rule: **flush before any op that cannot enter the current batch**.

| `DisplayOp` condition | Batchable in Phase 2? | Action |
| --- | --- | --- |
| `DisplayOpFillRect`, no transform, circular uniform radius (or 0), no clip mismatch | **Yes** | Append quad to `renderer.batch` |
| `DisplayOpStrokeRect`, no transform, `StrokeMask == 0`, uniform circular radius, `rx == ry` | **Yes** | Append stroke quad to `renderer.batch` |
| `DisplayOpLine`, horizontal or vertical solid line | **Yes** | Convert to axis-aligned rect and append to `renderer.batch` |
| `DisplayOpFillRect` with 4 distinct circular radii | Phase 2 fallback (Phase 3 batchable) | `batch.flush()`, call existing `fillRect` |
| `DisplayOpFillRect` / `StrokeRect` with elliptical corners (`rx != ry`) | **No** | `batch.flush()`, call existing painter |
| `DisplayOpText`, `DisplayOpBullet`, `DisplayOpImage`, `DisplayOpPath`, `DisplayOpGridRun` | **No** | `batch.flush()`, call existing painter |
| `DisplayOp` with `XformSet && !Transform().IsIdentity()` | Phase 2 fallback (Phase 3 batchable) | `batch.flush()`, call existing `drawXform` |
| Blend / isolation / mask / opacity group boundaries (`layer.go`) | **No** | `batch.flush()` before entering or leaving any layer |
| `dst` changes (e.g. `SubImage` scissor clip or offscreen layer) | **Auto-flush** | `batch.begin(dst)` flushes previous `dst` before switching |

---

## Reference code snippet

### Integrating `rectBatch` in `internal/replay/draw.go`

```go
// tryBatchOp appends op to renderer.batch when eligible and returns true.
// Returning false signals the caller to flush the batch and run the legacy path.
func (renderer *Renderer) tryBatchOp(dst *ebiten.Image, op *layout.DisplayOp, dx, dy float64) bool {
	if !renderer.batchEnabled() {
		return false
	}
	if op.XformSet && !op.Transform().IsIdentity() {
		return false
	}

	switch op.Kind {
	case layout.DisplayOpFillRect:
		radii, ok := masking.FillRadii(op)
		if !ok {
			return false
		}
		// Phase 2 supports sharp rects and uniform circular radii.
		if radii[0] != radii[1] || radii[1] != radii[2] || radii[2] != radii[3] {
			return false
		}
		if radii[0] == 0 {
			left, top, right, bottom := snapped(op, dx, dy)
			renderer.batch.pushQuad(dst, left, top, right-left, bottom-top, 0, 0, rgba(op))
			return true
		}
		x := float32(op.X*pxPerPt + dx)
		y := float32(op.Y*pxPerPt + dy)
		w := float32(op.W * pxPerPt)
		h := float32(op.H * pxPerPt)
		r := float32(radii[0] * pxPerPt)
		renderer.batch.pushQuad(dst, x, y, w, h, r, 0, rgba(op))
		return true

	case layout.DisplayOpStrokeRect:
		if op.StrokeMask != 0 {
			return false
		}
		rx, ry := masking.RadiiXY(op)
		if rx != ry || rx[0] != rx[1] || rx[1] != rx[2] || rx[2] != rx[3] {
			return false
		}
		width := float32(op.Width * pxPerPt)
		if width < 1 {
			width = 1
		}
		x := float32(op.X*pxPerPt + dx)
		y := float32(op.Y*pxPerPt + dy)
		w := float32(op.W * pxPerPt)
		h := float32(op.H * pxPerPt)
		r := float32(rx[0] * pxPerPt)
		renderer.batch.pushQuad(dst, x, y, w, h, r, width, rgba(op))
		return true

	default:
		return false
	}
}
```

And inside `drawOpAt` and at the end of every paint pass (`paintDisplay`, `paintLayer`, `tileChunkRaster`):

```go
func (renderer *Renderer) drawOpAt(dst *ebiten.Image, op *layout.DisplayOp, dx, dy float64) {
	if renderer.tryBatchOp(dst, op, dx, dy) {
		return
	}
	renderer.batch.flush()
	// Existing switch op.Kind { ... } runs unchanged below.
}
```

Always call `defer renderer.batch.flush()` at the entry point of `paintDisplay`, `paintTiles` chunk callbacks, and `paintLayer` so no queued quads remain unflushed before returning to Ebiten.

---

## Kill switch and diagnostics

- Read `OWNFRAME_GPU_BATCH` once at init (`"0"` disables the batcher and restores the legacy per-op path for A/B debugging and diffing).
- Add batch counters to `internal/replay` probe metrics (`BatchedQuads`, `BatchFlushes`, `FallbackOps`) so DevTools and benchmarks can report batch efficiency (quads per flush).

---

## Implementation notes (as built)

- **Classification is pure.** `classifyBatch(op)` in `gpu_batch_ops.go` returns a `batchClass` (sharp fill, rounded fill, per-corner fill, stroke, masked stroke, line, transformed fill, transformed stroke, or none). `tryBatchOp` switches on it, and `runBatchable` (P2-6) asks the same question for a whole chunk without queueing anything.
- **Flush barriers sit at scope ends, not around every op.** `drawOpAt` flushes before any op the batcher rejects. The owners of draw loops (`paintDisplay`, `paintChunked`, `paintTileRects`, the four `Draw*Layers` entry points, `drawGroupedLayers`, the chunk bake closures and `drawLayerBake`) flush when they finish. Anything that reads or blits a finished image flushes first: chunk blits, `drawLayerPose`, and `paintGroup` before the backdrop filter and before the composite.
- **Counters.** `Renderer.BatchStats()` returns `BatchedQuads`, `BatchFlushes` and `FallbackOps`. They show in `/debug/state` under `rendering` in `ownframe_debug` builds. They are not DevTools rows: three more rows push the Frame tab past the maximized dock height.
- **Kill switch.** `OWNFRAME_GPU_BATCH=0` is read once at start. `Renderer.SetBatching` switches one renderer for A/B runs and benchmarks.
- **Chunks (P2-6).** A run whose ops are all batchable skips its baked chunk and draws directly. One batched call costs the same as the chunk blit, merges with its neighbours, and needs no offscreen texture.
- **Example smoke runs (P2-5).** `login`, `codegen`, `ui-builder` and `loglens` ran one at a time in Xvfb for 8 s with `OWNFRAME_GPU_BATCH=1` and `0`. The page pixels match; the only differences were the DevTools dock's live timing numbers and the window size `ui-builder` opened at. Batched counters from `/debug/state`: `codegen` 132 quads in 16 flushes (49 fallback ops), `ui-builder` 162 in 6 (135), `loglens` 622 in 84 (274), and `login` 36 in 10 (12).

---

## Existing GPU suite (P2-4)

`TestGPUVisibleParity` and `TestLayerPixels` pass with the batcher on. The step-0 checks in `TestGPUVisibleParity` pin byte-exact legacy behaviour (raster cache entries, corner cache, chunk baking), which the batcher bypasses on purpose, so `runLegacyChecks` runs them with `defaultRenderer.SetBatching(false)`. The final scroll comparison stays batched. Running the suite found one bug in the batcher: `runBatchable` read only the process-wide switch, so a renderer with batching turned off still skipped its chunk bake. It is now a `Renderer` method that honours `SetBatching`.

---

## Checklist

- [x] `P2-1` Add `batch rectBatch` field to `replay.Renderer` in `internal/replay/renderer.go`.
- [x] `P2-2` Add `tryBatchOp` and `batch.flush()` barriers in `internal/replay/draw.go` across `paintDisplay`, `drawRunDirect`, `tileChunkRaster`, and `paintLayer`.
- [x] `P2-3` Add `OWNFRAME_GPU_BATCH=0` opt-out toggle and expose `BatchedQuads` / `BatchFlushes` counters for benchmark verification.
- [x] `P2-4` Run existing `internal/replay` GPU pixel suite (`gpu_pixels_test.go`, `gpu_alpha_pixels_test.go`, `quarter_turn_gpu_test.go`, `layer_test.go`) and verify zero regressions.
- [x] `P2-5` Verify `examples/login`, `examples/codegen`, `examples/builder/ui-builder`, and `examples/builder/loglens` render pixel-for-pixel within AA tolerance against `OWNFRAME_GPU_BATCH=0`.
- [x] `P2-6` Verify `chunk_cache.go` interaction: skip baking tiny single-color rect runs into offscreen chunk images when `rectBatch` can draw them directly in 1 call (eliminates offscreen texture churn).
