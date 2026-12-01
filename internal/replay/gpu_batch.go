package replay

import (
	_ "embed"
	"image"
	"image/color"
	"math"
	"os"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed sdf_rect.kage
var sdfRectKageSrc []byte

//go:embed sdf_rect_corners.kage
var sdfCornersKageSrc []byte

const (
	// maxBatchQuads caps one draw call. Four vertices per quad keep every
	// index under the uint16 ceiling of 65,535 (16,383 quads) with margin.
	maxBatchQuads = 4096

	// quadVertices and quadIndices are the vertices and indices of one quad.
	quadVertices = 4
	quadIndices  = 6

	// initialBatchQuads is the vertex arena capacity the first push reserves.
	initialBatchQuads = 256

	// aaPad is the extra pixel margin around a quad for edge anti-aliasing.
	aaPad = 1

	// smoothFill is the stroke-width slot value that marks a transformed
	// fill: negative means anti-aliased edges, and the magnitude is below the
	// shader's stroke threshold.
	smoothFill = -0.001

	// cornerUnit is the packed corner radius step in pixels, and cornerMax
	// the largest packed radius (9 bits), 127.75 px.
	cornerUnit = 0.25
	cornerMax  = 511
	cornerBase = 512

	// tieBias moves a sharp quad edge that sits exactly on a pixel centre,
	// so the pixel goes the way the legacy non-anti-aliased fill sends it:
	// included on the high edge, excluded on the low edge. The GPU
	// rasterizer does the opposite. 1/8 px is above the 1/16 px grid WebGL
	// (ANGLE) snaps vertices to, so it holds on every backend. Edges that
	// miss a centre keep their exact position.
	tieBias = 1.0 / 8

	// pixelCentre is the fractional coordinate of a pixel centre.
	pixelCentre = 0.5

	// tieTolerance is how close to a pixel centre an edge must be to count
	// as sitting on it.
	tieTolerance = 1.0 / 1024

	// maxClipEntries bounds the clip registry between flushes.
	maxClipEntries = 128
)

// batchKind picks the shader a quad needs.
type batchKind uint8

const (
	kindRect batchKind = iota
	kindCorners
)

//nolint:gochecknoglobals // reason: constant lookup table, never written.
var quadTriangles = [quadIndices]uint16{0, 1, 2, 1, 3, 2}

//nolint:gochecknoglobals // reason: one compiled shader per kind serves every Renderer, like the Ebiten context it belongs to.
var (
	sdfRectShaderOnce sync.Once
	sdfRectShader     *ebiten.Shader
	sdfRectShaderErr  error

	sdfCornersShaderOnce sync.Once
	sdfCornersShader     *ebiten.Shader
	sdfCornersShaderErr  error
)

// loadSDFRectShader compiles the rect shader once for the process.
func loadSDFRectShader() (*ebiten.Shader, error) {
	sdfRectShaderOnce.Do(func() {
		sdfRectShader, sdfRectShaderErr = ebiten.NewShader(sdfRectKageSrc)
	})

	return sdfRectShader, sdfRectShaderErr
}

// loadSDFCornersShader compiles the per-corner radii shader once.
func loadSDFCornersShader() (*ebiten.Shader, error) {
	sdfCornersShaderOnce.Do(func() {
		sdfCornersShader, sdfCornersShaderErr = ebiten.NewShader(sdfCornersKageSrc)
	})

	return sdfCornersShader, sdfCornersShaderErr
}

// gpuBatchDefault is read once: OWNFRAME_GPU_BATCH=0 restores the legacy
// per-op painters for A/B comparison.
//
//nolint:gochecknoglobals // reason: process-wide switch read once from the environment.
var gpuBatchDefault = os.Getenv("OWNFRAME_GPU_BATCH") != "0"

// gpuBatchPhase3 is read once: OWNFRAME_GPU_BATCH_PHASE3=0 keeps the batcher
// to plain rects, uniform rounded fills, uniform borders and lines. It turns
// off per-corner radii, masked borders, 2D transforms and clip containment,
// so a run can show how many flushes those features save.
//
//nolint:gochecknoglobals // reason: process-wide diagnostic switch read once from the environment.
var gpuBatchPhase3 = os.Getenv("OWNFRAME_GPU_BATCH_PHASE3") != "0"

// BatchStats counts what the rect batcher did since the last reset.
type BatchStats struct {
	// BatchedQuads is the quads drawn through the batcher.
	BatchedQuads int64
	// BatchFlushes is the DrawTrianglesShader calls issued.
	BatchFlushes int64
	// FallbackOps is the ops painted by the legacy per-op painters.
	FallbackOps int64
}

// QuadsPerFlush reports the batching efficiency, or zero before any flush.
func (s BatchStats) QuadsPerFlush() float64 {
	if s.BatchFlushes == 0 {
		return 0
	}

	return float64(s.BatchedQuads) / float64(s.BatchFlushes)
}

// clipParent records that a clip image is a sub-image of parent at rect.
type clipParent struct {
	parent *ebiten.Image
	rect   image.Rectangle
}

// rectBatch collects rectangle quads for one destination image and draws
// them with a single DrawTrianglesShader call per chunk. A quad is the box
// padded for anti-aliasing; the shader derives coverage from the box-local
// SrcX/SrcY position, so no CPU rasterization or texture upload is needed.
type rectBatch struct {
	off    bool
	dst    *ebiten.Image
	kind   batchKind
	shader *ebiten.Shader
	verts  []ebiten.Vertex
	inds   []uint16
	quads  int
	clips  map[*ebiten.Image]clipParent
	stats  BatchStats
}

// enabled reports whether the batcher takes ops.
func (b *rectBatch) enabled() bool { return gpuBatchDefault && !b.off }

// begin makes dst and kind the batch target, flushing quads queued for
// another image or shader. It reports false when the shader is unavailable,
// so the caller falls back.
func (b *rectBatch) begin(dst *ebiten.Image, kind batchKind) bool {
	if b.dst != nil && (b.dst != dst || b.kind != kind) {
		b.flush()
	}

	if b.shader == nil || b.kind != kind {
		var (
			shader *ebiten.Shader
			err    error
		)
		if kind == kindCorners {
			shader, err = loadSDFCornersShader()
		} else {
			shader, err = loadSDFRectShader()
		}
		if err != nil {
			return false
		}
		b.shader = shader
	}

	b.dst, b.kind = dst, kind

	return true
}

// ensureIndices grows the shared index table to cover quads quads.
func (b *rectBatch) ensureIndices(quads int) {
	need := quads * quadIndices
	have := len(b.inds)
	if have >= need {
		return
	}

	if cap(b.inds) < need {
		next := make([]uint16, have, need)
		copy(next, b.inds)
		b.inds = next
	}
	b.inds = b.inds[:need]

	for quad := have / quadIndices; quad < quads; quad++ {
		base := uint16(quad * quadVertices) //nolint:gosec // reason: quad < maxBatchQuads, so base stays under 65,535.
		i := quad * quadIndices
		for k, offset := range quadTriangles {
			b.inds[i+k] = base + offset
		}
	}
}

// registerClip records that clip is a sub-image of parent covering rect, so
// a quad that lies fully inside rect can join the parent's batch instead of
// forcing a flush at every clip change.
func (b *rectBatch) registerClip(clip, parent *ebiten.Image, rect image.Rectangle) {
	if clip == nil || parent == nil || !gpuBatchPhase3 {
		return
	}
	if b.clips == nil || len(b.clips) >= maxClipEntries {
		b.clips = make(map[*ebiten.Image]clipParent)
	}
	b.clips[clip] = clipParent{parent: parent, rect: rect}
}

// resolve returns the image a quad with the given pixel bounds draws to: the
// registered parent when the quad is fully inside the clip, dst otherwise.
func (b *rectBatch) resolve(dst *ebiten.Image, x0, y0, x1, y1 float32) *ebiten.Image {
	info, ok := b.clips[dst]
	if !ok {
		return dst
	}
	r := info.rect
	if x0 >= float32(r.Min.X) && y0 >= float32(r.Min.Y) && x1 <= float32(r.Max.X) && y1 <= float32(r.Max.Y) {
		return info.parent
	}

	return dst
}

// reserve prepares the batch for one more quad on target, flushing a full
// batch. It reports false when the shader is unavailable.
func (b *rectBatch) reserve(target *ebiten.Image, kind batchKind) bool {
	if !b.begin(target, kind) {
		return false
	}
	if b.quads >= maxBatchQuads {
		b.flush()
		b.dst, b.kind = target, kind
	}
	if b.verts == nil {
		b.verts = make([]ebiten.Vertex, 0, initialBatchQuads*quadVertices)
	}

	return true
}

// tieEdge nudges an edge coordinate that lies on a pixel centre (see tieBias).
func tieEdge(v float32) float32 {
	frac := v - float32(math.Floor(float64(v)))
	if math.Abs(float64(frac)-pixelCentre) < tieTolerance {
		return v + tieBias
	}

	return v
}

// premul unpacks a premultiplied color into vertex channels.
func premul(clr color.RGBA) (r, g, bl, a float32) {
	const channelMax = 255.0

	return float32(clr.R) / channelMax, float32(clr.G) / channelMax,
		float32(clr.B) / channelMax, float32(clr.A) / channelMax
}

// quadPad is the margin a quad needs around its box.
func quadPad(radius, strokeW float32, smooth bool) float32 {
	switch {
	case strokeW > 0:
		return strokeW/halfDiv + aaPad
	case radius > 0 || smooth:
		return aaPad
	}

	return 0
}

// pushQuad queues one axis-aligned box at x, y of size w by h in dst pixels.
// A zero strokeW fills the box; a positive one strokes its edge. clr is
// premultiplied, as rgba(op) returns it. radius is the circular corner
// radius. It reports false when the batch cannot take the quad, and the
// caller then paints it the legacy way.
func (b *rectBatch) pushQuad(dst *ebiten.Image, x, y, w, h, radius, strokeW float32, clr color.RGBA) bool {
	if clr.A == 0 || w <= 0 || h <= 0 {
		return true
	}

	pad := quadPad(radius, strokeW, false)
	target := b.resolve(dst, x-pad, y-pad, x+w+pad, y+h+pad)
	if !b.reserve(target, kindRect) {
		return false
	}

	b.appendQuad(x, y, w, h, radius, strokeW, clr)

	return true
}

// appendQuad packs the four vertices of one axis-aligned quad. It touches no
// GPU state.
func (b *rectBatch) appendQuad(x, y, w, h, radius, strokeW float32, clr color.RGBA) {
	pad := quadPad(radius, strokeW, false)
	if radius == 0 && strokeW == 0 {
		x0, y0 := tieEdge(x), tieEdge(y)
		w, h = tieEdge(x+w)-x0, tieEdge(y+h)-y0
		x, y = x0, y0
	}
	red, green, blue, alpha := premul(clr)

	corner := func(dx, dy, sx, sy float32) ebiten.Vertex {
		return ebiten.Vertex{
			DstX: dx, DstY: dy, SrcX: sx, SrcY: sy,
			ColorR: red, ColorG: green, ColorB: blue, ColorA: alpha,
			Custom0: w, Custom1: h, Custom2: radius, Custom3: strokeW,
		}
	}

	b.verts = append(b.verts,
		corner(x-pad, y-pad, -pad, -pad),
		corner(x+w+pad, y-pad, w+pad, -pad),
		corner(x-pad, y+h+pad, -pad, h+pad),
		corner(x+w+pad, y+h+pad, w+pad, h+pad),
	)
	b.quads++
}

// packCorners packs two radii in pixels into one float, in quarter pixels.
// ok is false for a radius the 9-bit field cannot hold.
func packCorners(a, c float32) (packed float32, ok bool) {
	qa := math.Round(float64(a) / cornerUnit)
	qc := math.Round(float64(c) / cornerUnit)
	if qa < 0 || qc < 0 || qa > cornerMax || qc > cornerMax {
		return 0, false
	}

	return float32(qa*cornerBase + qc), true
}

// pushCorners queues a filled box with four circular corner radii in pixels
// (top-left, top-right, bottom-right, bottom-left). It reports false when
// the radii do not fit the packed field or the shader is unavailable.
func (b *rectBatch) pushCorners(dst *ebiten.Image, x, y, w, h float32, radii [4]float32, clr color.RGBA) bool {
	if clr.A == 0 || w <= 0 || h <= 0 {
		return true
	}

	top, okTop := packCorners(radii[0], radii[1])
	bottom, okBottom := packCorners(radii[2], radii[3])
	if !okTop || !okBottom {
		return false
	}

	target := b.resolve(dst, x-aaPad, y-aaPad, x+w+aaPad, y+h+aaPad)
	if !b.reserve(target, kindCorners) {
		return false
	}

	red, green, blue, alpha := premul(clr)
	corner := func(dx, dy, sx, sy float32) ebiten.Vertex {
		return ebiten.Vertex{
			DstX: dx, DstY: dy, SrcX: sx, SrcY: sy,
			ColorR: red, ColorG: green, ColorB: blue, ColorA: alpha,
			Custom0: w, Custom1: h, Custom2: top, Custom3: bottom,
		}
	}
	const pad = aaPad
	b.verts = append(b.verts,
		corner(x-pad, y-pad, -pad, -pad),
		corner(x+w+pad, y-pad, w+pad, -pad),
		corner(x-pad, y+h+pad, -pad, h+pad),
		corner(x+w+pad, y+h+pad, w+pad, h+pad),
	)
	b.quads++

	return true
}

// affine is a 2D matrix mapping box-local pixels to dst pixels:
// x' = a*x + c*y + e, y' = b*x + d*y + f.
type affine struct{ a, b, c, d, e, f float64 }

// apply maps a local point.
func (m affine) apply(x, y float64) (float64, float64) {
	return m.a*x + m.c*y + m.e, m.b*x + m.d*y + m.f
}

// uniformScale returns the scale of a similarity matrix (rotation, mirror and
// uniform scale). ok is false for a skew or non-uniform scale, which the SDF
// cannot follow.
func (m affine) uniformScale() (scale float64, ok bool) {
	const eps = 1e-4

	sx := math.Hypot(m.a, m.b)
	sy := math.Hypot(m.c, m.d)
	if sx < eps || math.Abs(sx-sy) > eps*sx {
		return 0, false
	}
	if math.Abs(m.a*m.c+m.b*m.d) > eps*sx*sx {
		return 0, false
	}

	return sx, true
}

// pushTransformed queues a box of local size w by h whose top-left maps
// through m. The quad corners go through the matrix on the CPU while SrcX and
// SrcY stay in box-local pixels scaled by the matrix scale, so the shader
// evaluates crisp anti-aliased edges at any rotation without an offscreen
// layer. m must pass uniformScale. It reports false when the batch cannot
// take the quad.
func (b *rectBatch) pushTransformed(dst *ebiten.Image, m affine, w, h, radius, strokeW float32, clr color.RGBA) bool {
	scale, ok := m.uniformScale()
	if !ok {
		return false
	}
	if clr.A == 0 || w <= 0 || h <= 0 {
		return true
	}

	s := float32(scale)
	sw, sh, sr, sstroke := w*s, h*s, radius*s, strokeW*s
	pad := quadPad(sr, sstroke, true)
	padLocal := float64(pad) / scale

	locals := [quadVertices][2]float64{
		{-padLocal, -padLocal},
		{float64(w) + padLocal, -padLocal},
		{-padLocal, float64(h) + padLocal},
		{float64(w) + padLocal, float64(h) + padLocal},
	}

	var dsts [quadVertices][2]float32
	minX, minY := float32(math.Inf(1)), float32(math.Inf(1))
	maxX, maxY := float32(math.Inf(-1)), float32(math.Inf(-1))
	for i, p := range locals {
		x, y := m.apply(p[0], p[1])
		dsts[i] = [2]float32{float32(x), float32(y)}
		minX, maxX = min(minX, dsts[i][0]), max(maxX, dsts[i][0])
		minY, maxY = min(minY, dsts[i][1]), max(maxY, dsts[i][1])
	}

	target := b.resolve(dst, minX, minY, maxX, maxY)
	if !b.reserve(target, kindRect) {
		return false
	}

	width := float32(smoothFill)
	if sstroke > 0 {
		width = -sstroke
	}

	red, green, blue, alpha := premul(clr)
	for i, p := range locals {
		b.verts = append(b.verts, ebiten.Vertex{
			DstX: dsts[i][0], DstY: dsts[i][1],
			SrcX: float32(p[0]) * s, SrcY: float32(p[1]) * s,
			ColorR: red, ColorG: green, ColorB: blue, ColorA: alpha,
			Custom0: sw, Custom1: sh, Custom2: sr, Custom3: width,
		})
	}
	b.quads++

	return true
}

// flush draws the queued quads and empties the batch, keeping its memory.
func (b *rectBatch) flush() {
	if b.quads == 0 || b.dst == nil || b.shader == nil {
		b.verts = b.verts[:0]
		b.quads = 0

		return
	}

	b.ensureIndices(b.quads)
	b.dst.DrawTrianglesShader(b.verts, b.inds[:b.quads*quadIndices], b.shader, nil)
	b.stats.BatchedQuads += int64(b.quads)
	b.stats.BatchFlushes++
	b.verts = b.verts[:0]
	b.quads = 0
}

// release drops the vertex and index memory, the clip registry and the
// target. The compiled shaders stay, because they are shared by the process.
func (b *rectBatch) release() {
	b.flush()
	b.dst = nil
	b.shader = nil
	b.verts = nil
	b.inds = nil
	b.clips = nil
}
