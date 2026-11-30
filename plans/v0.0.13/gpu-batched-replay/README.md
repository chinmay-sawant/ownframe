# v0.0.13: GPU-batched replay in `internal/replay`

> **Parent:** [plans/README.md](../../README.md)
> **Target packages:** `internal/replay`, `internal/window`
> **Status:** In progress (Phases 1 to 4 implemented; open: `P4-5`)
> **Public API impact:** None (`ownframe.Page`, `ui` builder, `components/chadcn`, `cmd/ownframegen`, and `blinkless` contracts stay unchanged)

---

## Overview

OwnFrame already renders onto the GPU through Ebiten (DirectX 11 on Windows, OpenGL on Linux, Metal on macOS, OpenGL ES on Android, WebGL on Wasm). During dense animations, however, `internal/replay` still dispatches each `layout.DisplayOp` one by one and relies on CPU-baked corner and raster caches plus a 256 px tile grid. When sizes, positions, radii, or colors change every frame, those caches thrash and allocate megabytes per frame.

This plan adds a batched Kage SDF renderer directly inside `internal/replay`. Blinkless keeps owning HTML parsing, CSS cascade (~600 properties), layout, text shaping, hit-testing, and accessibility. OwnFrame keeps Ebiten's cross-platform portability and falls back to the existing `internal/replay` painters for any op the batcher does not handle.

---

## Windows GPU baseline (2026-11-30)

Measured on `windows/amd64` (24 CPUs, Go `1.26.11`, `1280x720`, DirectX 11 via Ebiten `v2.10.6`, VSync off, DPI scale `1.50`) using an out-of-tree Windows harness (a reproducible in-repo benchmark will be committed before Phase 2 starts). Scene: 16 breathing rounded cards, 64 spectrum bars, and 160 orbiting rounded orbs (240 animated elements; also tested at 5x = 1,200 and 10x = 2,400). All OwnFrame phases ran on the vector replay path (`bitmap=false`).

The Direct GPU rows below are a **synthetic shader-only upper bound**: they skip layout, text, hit-testing, and clip trees. Real OwnFrame replay with `rectBatch` is measured against the Phase 4 targets (`>= 180 FPS` at 240 elements, `>= 120 FPS` at 1,200 elements).

| Pipeline | Elements | **FPS** | Avg frame | Update CPU | **Draw CPU** | **Alloc / frame** | GC cycles |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| OwnFrame codegen HTML (`strings.Builder` -> `Redraw` -> replay) | 240 | **10.8** | 92.30 ms | 7.74 ms | **62.19 ms** | **8.42 MB** (60,509) | 12 |
| OwnFrame retained frame (`SetTick` -> `DisplayOp` -> replay) | 240 | **37.8** | 26.46 ms | 0.17 ms | **24.81 ms** | **2.25 MB** (22,830) | 12 |
| OwnFrame retained frame (5x stress) | 1,200 | **1.3** | 757.26 ms | 0.07 ms | **518.42 ms** | **62.49 MB** (288,843) | 5 |
| Direct GPU Kage SDF (1 batched draw call) | 240 | **250.4** | 3.99 ms | 0.025 ms | **0.021 ms** | **974 B** (36) | 0 |
| Direct GPU Kage SDF (1 batched draw call, 5x) | 1,200 | **210.6** | 4.75 ms | 0.243 ms | **0.092 ms** | **969 B** (36) | 0 |
| Direct GPU Kage SDF (1 batched draw call, 10x) | 2,400 | **140.3** | 7.13 ms | 0.538 ms | **0.253 ms** | **965 B** (36) | 0 |

Three takeaways drive the design below:

1. **Draw dominates even without HTML parsing.** Eliminating parse and layout (`SetTick`) still leaves `Draw` at 24.81 ms for 240 elements and 518.42 ms for 1,200 elements.
2. **Batching scales linearly with near-zero GC.** One `DrawTrianglesShader` call handles 2,400 animated SDF rounded rectangles with borders at 140.3 FPS and under 1 KB/frame of heap allocation.
3. **Ebiten keeps full portability.** The fast path uses `ebiten.NewShader` and `DrawTrianglesShader` with standard Kage, so Windows, Linux, macOS, Android, and Wasm all run the same shader code.

---

## Compatibility guarantees

- **Blinkless (~600 CSS properties):** Unchanged. Blinkless still emits `*layout.Display` with no Ebiten or GPU dependency.
- **`cmd/ownframegen` and `ui` builder pattern:** Unchanged. Generated views, `PatchBuilder`, `ui.Mount`, `*ui.Element`, and `components/chadcn` keep their exact API and automatically inherit faster replay.
- **Native host features:** Windows UIA, Linux AT-SPI, Android TalkBack, IME composition, focus order, hit-testing, forms, and DevTools stay intact.
- **Deterministic fallback:** Any op that the SDF batcher does not support (`box-shadow`, `filter`, CSS `linear-gradient`/`radial-gradient`, `clip-path`, elliptical corners, dashed borders, SVG paths, images, text, blend/isolation groups, backdrop filters, projective 3D transforms) flushes the open vertex batch and executes the existing `internal/replay` painter in exact paint order. Several of these (`box-shadow`, gradients, `clip-path`) are common in `components/chadcn`, so the fallback path stays first-class.

---

## Core algorithm choices

| Problem | Current approach | **v0.0.13 algorithm** | Why it is faster |
| --- | --- | --- | --- |
| Rounded fill anti-aliasing | Per-op CPU corner mask cache (`corner_cache.go`) + 9-slice quads + `vector.FillPath` fallback | **Analytical signed distance field (Inigo Quilez `sdRoundedBox`) in Kage** | Zero CPU rasterization, zero texture uploads, exact 1 px smoothstep AA at any radius or DPI scale |
| Rounded uniform border | 9-slice edges + CPU corner arc masks (`borders.go`) or raster cache (`raster_cache.go`) | **Signed distance shell (`abs(d + halfStroke) - halfStroke`) in Kage** | Draws all four edges and all four corners in 2 triangles (1 quad) with zero cache thrashing |
| Draw call submission | 1 to 9 Ebiten draw calls per `DisplayOp` | **Single dynamic vertex batch (`[]ebiten.Vertex` + prebuilt `[]uint16` index table)** | Collapses hundreds of contiguous rect/border ops into 1 `DrawTrianglesShader` call |
| Index buffer limit | N/A | **Chunked flush at `maxBatchQuads = 4096` (`16,384` vertices, well under `uint16` max `65,535`)** | Preallocated once per `Renderer`, keeps the vertex arena compact (~768 KB), zero per-frame index allocation |
| 2D affine transforms (`translate`, `rotate`, `scale`) | Offscreen layer allocation or per-op matrix draw (`xform.go`) | **CPU-transformed quad corners in vertex packing** | 4 matrix-vector multiplies per quad; keeps transformed rects inside the same GPU batch |
| Axis-aligned overflow clips | `dst.SubImage(clip)` breaks batching | **Flush on clip change (Phase 2); optional clip-rect uniform / discard (Phase 3)** | Prevents atlas/target churn while preserving exact CSS overflow clipping |
| Dense animated frames | 256x256 tile grid repaint (`internal/window/replay_tile.go`) | **Direct-viewport bypass when dirty area exceeds threshold** | Avoids repainting and blitting 15-30 offscreen tiles when the whole viewport animates every frame |

---

## Planned file layout

| File | Package | Responsibility |
| --- | --- | --- |
| `internal/replay/sdf_rect.kage` | `replay` | Kage SDF fragment shader for plain rects, rounded fills, uniform rounded borders, and straight side borders |
| `internal/replay/gpu_batch.go` | `replay` | `rectBatch` vertex arena, prebuilt `uint16` index buffer, `pushFillRect`, `pushStrokeRect`, `pushLine`, `flush` |
| `internal/replay/gpu_batch_test.go` | `replay` | Unit tests for vertex packing, chunk boundary flushes, transform math, and fallback triggers |
| `internal/replay/gpu_batch_pixels_test.go` | `replay` | GPU pixel parity tests comparing batched SDF output against existing `fillRect` and `drawStrokeRect` |
| `internal/replay/draw.go`, `renderer.go` | `replay` | Integrate `rectBatch` into `paintRun` / `drawRunDirect` / `drawOpAt`, add `OWNFRAME_GPU_BATCH=0` kill switch, release shader in `Close` |
| `internal/window/replay.go`, `replay_tile.go` | `window` | Bypass 256 px tile grid for high-churn animated frames when batched replay is faster than tile baking |

---

## Follow-on plan

What the batcher still does not take (text, grid lines, images and paths, groups, fallback shapes, and box-shadow, gradients and clip-path) is planned in [../gpu-batched-coverage/README.md](../gpu-batched-coverage/README.md).

---

## Phase index

| Phase | File | Goal | Status |
| --- | --- | --- | --- |
| Phase 1 | [phase-1-kage-sdf-and-batcher.md](phase-1-kage-sdf-and-batcher.md) | Kage SDF shader, `rectBatch` zero-alloc vertex/index arena, pixel parity tests | `[x]` Done |
| Phase 2 | [phase-2-replay-integration-and-fallbacks.md](phase-2-replay-integration-and-fallbacks.md) | Wire batcher into `internal/replay` with strict paint-order flushes and fallback rules | `[x]` Done |
| Phase 3 | [phase-3-borders-transforms-and-clips.md](phase-3-borders-transforms-and-clips.md) | Batched borders, vertex-space 2D affine transforms, and clip-aware batching | `[x]` Done |
| Phase 4 | [phase-4-window-tile-bypass-and-bench.md](phase-4-window-tile-bypass-and-bench.md) | Dense-animation tile bypass, cross-platform validation, and Windows/Linux benchmarks | `[ ]` Open: `P4-5` |
