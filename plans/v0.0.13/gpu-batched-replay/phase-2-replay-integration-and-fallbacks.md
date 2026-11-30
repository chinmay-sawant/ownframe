# Phase 2: `internal/replay` integration and fallback contract

> **Parent:** [README.md](README.md)
> **Target files:** `internal/replay/renderer.go`, `internal/replay/draw.go`, `internal/replay/shapes.go`, `internal/replay/borders.go`
> **Status:** Open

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

## Checklist

- [ ] `P2-1` Add `batch rectBatch` field to `replay.Renderer` in `internal/replay/renderer.go`.
- [ ] `P2-2` Add `tryBatchOp` and `batch.flush()` barriers in `internal/replay/draw.go` across `paintDisplay`, `drawRunDirect`, `tileChunkRaster`, and `paintLayer`.
- [ ] `P2-3` Add `OWNFRAME_GPU_BATCH=0` opt-out toggle and expose `BatchedQuads` / `BatchFlushes` counters for benchmark verification.
- [ ] `P2-4` Run existing `internal/replay` GPU pixel suite (`gpu_pixels_test.go`, `gpu_alpha_pixels_test.go`, `quarter_turn_gpu_test.go`, `layer_test.go`) and verify zero regressions.
- [ ] `P2-5` Verify `examples/login`, `examples/codegen`, `examples/builder/ui-builder`, and `examples/builder/loglens` render pixel-for-pixel within AA tolerance against `OWNFRAME_GPU_BATCH=0`.
- [ ] `P2-6` Verify `chunk_cache.go` interaction: skip baking tiny single-color rect runs into offscreen chunk images when `rectBatch` can draw them directly in 1 call (eliminates offscreen texture churn).
