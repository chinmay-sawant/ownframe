# v0.0.14 - GPU batch coverage: text, grids, images, paths, groups and fallback shapes

> **Parent:** [plans/v0.0.13/gpu-batched-replay/README.md](../../v0.0.13/gpu-batched-replay/README.md) and [documentation/gpu-rendering-architecture.md](../../../documentation/gpu-rendering-architecture.md)
> **Target packages:** `internal/replay`, `internal/window`, `internal/page` (counters only)
> **Status:** Open (0 of 7 phases started)
> **Estimated effort:** about 8 to 10 weeks for phases 1 to 6; phase 7 is open-ended, and each slice stands alone
> **Public API impact:** None planned. Every slice keeps the legacy painter as the fallback, so output stays correct when a slice is switched off.

---

## Overview

v0.0.13 put fills, borders and lines through one batched Kage SDF stream. Everything else still flushes that stream and is painted by its own code. That is the next ceiling: on Windows (144 Hz) `examples/animations` still issues about 6.6 flushes and paints 7.6 ops the legacy way per frame, and `examples/motion-conformance` about 22.0 flushes and 41.0 legacy ops, even though the frame already costs only about 0.5 ms of draw. Text between boxes is the main cause.

This plan lists every thing the batcher still does not take and groups the work into phases, so each group can be taken, measured, and switched off on its own.

## What is not batched today

| Group | Items |
| --- | --- |
| Text | `DisplayOpText` and `DisplayOpBullet`: glyphs are drawn one op at a time from Ebiten's glyph atlas and always flush the batch |
| Grid lines | `DisplayOpGridRun` |
| Images and paths | `DisplayOpImage` (PNG, JPEG, SVG textures) and `DisplayOpPath` (SVG paths, corner-shape paths) |
| Layers and groups | blend, isolation, mask, opacity and backdrop-filter groups, which use `group_blend.kage` and `backdrop_blur.kage` |
| Shapes that fall back | elliptical corners, dashed borders, diagonal lines, skewed or projective transforms, borders with four different radii, transformed shapes with an overflow clip |
| Effects that arrive as paths, images or groups | `box-shadow`, gradients, `clip-path` |

## Executive Summary

- **Measure first** (phase 1): there is no per-kind fallback counter, so today nobody can say which op kind causes the flushes on a given page. Phase 1 adds one and a text-heavy benchmark scene, and sets numeric targets for the later phases.
- **Cheap wins before hard ones** (phases 2 and 3): grid runs and the simple fallback shapes become batch quads or SDF cases with no new texture handling.
- **The hard part is text** (phase 4): Ebiten owns its glyph atlas, so a combined shader that draws glyphs inside the batch needs either access to the atlas or a glyph atlas of our own. The phase starts with a go/no-go spike, and keeps the legacy text path if the spike fails.
- **Images, paths, groups and effects** (phases 5 to 7) follow once the textured-quad path from phase 4 exists.
- **Rules that hold for every phase:** paint order is exact, the legacy painter stays as the fallback, `OWNFRAME_GPU_BATCH=0` still restores it, and a slice is only ticked with a before and after measurement on Windows DirectX 11 and a pixel check against the legacy painter.

## Baselines and targets

Measured on Windows DirectX 11, 144 Hz monitor, uncapped, from `BENCHMARKS.md`:

| Page | FPS | Flushes / frame | Legacy-painted ops / frame |
| --- | ---: | ---: | ---: |
| `examples/animations` | 657 | 6.4 | 7.4 |
| `examples/motion-conformance` | 544 | 24.6 | 44.3 |

Targets (to be confirmed in phase 1 once the per-kind counters exist): at least 80% fewer legacy-painted ops and at least 60% fewer flushes per frame on both pages after phases 2 to 4, with no pixel regression.

---

## Phase 1: Measure what flushes the batch

> **Goal:** know which op kind and which reason ends each batch, and have a scene where text is the cost.

### 1.1 Per-kind fallback counters

- [ ] `C1-1` Add `FallbackByKind` (text, bullet, image, path, grid, group, rect, line) to `BatchStats` in `internal/replay/gpu_batch.go`, counted where `drawOpAt` takes the legacy path.
- [ ] `C1-2` Add `FallbackByReason` for rect and line ops the classifier rejects (elliptical corners, dashed border, diagonal line, skew or projective transform, per-corner border, transformed with overflow clip), counted in `classifyBatch`.
- [ ] `C1-3` Count group boundaries (`paintGroup` flushes) separately from op fallbacks.
- [ ] `C1-4` Report all three under `rendering` in `/debug/state` (`ownframe_debug` builds). Do not add DevTools rows: the maximized Frame tab has no room (`TestDevFrameRowsFitMaximizedDock`).
- [ ] `C1-5` Unit tests for the counters and the classifier reasons.

### 1.2 Benchmarks and targets

- [ ] `C1-6` Extend `BenchmarkGPUBatchedReplay` (`internal/replay/gpu_batch_bench_test.go`) with a text-heavy scene: cards with a title and body text, so text sits between every pair of boxes.
- [ ] `C1-7` Re-run `examples/animations` and `examples/motion-conformance` on Windows with the new counters and record the per-kind split in `BENCHMARKS.md`.
- [ ] `C1-8` Fix the numeric targets in the table above from that split, and write them into this file.

---

## Phase 2: Grid lines and the simple fallback shapes

> **Goal:** take the shapes that need no texture and no new attribute slots.

### 2.1 Grid runs

- [ ] `C2-1` Find how `DisplayOpGridRun` encodes its lines (`drawGrid` in `internal/replay/draw.go`) and list the cases (plain table lines, dashed, with transforms).
- [ ] `C2-2` Expand a plain grid run into axis-aligned quads in `classifyBatch` and `tryBatchOp`, with the same pixel snapping as `drawGrid`.
- [ ] `C2-3` Keep dashed or transformed grid runs on the legacy painter, and count them under `FallbackByReason`.
- [ ] `C2-4` Pixel-parity test: a table page, batched against legacy, byte-equal for snapped lines.

### 2.2 Diagonal lines

- [ ] `C2-5` Add a capsule SDF case to `sdf_rect.kage` (or a small `sdf_line.kage`) for diagonal solid lines with square caps, as `drawSegment` draws them.
- [ ] `C2-6` Parity test against `drawSegment` for several angles and widths, within the edge tolerance used by `TestGPURectBatchParity`.

### 2.3 Elliptical corners

- [ ] `C2-7` Spike: pick an ellipse distance for the corner shader (scale space by the radii and use the circle SDF scaled by the mean radius, against an exact iterative ellipse distance). Record the maximum error in pixels for radii up to 127.75 px.
- [ ] `C2-8` If the error stays under 0.5 px, add elliptical radii to `sdf_rect_corners.kage` (extra packed floats, or a third variant) and drop the `rx == ry` rejection for fills.
- [ ] `C2-9` Same for uniform borders. If the error is too large, keep the fallback and record the number here.
- [ ] `C2-10` Parity tests for fills and borders with `border-radius: 40px / 20px`-style corners.

### 2.4 Borders with four different radii

- [ ] `C2-11` Add a stroke width slot to the corners path. The corners shader has no spare custom value, so choose between a third shader variant that packs three radii per float, and a second vertex attribute pass. Record the choice.
- [ ] `C2-12` Implement the chosen variant, batch borders with four circular radii, and add a parity test for a chat-bubble border.

---

## Phase 3: Transforms and clips

> **Goal:** remove the transform and clip cases that still flush.

### 3.1 Skewed and non-uniformly scaled transforms

- [ ] `C3-1` Pass the per-axis scale and skew to the shader (the rect shader's custom values are full; use a second variant) so the 1 px anti-aliasing ramp stays one device pixel under a skew. Kage has no `dFdx`.
- [ ] `C3-2` Take affine transforms that are not similarities in `pushTransformed`, and keep `uniformScale` as the fast path.
- [ ] `C3-3` Parity tests for skewX, skewY, non-uniform scale and a matrix with all six terms, against the raster-cache blit.

### 3.2 Projective transforms

- [ ] `C3-4` Spike: Kage interpolates `SrcX/SrcY` without perspective correction, so a projective quad would need the divide by w in the shader. Check whether a per-vertex `1/w` in a custom value is enough.
- [ ] `C3-5` If the spike works, add a projective variant. If it does not, keep the legacy fallback and record why here.

### 3.3 Transformed shapes with an overflow clip

- [ ] `C3-6` Take a transformed shape whose overflow clip contains it: use the existing clip-containment path (`registerClip`) for the quad bounds.
- [ ] `C3-7` For a transformed shape that crosses its clip, draw into `clipImage(dst, clip)` and keep the batch running on that target, with one flush on the way in and out, instead of a legacy blit.
- [ ] `C3-8` Parity tests: a rotated card inside a scrolling container, fully inside and half outside the clip.

---

## Phase 4: Text

> **Goal:** stop text from ending the batch. This phase starts with a go or no-go spike.

### 4.1 Spike: what the batch can draw glyphs from

- [ ] `C4-1` Read how `internal/replay/text.go` and `text_cache.go` draw a run (`drawTextRun`, the baked run cache, `drawXformText`) and list every path (plain, spaced, fake bold, dimmed, shifted, projected, quarter-turn).
- [ ] `C4-2` Check whether Ebiten's `text/v2` exposes the glyph images or atlas pages. If it does not, the batch cannot sample them.
- [ ] `C4-3` Prototype A: a combined shader (`sdf_rect_text.kage`) that samples `Images[0]` for glyph quads and computes SDF for rect quads, in one `DrawTrianglesShader` call, fed from a glyph atlas the renderer owns.
- [ ] `C4-4` Prototype B: keep Ebiten's per-glyph draws but order them so a text run costs one switch in and one out of the batch (measure the draw calls, not guess).
- [ ] `C4-5` Compare on `motion-conformance` and the text-heavy scene from `C1-6`: draw calls per frame, frame time, memory. **Gate:** continue only if one prototype cuts legacy-painted ops by at least half with no pixel change; otherwise write the result here and stop phase 4.

### 4.2 Own glyph atlas (only if prototype A wins)

- [ ] `C4-6` Rasterize glyphs with `go-text/typesetting` into a renderer-owned atlas image, keyed by face, size, glyph and sub-pixel phase (the same phase rule as `textPhase`).
- [ ] `C4-7` Evict and rebuild the atlas on idle park (`Renderer.SetIdle`) and on `Close`, and cap its size like the other caches.
- [ ] `C4-8` Emit glyph quads from `drawText` into the batch with the run's colour, opacity and clip.
- [ ] `C4-9` Handle the text paths one at a time, each behind the legacy fallback: plain, letter-spacing, fake bold, dim, emoji, rotated, quarter-turn, projected.
- [ ] `C4-10` Pixel parity for each path against the legacy painter on the text checks already in `TestGPUVisibleParity`, with a stated tolerance.
- [ ] `C4-11` Bullets (`DisplayOpBullet`) through the same path.

### 4.3 Accessibility and metrics

- [ ] `C4-12` Confirm UIA, AT-SPI and TalkBack trees and caret and selection geometry do not depend on how text is painted (they read the display list, not pixels), with a test per bridge that has one.

---

## Phase 5: Images and paths

> **Goal:** draw textured quads and simple paths without a flush each. Needs the textured-quad path from phase 4 (`kindImage`).

### 5.1 Images

- [ ] `C5-1` Add `kindImage` to `rectBatch`: textured quads with the source image bound as `Images[0]`; flush when the source image changes.
- [ ] `C5-2` Take `DisplayOpImage` for axis-aligned and affine placements, with the same linear filter and colour scale as `drawImage`.
- [ ] `C5-3` Sort nothing: images keep paint order, so a batch of images from different sources flushes at each source change. Count those switches under `FallbackByReason`.
- [ ] `C5-4` Parity tests for PNG, JPEG, SVG-rasterized and emoji images, scaled and rotated.

### 5.2 Paths

- [ ] `C5-5` Inventory the paths blinkless emits (corner-shape bevel and scoop, SVG shapes, projected shapes) and sort them: convex polygon, rounded polygon, arbitrary.
- [ ] `C5-6` Take convex polygons as a triangle fan with an analytic edge-distance anti-aliasing shader, so simple corner-shape boxes no longer flush.
- [ ] `C5-7` Keep arbitrary paths on `vector.FillPath`, and group runs of them so they cost one flush each, not one per op.
- [ ] `C5-8` Parity tests using the existing path golden pictures (`checkPathGolden`, `checkPathXform`, `checkPathGroup`).

---

## Phase 6: Layers and groups

> **Goal:** stop groups from costing a flush plus an offscreen layer when they do not need one.

### 6.1 Cheap groups

- [ ] `C6-1` Classify groups: opacity only, normal blend with a single child, isolation without a blended descendant (`needsLayer` already skips the last), mask, filter, backdrop filter.
- [ ] `C6-2` For an opacity-only group of batchable ops, multiply the opacity into each quad's colour and draw them in the batch with no layer. Verify overlap behaviour: overlapping children must still composite as a unit, so only take groups whose children do not overlap.
- [ ] `C6-3` Parity tests for opacity groups with overlapping and non-overlapping children.

### 6.2 Fewer layers and flushes

- [ ] `C6-4` Composite a finished layer as a textured quad inside the batch (needs `kindImage`) instead of `dst.DrawImage` after a flush.
- [ ] `C6-5` Reuse the layer scratch image across sibling groups in one frame, and measure allocations per frame with `testing.AllocsPerRun`.
- [ ] `C6-6` Keep blend-mode groups and backdrop filters on their Kage shaders; write the reason here (they read the backdrop, so they cannot join a batch).
- [ ] `C6-7` Count group flushes by group kind in `FallbackByReason` to show what is left.

---

## Phase 7: Effects that arrive as paths, images or groups

> **Goal:** `box-shadow`, gradients and `clip-path` stop being the slow path in `components/chadcn`.

### 7.1 Find out how they reach replay

- [ ] `C7-1` For each of `box-shadow`, `linear-gradient`, `radial-gradient`, `conic-gradient` and `clip-path` (inset, circle, ellipse, polygon), render a one-box page and record which `DisplayOp` kinds come out of blinkless. This decides each slice below.

### 7.2 box-shadow

- [ ] `C7-2` Add an analytic blurred rounded-rect shadow to the rect shader (the error-function approximation of a Gaussian over the box SDF), so an outer shadow is one quad.
- [ ] `C7-3` Inset shadows and spread, with a parity test against the current painter within a stated tolerance.

### 7.3 Gradients

- [ ] `C7-4` Two-stop linear gradients that run along an axis: per-vertex colours interpolate for free, so take them as a quad with four vertex colours.
- [ ] `C7-5` Multi-stop and radial gradients: add a gradient shader with a small stop table in the vertex custom values, or a 1D ramp texture. Pick one and record why.
- [ ] `C7-6` Parity tests for each gradient kind, including a gradient under a rounded corner.

### 7.4 clip-path

- [ ] `C7-7` `inset()`, `circle()` and `ellipse()` as SDF masks applied in the shader of the clipped quads.
- [ ] `C7-8` `polygon()` stays on the legacy path unless the polygon is convex and small; record the rule.

---

## Verification gates

Every phase, before it is marked complete:

1. **Unit, race and lint:** `make test`, `make test-race`, `make lint` and `make graphics-check` pass in CI on the PR.
2. **Pixel checks:** the new parity tests pass on desktop OpenGL, and the two shared checks (`TestGPURectBatchParity`, `TestGPUTieEdgesMatchLegacyFill`) still pass in a WebGL build.
3. **Real GPU:** the Windows DirectX 11 benchmark and the two example pages are re-run, and the numbers are added to `BENCHMARKS.md` next to the baseline above. Phones: the Pixel 7 `gpu-bench` run still draws the same picture.
4. **Kill switches:** `OWNFRAME_GPU_BATCH=0` still restores the legacy painters for every slice, and a per-phase switch (like `OWNFRAME_GPU_BATCH_PHASE3=0`) is added for each new class so a regression can be isolated.
5. **Docs:** `documentation/gpu-rendering-architecture.md` is updated so its table of what the batcher takes matches the code.

## Dependencies

- Phase 1 comes first: every later gate uses its counters.
- Phases 2 and 3 are independent of each other and of phase 4.
- Phases 5 and 6 need `kindImage`, which phase 4 (prototype A) or phase 5.1 introduces; whichever starts first builds it.
- Phase 7 needs phase 1 and its own first slice (`C7-1`), and, for gradients with many stops, the textured path.

## Open questions

- Does Ebiten's `text/v2` expose enough of its atlas to sample from? Phase 4 spike (`C4-2`).
- Is an owned glyph atlas acceptable for memory on Android? `C4-7` caps it; the Pixel 7 run decides.
- Which of these effects does `components/chadcn` actually use per page? `C7-1` and the page counters from phase 1 answer it.
