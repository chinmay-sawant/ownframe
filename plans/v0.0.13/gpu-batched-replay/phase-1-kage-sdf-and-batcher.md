# Phase 1: Kage SDF shader and zero-alloc vertex batcher

> **Parent:** [README.md](README.md)
> **Target files:** `internal/replay/sdf_rect.kage`, `internal/replay/gpu_batch.go`, `internal/replay/gpu_batch_test.go`, `internal/replay/gpu_batch_pixels_test.go`
> **Status:** Complete

---

## Objective

Build a self-contained GPU rectangle batcher inside `internal/replay` that renders solid rectangles, circular rounded rectangles (uniform radius first, then per-corner radii), and uniform rounded strokes in one `DrawTrianglesShader` call with zero per-frame heap allocations after warmup.

---

## Algorithm design

### 1. Analytical SDF for rounded rectangles (Inigo Quilez)

Instead of tessellating arcs on the CPU or baking corner alpha masks into an LRU cache, compute the exact Euclidean signed distance from each pixel `p` (centered in the box) to the rounded box boundary:

```text
q = abs(p) - halfSize + radius
d = min(max(q.x, q.y), 0.0) + length(max(q, 0.0)) - radius
```

- `d < 0` is inside the shape, `d == 0` is the exact edge, `d > 0` is outside.
- Analytical 1 px anti-aliasing: `alpha = 1.0 - smoothstep(-0.5, 0.5, d)` (or `fwidth`-free fixed `0.5` pixel ramp because Kage runs in pixel coordinates via `//kage:unit pixels`).
- For a stroke of width `strokeW` centered on the boundary (matching `borders.go`), the signed distance to the stroke shell is `abs(d) - strokeW*0.5`.

### 2. Vertex attribute packing (`ebiten.Vertex`)

Ebiten's `ebiten.Vertex` provides `DstX, DstY`, `SrcX, SrcY`, `ColorR, ColorG, ColorB, ColorA`, and `Custom0..Custom3` (12 `float32` values per vertex) with zero uniform-buffer switches between quads:

| Field | Meaning |
| --- | --- |
| `DstX, DstY` | Destination pixel coordinate on `dst` (supports 2D affine transform in Phase 3) |
| `SrcX, SrcY` | Local pixel coordinate inside the box `[0..W, 0..H]` (expanded by `0.5*strokeW + 1` px AA pad for strokes) |
| `ColorR..ColorA` | Unpremultiplied RGBA color in `[0..1]` |
| `Custom0, Custom1` | Box `W, H` in pixels |
| `Custom2` | Corner radius `r` in pixels (`0` for sharp rects) |
| `Custom3` | Mode and stroke width: `0` = filled rect, `> 0` = stroke width in pixels |

### 3. Chunked `uint16` index table

`DrawTrianglesShader` takes `[]uint16` indices (hard ceiling: `65,535 / 4 = 16,383` quads). To keep the per-`Renderer` vertex arena compact (~768 KB), this batcher caps each chunk at `maxBatchQuads = 4096` (`16,384` vertices, `24,576` indices). Allocate the index slice lazily up to `maxBatchQuads` once per `Renderer`, reuse the backing `[]ebiten.Vertex` slice (`verts = verts[:0]`), and auto-flush whenever `b.quads == maxBatchQuads`.

---

## Reference code snippets

### `internal/replay/sdf_rect.kage`

```go
//kage:unit pixels
package main

func sdRoundedBox(p vec2, halfSize vec2, r float) float {
	q := abs(p) - halfSize + vec2(r, r)
	return min(max(q.x, q.y), 0.0) + length(max(q, vec2(0.0, 0.0))) - r
}

func Fragment(dstPos vec4, srcPos vec2, col vec4, custom vec4) vec4 {
	size := custom.xy
	radius := custom.z
	strokeW := custom.w

	halfSize := size * 0.5
	p := srcPos - halfSize
	r := min(radius, min(halfSize.x, halfSize.y))

	d := sdRoundedBox(p, halfSize, r)

	var cov float
	if strokeW > 0.0 {
		// Centered stroke shell matching strokeRectNineSlice (x-half .. x+half).
		sd := abs(d) - strokeW*0.5
		cov = 1.0 - smoothstep(-0.5, 0.5, sd)
	} else if r <= 0.0 {
		// Sharp axis-aligned rect: full coverage inside snapped bounds.
		cov = 1.0
	} else {
		cov = 1.0 - smoothstep(-0.5, 0.5, d)
	}

	if cov <= 0.001 {
		discard()
	}

	a := col.a * cov
	return vec4(col.rgb*a, a)
}
```

### `internal/replay/gpu_batch.go`

```go
package replay

import (
	_ "embed"
	"image/color"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed sdf_rect.kage
var sdfRectKageSrc []byte

const (
	maxBatchQuads     = 4096 // 16,384 vertices, well below uint16 max (65,535)
	initialBatchQuads = 256
)

var (
	sdfRectShaderOnce sync.Once
	sdfRectShader     *ebiten.Shader
	sdfRectShaderErr  error
)

func loadSDFRectShader() (*ebiten.Shader, error) {
	sdfRectShaderOnce.Do(func() {
		sdfRectShader, sdfRectShaderErr = ebiten.NewShader(sdfRectKageSrc)
	})
	return sdfRectShader, sdfRectShaderErr
}

type rectBatch struct {
	dst    *ebiten.Image
	verts  []ebiten.Vertex
	inds   []uint16
	quads  int
	shader *ebiten.Shader
}

func (b *rectBatch) begin(dst *ebiten.Image) bool {
	if b.shader == nil {
		sh, err := loadSDFRectShader()
		if err != nil {
			return false
		}
		b.shader = sh
	}
	if b.dst != nil && b.dst != dst {
		b.flush()
	}
	b.dst = dst
	return true
}

func (b *rectBatch) ensureIndices(quads int) {
	need := quads * 6
	if len(b.inds) >= need {
		return
	}
	startQuad := len(b.inds) / 6
	if cap(b.inds) < need {
		next := make([]uint16, need)
		copy(next, b.inds)
		b.inds = next
	} else {
		b.inds = b.inds[:need]
	}
	for q := startQuad; q < quads; q++ {
		v := uint16(q * 4)
		i := q * 6
		b.inds[i+0] = v + 0
		b.inds[i+1] = v + 1
		b.inds[i+2] = v + 2
		b.inds[i+3] = v + 1
		b.inds[i+4] = v + 3
		b.inds[i+5] = v + 2
	}
}

func (b *rectBatch) pushQuad(dst *ebiten.Image, x, y, w, h, radius, strokeW float32, clr color.RGBA) {
	if clr.A == 0 || w <= 0 || h <= 0 {
		return
	}
	if !b.begin(dst) {
		return
	}
	if b.quads >= maxBatchQuads {
		b.flush()
	}

	// Expand quad bounds for stroke half-width + 1 px AA margin.
	pad := float32(0)
	if strokeW > 0 {
		pad = strokeW*0.5 + 1.0
	} else if radius > 0 {
		pad = 1.0
	}

	dx0, dy0 := x-pad, y-pad
	dx1, dy1 := x+w+pad, y+h+pad
	sx0, sy0 := -pad, -pad
	sx1, sy1 := w+pad, h+pad

	cr := float32(clr.R) / 255.0
	cg := float32(clr.G) / 255.0
	cb := float32(clr.B) / 255.0
	ca := float32(clr.A) / 255.0

	b.verts = append(b.verts,
		ebiten.Vertex{DstX: dx0, DstY: dy0, SrcX: sx0, SrcY: sy0, ColorR: cr, ColorG: cg, ColorB: cb, ColorA: ca, Custom0: w, Custom1: h, Custom2: radius, Custom3: strokeW},
		ebiten.Vertex{DstX: dx1, DstY: dy0, SrcX: sx1, SrcY: sy0, ColorR: cr, ColorG: cg, ColorB: cb, ColorA: ca, Custom0: w, Custom1: h, Custom2: radius, Custom3: strokeW},
		ebiten.Vertex{DstX: dx0, DstY: dy1, SrcX: sx0, SrcY: sy1, ColorR: cr, ColorG: cg, ColorB: cb, ColorA: ca, Custom0: w, Custom1: h, Custom2: radius, Custom3: strokeW},
		ebiten.Vertex{DstX: dx1, DstY: dy1, SrcX: sx1, SrcY: sy1, ColorR: cr, ColorG: cg, ColorB: cb, ColorA: ca, Custom0: w, Custom1: h, Custom2: radius, Custom3: strokeW},
	)
	b.quads++
}

func (b *rectBatch) flush() {
	if b.quads == 0 || b.dst == nil || b.shader == nil {
		b.verts = b.verts[:0]
		b.quads = 0
		return
	}
	b.ensureIndices(b.quads)
	var opts ebiten.DrawTrianglesShaderOptions
	b.dst.DrawTrianglesShader(b.verts, b.inds[:b.quads*6], b.shader, &opts)
	b.verts = b.verts[:0]
	b.quads = 0
}
```

---

## Implementation notes (as built)

The reference snippets above are the design sketch. The code in `internal/replay` differs in three ways that came out of the pixel parity test:

- **Premultiplied color.** `rgba(op)` returns premultiplied RGBA, so `pushQuad` takes premultiplied color and the shader returns `col * cov`.
- **Straight stroke edges are not anti-aliased, and they use the legacy half-open band `(low, high]`.** The legacy `strokeRectNineSlice` fills straight edges with non-AA `vector.FillRect`, so a 1 px border is one crisp pixel row. A centered SDF band splits it 50/50 across two rows. The shader anti-aliases only the corner arc zone (`q.x > 0 && q.y > 0`) and covers straight edges by pixel center. A center exactly on the band edge goes to the +x/+y side, which is the legacy tie rule (top and left edges inside the box, bottom and right outside).
- **Sharp edges on a pixel centre move by 1/8 px.** The legacy non-anti-aliased fill includes the pixel centred on a quad's high edge and excludes the one on its low edge; GPU rasterizers do the opposite. `tieEdge` nudges only edges that sit within 1/1024 px of a pixel centre. The nudge has to exceed the vertex snap grid: 1/256 px on llvmpipe, but 1/16 px on WebGL (ANGLE), where a 1/64 px nudge was swallowed. `TestGPUTieEdgesMatchLegacyFill` pins it.
- **`pushQuad` returns `bool`.** It returns `false` when the shader failed to compile, so the Phase 2 caller can fall back to the legacy painter. `appendQuad` holds the GPU-free vertex packing so it is unit-testable and allocation-free.

---

## Checklist

- [x] `P1-0a` Cross-backend spike on Linux OpenGL and WebGL: `TestGPURectBatchParity` and `TestGPUTieEdgesMatchLegacyFill` pass on desktop OpenGL (Xvfb, llvmpipe) and in a `js/wasm` build run in headless Chrome (ANGLE/SwiftShader WebGL), covering `ebiten.Vertex.Custom0..3`, Kage `discard()`, `//kage:unit pixels`, and `uint16` index buffers (Windows DirectX 11 was already verified on Ebiten `v2.10.6`).
- [x] `P1-0b` Run the batcher on Android OpenGL ES. The two parity tests are Go test files and cannot run inside an Android app, so `examples/gpu-bench/android` bundles the benchmark scene instead: it starts in `-auto` mode and logs both averages under `GoLog`. On a Pixel 7 (USB debugging over the Windows `adb`, server on port 5038) the Kage shaders compile and draw, and the picture matches the legacy painters (rounded cards, borders, bars, orbs). Batched read 88.3 FPS against 9.8 FPS legacy (9.0x, 240 elements). Pixel parity on GLES is a visual check, not a byte comparison.
- [x] `P1-1` Add `internal/replay/sdf_rect.kage` using `//kage:unit pixels` with `sdRoundedBox`, centered stroke shell, sharp rect fast branch, and premultiplied alpha output.
- [x] `P1-2` Implement `rectBatch` in `internal/replay/gpu_batch.go` with lazy shader compilation, reusable `[]ebiten.Vertex`, grow-on-demand `[]uint16` index table, and `maxBatchQuads = 4096` auto-flush.
- [x] `P1-3` Add `internal/replay/gpu_batch_test.go` covering index generation, `maxBatchQuads` chunk boundaries, `dst` target switches, and zero-alloc `testing.AllocsPerRun` after warmup.
- [x] `P1-4` Add `internal/replay/gpu_batch_pixels_test.go` comparing batched Kage SDF pixels against existing `fillRect` and `drawStrokeRect` for opaque rects, translucent rects, pills (`r = h/2`), circles (`w == h, r = w/2`), and 1 px to 4 px uniform borders. (Asymmetric 4-corner radii stay deferred to Phase 3 `P3-1`.)
- [x] `P1-5` Wire `rectBatch` lifecycle into `Renderer.Close()` and `Renderer.SetIdle()` (release vertex slice backing memory on idle park, keep compiled shader singleton).
- [x] `P1-6` Check in the reproducible 240-element and 1,200-element animated benchmark scene (`internal/replay/gpu_batch_bench_test.go`, `BenchmarkGPUBatchedReplay`) before starting Phase 2 so every subsequent phase measures against the same in-repo workload.
