# GPU-batched replay architecture

This document records the Windows GPU benchmark findings and the architectural rationale for batched Kage SDF rendering in `skialess/ebiten/replay` (extracted from `internal/replay`; tracked in [plans/v0.0.13/gpu-batched-replay/](../plans/v0.0.13/gpu-batched-replay/README.md)).

## 1. Windows GPU benchmark findings

Measured on `windows/amd64` (24 CPUs, Go `1.26.11`, `1280x720`, DirectX 11 via Ebiten `v2.10.6`, VSync off, DPI scale `1.50`) using an out-of-tree Windows harness (a reproducible in-repo benchmark is scheduled in Phase 1 `P1-6` before Phase 2 starts).

The test scene rendered 16 breathing rounded cards, 64 animated spectrum bars, and 160 orbiting rounded orbs (**240 animated rounded elements** base, plus 5x = 1,200 and 10x = 2,400 stress runs). Every OwnFrame phase ran on the vector replay path (`bitmap=false`), and all six phases ran inside the same Ebiten window.

Note: The Direct GPU rows below are a **synthetic shader-only upper bound** (they skip layout, text, hit-testing, and clip trees). Real OwnFrame replay with `rectBatch` is evaluated against the Phase 4 targets (`>= 180 FPS` at 240 elements, `>= 120 FPS` at 1,200 elements).

| Pipeline | Elements | **FPS** | Avg frame | Update CPU | **Draw CPU** | **Heap alloc / frame** | GC cycles |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| OwnFrame codegen HTML (`strings.Builder` -> `Redraw` -> replay) | 240 | **10.8** | 92.30 ms | 7.74 ms | **62.19 ms** | **8.42 MB** (60,509) | 12 |
| OwnFrame retained frame (`SetTick` mutating `DisplayOp` -> replay) | 240 | **37.8** | 26.46 ms | 0.17 ms | **24.81 ms** | **2.25 MB** (22,830) | 12 |
| OwnFrame retained frame (5x stress) | 1,200 | **1.3** | 757.26 ms | 0.07 ms | **518.42 ms** | **62.49 MB** (288,843) | 5 |
| Direct GPU Kage SDF (1 batched draw call) | 240 | **250.4** | 3.99 ms | 0.025 ms | **0.021 ms** | **974 B** (36) | 0 |
| Direct GPU Kage SDF (1 batched draw call, 5x) | 1,200 | **210.6** | 4.75 ms | 0.243 ms | **0.092 ms** | **969 B** (36) | 0 |
| Direct GPU Kage SDF (1 batched draw call, 10x) | 2,400 | **140.3** | 7.13 ms | 0.538 ms | **0.253 ms** | **965 B** (36) | 0 |

Key ratios from the run:

- At 240 elements, batched Kage SDF is **23.1x faster** than full codegen HTML redraw and **6.6x faster** than retained `SetTick` replay.
- At 1,200 elements, batched Kage SDF is **159.5x faster** than retained `SetTick` replay (`210.6` vs `1.3 FPS`).
- Batched Kage SDF stays under **1 KB/frame** with **0 GC cycles**, compared to **2.25 MB to 62.5 MB/frame** in the current replay path.

## 2. Why animations slow down even with `ownframegen`

`cmd/ownframegen` eliminates `html/template` reflection when building HTML strings and typed DOM patches, which speeds up template execution. During dense animations, however, `Draw` inside `skialess/ebiten/replay` and `internal/window` is the primary bottleneck:

- In the codegen HTML run, HTML generation, Blinkless parsing, CSS cascade, and layout (`Update`) took **7.74 ms**, while `Draw` took **62.19 ms**.
- When HTML parsing and layout are removed completely (`SetTick` mutating `layout.DisplayOp` in place), `Draw` still took **24.81 ms** at 240 elements and **518.42 ms** at 1,200 elements.

Two mechanisms cause that cost:

1. **Per-op CPU corner and raster caches thrash during animation.** `skialess/ebiten/replay` (`shapes.go` and `borders.go`) bakes rounded corners into `corner_cache.go` and `raster_cache.go`. When sizes, radii, or colors change every frame, cache keys miss, new textures are allocated and uploaded to Ebiten's atlas, and GC pressure spikes.
2. **256 px tile-grid repainting multiplies draw calls on dense motion.** `internal/window/replay_tile.go` splits the viewport into 256x256 offscreen tiles. That works well for scrolling static documents, but when most of the viewport animates every frame, repainting and blitting 15 to 30 offscreen tiles adds overhead that a single batched viewport draw avoids.

## 3. How 777 CSS properties map to 8 draw operations

Blinkless acts as a compiler that reduces all 777 implemented CSS properties down to a fixed display list (`*layout.Display`). In `skialess/ebiten/replay`, the entire renderer dispatches on 8 operation kinds:

```text
  777 CSS properties (flexbox, grid, margin, padding, colors, borders, radii,
  position, z-index, calc(), variables, hover, keyframes, transitions, fonts...)
                              |
                              v   blinkless (pure Go, platform-agnostic)
                     8 DisplayOp kinds:
  +-----------------------------------------------------------------------+
  | 1. DisplayOpFillRect   (backgrounds, cards, pills)    | BATCHED (SDF) |
  | 2. DisplayOpStrokeRect (borders, outlines)            | BATCHED (SDF) |
  | 3. DisplayOpLine       (rules, underlines, dividers)  | BATCHED, axis |
  |                                                       | aligned only  |
  +-----------------------------------------------------------------------+
  | 4. DisplayOpGridRun    (table/grid lines)             | legacy painter|
  | 5. DisplayOpText / Bullet (glyph atlas)               | GPU, one draw |
  |                                                       | per op        |
  | 6. DisplayOpImage         (PNG/JPEG/SVG textures)     | GPU, one draw |
  |                                                       | per op        |
  | 7. DisplayOpPath          (arbitrary SVG/vector paths)| vector path   |
  | 8. Layer groups           (blend, backdrop-filter)    | Kage layers,  |
  |                                                       | not batched   |
  +-----------------------------------------------------------------------+
```

Only kinds 1 to 3 enter the batched Kage SDF stream. Kinds 4 to 8 are drawn on the GPU already, but each op or group is its own draw call (or several), and each one flushes the open batch.

What the batcher takes, and what it does not:

| Taken by the batcher | Painted by the legacy painters (each one flushes the batch) |
| --- | --- |
| Sharp and rounded fills, one radius or four circular radii | Elliptical corners |
| Uniform borders (one circular radius) and masked sharp borders | Dashed borders, and borders with four different radii |
| Horizontal and vertical solid lines | Diagonal lines |
| Fills and borders under rotation, mirror or uniform scale | Skewed, non-uniformly scaled or projective transforms, and transformed shapes with an overflow clip |
| | Grid runs, text, bullets, images and paths |
| | Blend, isolation, mask and backdrop-filter groups |
| | `box-shadow`, gradients and `clip-path`, when they arrive as paths, images or groups |

Why porting 777 CSS properties one by one is unnecessary:

1. **Over 450 layout and cascade properties resolve before draw.** Properties like `display: flex`, `grid-template-columns`, `justify-content`, `margin`, `padding`, `gap`, `position`, `calc()`, `var()`, `@media`, and `:hover` turn into plain coordinates and paint attributes (`X, Y, W, H, R, G, B, Alpha, Radius, Width, Transform`) inside Blinkless. The GPU only receives positioned boxes. Property support itself is unchanged by this work.
2. **Text, images, blend modes, and backdrop blur already run on the GPU,** but not through the batcher. `skialess/ebiten/replay` uses Ebiten's glyph atlas for text, GPU textures for images, and `group_blend.kage` / `backdrop_blur.kage` Kage shaders. They cost one or more draw calls per op.
3. **Upgrading the rect, border and line cases in `skialess/ebiten/replay` speeds up every property that produces a box, card, pill, border or divider,** so those enter the batched stream automatically. Pages dominated by text, images or layers gain less: on `ownframe-examples/motion-conformance`, text between boxes still leaves about 22 flushes and 41 legacy-painted ops per frame (Windows, 144 Hz).

The next steps are tracked in [plans/v0.0.13/gpu-batched-coverage/README.md](../plans/v0.0.13/gpu-batched-coverage/README.md).

## 4. Architectural boundary and portability

Putting the GPU batcher inside `skialess/ebiten/replay` (instead of bypassing Blinkless in `ownframegen` or importing Ebiten into Blinkless) preserves three guarantees:

- **Full Ebiten cross-platform portability.** The fast path uses `ebiten.NewShader` and `DrawTrianglesShader` with standard Kage. Ebiten compiles the same Kage shader to DirectX 11 (Windows), OpenGL (Linux), Metal (macOS), OpenGL ES (Android), and WebGL (Wasm) with zero platform-specific GPU code.
- **Zero breaking changes for apps and tools.** `ownframe.Page`, `cmd/ownframegen`, `ui` builders (`ui.Mount`, `*ui.Element`), `components/chadcn`, Blinkless (777 implemented CSS properties), accessibility bridges (UIA, AT-SPI, TalkBack), IME, forms, and DevTools stay unchanged.
- **Exact CSS paint order with automatic fallback.** Any op the SDF batcher does not handle (`box-shadow`, `filter`, CSS `linear-gradient`/`radial-gradient`, `clip-path`, elliptical corners, dashed borders, SVG paths, text, images, blend/isolation layers, 3D projective transforms) flushes the open vertex batch and executes the existing `skialess/ebiten/replay` painter in order. Because `box-shadow`, gradients, and `clip-path` are common in `components/chadcn`, the fallback path stays first-class.

## 5. Status

The batcher is implemented in `skialess/ebiten/replay` (`sdf_rect.kage`, `sdf_rect_corners.kage`, `gpu_batch.go`, `gpu_batch_ops.go`) and the tile bypass in `internal/window/replay.go`. `OWNFRAME_GPU_BATCH=0` turns the batcher off for A/B comparison, `OWNFRAME_GPU_BATCH_PHASE3=0` keeps it to plain rects, uniform rounded fills, uniform borders and lines (no per-corner radii, masked borders, transforms or clip containment), and `/debug/state` (debug builds) reports the batch counters. Measurements are in `BENCHMARKS.md` (section 3): on Windows DirectX 11 the batched path holds 4.3 to 4.8 ms per frame from 240 to 2,400 elements, 18.6x to 375x faster than the legacy painters, with Linux software OpenGL alongside. Open items are tracked in the plans.

For the full phase-wise implementation checklist, shader design, and verification gates, see [plans/v0.0.13/gpu-batched-replay/README.md](../plans/v0.0.13/gpu-batched-replay/README.md).
