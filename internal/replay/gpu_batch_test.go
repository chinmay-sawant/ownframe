package replay

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestRectBatchIndices(t *testing.T) {
	var b rectBatch
	b.ensureIndices(3)

	want := []uint16{0, 1, 2, 1, 3, 2, 4, 5, 6, 5, 7, 6, 8, 9, 10, 9, 11, 10}
	if len(b.inds) != len(want) {
		t.Fatalf("len(inds) = %d, want %d", len(b.inds), len(want))
	}
	for i := range want {
		if b.inds[i] != want[i] {
			t.Fatalf("inds[%d] = %d, want %d", i, b.inds[i], want[i])
		}
	}

	// Growing keeps the earlier entries and extends the table.
	b.ensureIndices(maxBatchQuads)
	if got := len(b.inds); got != maxBatchQuads*quadIndices {
		t.Fatalf("len(inds) = %d, want %d", got, maxBatchQuads*quadIndices)
	}
	last := b.inds[len(b.inds)-1]
	if int(last) != maxBatchQuads*quadVertices-2 {
		t.Fatalf("last index = %d, want %d", last, maxBatchQuads*quadVertices-2)
	}
	for i := range want {
		if b.inds[i] != want[i] {
			t.Fatalf("regrown inds[%d] = %d, want %d", i, b.inds[i], want[i])
		}
	}
}

func TestRectBatchQuadPacking(t *testing.T) {
	var b rectBatch
	b.appendQuad(10, 20, 30, 40, 5, 0, color.RGBA{R: 255, A: 255})

	if b.quads != 1 || len(b.verts) != quadVertices {
		t.Fatalf("quads=%d verts=%d", b.quads, len(b.verts))
	}
	tl, br := b.verts[0], b.verts[3]
	if tl.DstX != 9 || tl.DstY != 19 || tl.SrcX != -1 || tl.SrcY != -1 {
		t.Fatalf("top-left = %+v", tl)
	}
	if br.DstX != 41 || br.DstY != 61 || br.SrcX != 31 || br.SrcY != 41 {
		t.Fatalf("bottom-right = %+v", br)
	}
	if tl.Custom0 != 30 || tl.Custom1 != 40 || tl.Custom2 != 5 || tl.Custom3 != 0 || tl.ColorR != 1 || tl.ColorA != 1 {
		t.Fatalf("attributes = %+v", tl)
	}

	// A sharp fill needs no padding, a stroke pads by half its width plus 1.
	b.verts, b.quads = b.verts[:0], 0
	b.appendQuad(0, 0, 10, 10, 0, 0, color.RGBA{A: 255})
	if b.verts[0].DstX != 0 {
		t.Fatalf("sharp fill padded to %v", b.verts[0].DstX)
	}
	// An edge on a pixel centre moves, an edge off it does not.
	b.verts, b.quads = b.verts[:0], 0
	b.appendQuad(18.5, 0.25, 3, 2, 0, 0, color.RGBA{A: 255})
	if got := b.verts[0]; got.DstX != 18.5+tieBias || got.DstY != 0.25 {
		t.Fatalf("tie edge = %v,%v", got.DstX, got.DstY)
	}
	if got := b.verts[3]; got.DstX != 21.5+tieBias || got.DstY != 2.25 {
		t.Fatalf("high tie edge = %v,%v", got.DstX, got.DstY)
	}
	b.verts, b.quads = b.verts[:0], 0
	b.appendQuad(0, 0, 10, 10, 0, 4, color.RGBA{A: 255})
	if b.verts[0].DstX != -3 {
		t.Fatalf("stroke padded to %v, want -3", b.verts[0].DstX)
	}
}

func TestRectBatchSkipsInvisibleQuads(t *testing.T) {
	var b rectBatch
	if !b.pushQuad(nil, 0, 0, 10, 10, 0, 0, color.RGBA{}) {
		t.Fatal("transparent quad should be accepted and skipped")
	}
	if !b.pushQuad(nil, 0, 0, 0, 10, 0, 0, color.RGBA{A: 255}) {
		t.Fatal("empty quad should be accepted and skipped")
	}
	if b.quads != 0 {
		t.Fatalf("quads = %d, want 0", b.quads)
	}
}

func TestRectBatchAppendAllocsAfterWarmup(t *testing.T) {
	var b rectBatch
	clr := color.RGBA{R: 1, G: 2, B: 3, A: 255}
	for range 64 {
		b.appendQuad(1, 2, 3, 4, 2, 0, clr)
	}
	b.verts, b.quads = b.verts[:0], 0

	allocs := testing.AllocsPerRun(100, func() {
		for range 64 {
			b.appendQuad(1, 2, 3, 4, 2, 0, clr)
		}
		b.verts, b.quads = b.verts[:0], 0
	})
	if allocs != 0 {
		t.Fatalf("appendQuad allocates %v times after warm-up", allocs)
	}
}

func TestPackCorners(t *testing.T) {
	packed, ok := packCorners(16, 2.5)
	if !ok || packed != 64*cornerBase+10 {
		t.Fatalf("packCorners(16, 2.5) = %v, %v", packed, ok)
	}
	if _, ok := packCorners(128, 0); ok {
		t.Fatal("a 128 px radius must not fit the 9-bit field")
	}
	if _, ok := packCorners(127.75, 127.75); !ok {
		t.Fatal("127.75 px is the largest packable radius")
	}
	// The largest packed value stays far below 2^24, where float32 loses
	// integers, so interpolation error cannot reach the next value.
	if packed, _ := packCorners(127.75, 127.75); packed >= 1<<18 {
		t.Fatalf("packed value %v needs more than 18 bits", packed)
	}
}

func TestAffineUniformScale(t *testing.T) {
	sin, cos := math.Sincos(math.Pi / 6)
	rotated := affine{a: 2 * cos, b: 2 * sin, c: -2 * sin, d: 2 * cos}
	if s, ok := rotated.uniformScale(); !ok || math.Abs(s-2) > 1e-9 {
		t.Fatalf("rotation with scale 2: %v, %v", s, ok)
	}
	mirror := affine{a: -1, d: 1}
	if _, ok := mirror.uniformScale(); !ok {
		t.Fatal("a mirror is a similarity")
	}
	for name, m := range map[string]affine{
		"non-uniform": {a: 2, d: 1},
		"skew":        {a: 1, c: 0.5, d: 1},
		"collapsed":   {},
	} {
		if _, ok := m.uniformScale(); ok {
			t.Fatalf("%s must not take the SDF path", name)
		}
	}

	x, y := affine{a: 0, b: 1, c: -1, d: 0, e: 10, f: 20}.apply(3, 4)
	if x != 6 || y != 23 {
		t.Fatalf("apply = %v, %v", x, y)
	}
}

func TestClassifyBatch(t *testing.T) {
	fill := layout.DisplayOp{Kind: layout.DisplayOpFillRect, W: 10, H: 10}
	stroke := layout.DisplayOp{Kind: layout.DisplayOpStrokeRect, W: 10, H: 10, Width: 1}

	cases := []struct {
		name string
		op   func() layout.DisplayOp
		want batchClass
	}{
		{"sharp fill", func() layout.DisplayOp { return fill }, classFillSharp},
		{"rounded fill", func() layout.DisplayOp { o := fill; o.Radius = 4; return o }, classFillRound},
		{"per-corner fill", func() layout.DisplayOp { o := fill; o.RadiusTopLeft = 4; return o }, classFillCorners},
		{"elliptical fill", func() layout.DisplayOp { o := fill; o.Radius = 4; o.RadiusY = 2; return o }, classNone},
		{"border", func() layout.DisplayOp { return stroke }, classStroke},
		{"rounded border", func() layout.DisplayOp { o := stroke; o.Radius = 3; return o }, classStroke},
		{"masked sharp border", func() layout.DisplayOp { o := stroke; o.StrokeMask = strokeMaskTop; return o }, classStrokeMasked},
		{"masked rounded border", func() layout.DisplayOp { o := stroke; o.Radius = 3; o.StrokeMask = strokeMaskTop; return o }, classNone},
		{"unknown mask bits", func() layout.DisplayOp { o := stroke; o.StrokeMask = 0x10; return o }, classStrokeNone},
		{"per-corner border", func() layout.DisplayOp { o := stroke; o.RadiusTopLeft = 4; return o }, classNone},
		{"text", func() layout.DisplayOp { return layout.DisplayOp{Kind: layout.DisplayOpText} }, classNone},
		{"image", func() layout.DisplayOp { return layout.DisplayOp{Kind: layout.DisplayOpImage} }, classNone},
		{"horizontal line", func() layout.DisplayOp { return layout.DisplayOp{Kind: layout.DisplayOpLine, W: 10} }, classLine},
		{"rotated fill", func() layout.DisplayOp {
			o := fill
			o.Radius = 2
			o.SetXform(layout.Matrix2D{A: 0.8, B: 0.6, C: -0.6, D: 0.8})
			return o
		}, classXformFill},
		{"skewed fill", func() layout.DisplayOp {
			o := fill
			o.SetXform(layout.Matrix2D{A: 1, C: 0.5, D: 1})
			return o
		}, classNone},
	}

	for _, tc := range cases {
		op := tc.op()
		if got, _ := classifyBatch(&op); got != tc.want {
			t.Errorf("%s: class %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestRectBatchDisabled(t *testing.T) {
	var renderer Renderer
	renderer.SetBatching(false)
	op := layout.DisplayOp{Kind: layout.DisplayOpFillRect, W: 10, H: 10, Alpha: 1}
	if renderer.tryBatchOp(nil, &op, 0, 0) {
		t.Fatal("a disabled batcher must not take ops")
	}
	if renderer.batch.enabled() {
		t.Fatal("SetBatching(false) must disable the batcher")
	}
	renderer.SetBatching(true)
	if renderer.batch.off {
		t.Fatal("SetBatching(true) must re-enable the batcher")
	}
}

func TestBatchStatsQuadsPerFlush(t *testing.T) {
	if got := (BatchStats{}).QuadsPerFlush(); got != 0 {
		t.Fatalf("empty stats = %v", got)
	}
	if got := (BatchStats{BatchedQuads: 90, BatchFlushes: 3}).QuadsPerFlush(); got != 30 {
		t.Fatalf("QuadsPerFlush = %v", got)
	}
}

func TestRectBatchClipResolve(t *testing.T) {
	var b rectBatch
	parent, clip := new(ebiten.Image), new(ebiten.Image)
	b.registerClip(clip, parent, image.Rect(10, 10, 50, 50))

	if got := b.resolve(clip, 12, 12, 40, 40); got != parent {
		t.Fatal("a quad inside the clip must draw to the parent")
	}
	if got := b.resolve(clip, 5, 12, 40, 40); got != clip {
		t.Fatal("a quad crossing the clip must keep the clipped image")
	}
	if got := b.resolve(parent, 0, 0, 100, 100); got != parent {
		t.Fatal("an unregistered image resolves to itself")
	}
}
