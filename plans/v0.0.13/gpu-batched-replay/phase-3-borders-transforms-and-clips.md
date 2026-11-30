# Phase 3: Fast algorithms for per-corner radii, transforms, and clips

> **Parent:** [README.md](README.md)
> **Target files:** `internal/replay/sdf_rect.kage`, `internal/replay/gpu_batch.go`, `internal/replay/draw.go`, `internal/replay/xform.go`
> **Status:** Open

---

## Objective

Eliminate the three most common causes of batch flushes in real OwnFrame UIs: asymmetric corner radii (tabs, split buttons, chat bubbles), 2D CSS transforms (`translate`, `scale`, `rotate` during `@keyframes` and `transition`), and masked borders (`border-bottom`, `border-left` on table rows and cards).

---

## Algorithm choices

### 1. Per-corner circular radii without `float32` precision loss

Packing two 12-bit radii into one `float32` approaches `2^24` (`16,777,216`), which leaves no safety margin against `float32` integer precision loss or varying interpolation drift. Instead, use one of two exact options:

- **Preferred: dedicated second Kage shader variant (`sdf_rect_corners.kage`).** Most rects have uniform or zero corner radius and stay in the primary `sdf_rect.kage` batch. For asymmetric circular corners (tabs, split buttons, chat bubbles), flush and draw with `sdf_rect_corners.kage`, which passes the four exact `float32` radii `(rTL, rTR, rBR, rBL)` in `Custom0..Custom3` and selects the active corner via `step(0.0, p.x)` and `step(0.0, p.y)` (passing box size via uniform or `SrcX/SrcY` + uniform).
- **Alternative for single-shader batching:** Pack two whole-pixel radii capped at `511 px` (`floor(rA)*512.0 + floor(rB)`, max `262,143 < 2^18`, giving 6 bits of headroom below `float32`'s `2^24` exact-integer ceiling) and fall back to `fillRoundedNineSlice` for fractional radii or radii above `511 px`.

### 2. Vertex-space 2D affine transforms (zero offscreen layers)

Currently, any op with `op.XformSet && !op.Transform().IsIdentity()` calls `drawXform`, which allocates/reuses an offscreen image or runs `vector.FillPath`. For 2D affine transforms on `DisplayOpFillRect` and `DisplayOpStrokeRect`:

- Apply the 2x3 affine matrix `(a, b, c, d, tx, ty)` directly to the 4 destination quad corners `(DstX, DstY)` on the CPU in Go (8 multiplications per quad).
- Keep `(SrcX, SrcY)` in **untransformed local box pixels** `[0..W, 0..H]`.
- The GPU rasterizer interpolates `SrcX, SrcY` across the rotated/scaled quad automatically, and `sdRoundedBox` evaluates crisp anti-aliased rounded corners at any rotation angle with **zero offscreen render targets** and **zero batch breaks**.
- Scale-aware AA width: compute `scaleInv = 1.0 / max(hypot(a, b), hypot(c, d))` and pass AA feather width or clamp for extreme scales; fall back to `drawXform` for projective 3D transforms (`op.ProjectiveTransformValue()`).

```go
// pushTransformedQuad transforms the 4 quad corners by a 2D affine matrix
// while keeping local SDF coordinates in SrcX/SrcY.
func (b *rectBatch) pushTransformedQuad(
	dst *ebiten.Image,
	x, y, w, h, radius, strokeW float32,
	m [6]float32, // [a, b, c, d, tx, ty]
	clr color.RGBA,
) {
	pad := float32(1.0)
	if strokeW > 0 {
		pad = strokeW*0.5 + 1.0
	}
	corners := [4][2]float32{
		{x - pad, y - pad},
		{x + w + pad, y - pad},
		{x - pad, y + h + pad},
		{x + w + pad, y + h + pad},
	}
	srcs := [4][2]float32{
		{-pad, -pad},
		{w + pad, -pad},
		{-pad, h + pad},
		{w + pad, h + pad},
	}
	// Multiply each corner: dstX = a*cx + c*cy + tx, dstY = b*cx + d*cy + ty
	// Append 4 vertices into b.verts (same DrawTrianglesShader call as untransformed quads).
}
```

### 3. Masked side borders (`StrokeMask != 0`)

Table rows, list dividers, and nav active indicators use `border-bottom: 1px solid ...` or `border-left: 3px solid ...` (`op.StrokeMask != 0`). Instead of flushing the batch to call `strokeMaskedSides`:

- Emit 1 sharp axis-aligned quad per set bit (`top=1, right=2, bottom=4, left=8`) directly into `rectBatch` when corners are sharp (`rx == 0 && ry == 0`).
- This turns a 200-row table with `border-bottom` into 1 batched draw call instead of 200 separate `vector.FillRect` calls.

### 4. Scissor-clip batch preservation

When scrolling containers or overflow boxes clip child ops:

- Keep a `clip image.Rectangle` state on `rectBatch`.
- If a child op's bounds lie **completely inside** the active clip rect (`opBounds.In(clip)`), draw directly to the parent `dst` without calling `dst.SubImage(clip)`, avoiding unnecessary batch flushes.
- Only switch to `dst.SubImage(clip)` (which flushes once) when an op actually crosses the clip boundary.

---

## Checklist

- [ ] `P3-1` Support 4 independent circular corner radii (`rTL, rTR, rBR, rBL`) via a dedicated `sdf_rect_corners.kage` variant (or 9-bit integer packing capped at 511 px with fallback) without exceeding `float32` exact integer range.
- [ ] `P3-2` Add vertex-space 2D affine transform packing (`pushTransformedQuad`) for `DisplayOpFillRect` and `DisplayOpStrokeRect` when `ProjectiveTransformValue()` is absent.
- [ ] `P3-3` Batch sharp masked borders (`op.StrokeMask != 0`, `rx == 0 && ry == 0`) as 1 to 4 straight quads inside `rectBatch`.
- [ ] `P3-4` Add clip-containment fast path so ops fully inside an overflow clip rect stay in the active batch without `SubImage` flushes.
- [ ] `P3-5` Add GPU pixel tests for rotated rounded rects, scaled pills, asymmetric chat-bubble corners, and clipped list rows against the legacy path.
- [ ] `P3-6` Verify `examples/animations` and `examples/motion-conformance` show reduced batch flush counts and identical visual output.
