package replay

import (
	"fmt"
	"image"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/hajimehoshi/ebiten/v2"
)

// The scene is the one the v0.0.13 plan measured: breathing rounded cards,
// spectrum bars and orbiting orbs, mutated in place every frame the way a
// SetTick callback does. Scale multiplies the orbs and bars: 1 is 240
// elements, 5 is 1,200.
const (
	benchW, benchH    = 1280, 720
	sceneCards        = 16
	benchBarsPerScale = 64
	benchOrbsPerScale = 160

	// benchReadback is the buffer ReadPixels allocates for the whole target on
	// every frame. It is the same in every row, so the table subtracts it.
	benchReadback = benchW * benchH * 4
)

// benchScene builds the display and returns the per-frame mutation.
func benchScene(scale int, transformed bool) (*layout.Display, func(frame int)) {
	fill := layout.DisplayOp{Kind: layout.DisplayOpFillRect}
	stroke := layout.DisplayOp{Kind: layout.DisplayOpStrokeRect}

	ops := []layout.DisplayOp{batchOp(fill, 0, 0, benchW, benchH, 0, 0, 1, [3]float64{0.06, 0.07, 0.1})}
	cards, bars, orbs := sceneCards, benchBarsPerScale*scale, benchOrbsPerScale*scale

	cardAt := len(ops)
	for i := range cards {
		x, y := 20+float64(i%8)*150, 20+float64(i/8)*90
		ops = append(ops, batchOp(fill, x, y, 130, 70, 12, 0, 1, [3]float64{0.15, 0.2, 0.35}))
		ops = append(ops, batchOp(stroke, x, y, 130, 70, 12, 2, 1, [3]float64{0.4, 0.6, 0.9}))
	}
	barAt := len(ops)
	for i := range bars {
		ops = append(ops, batchOp(fill, 20+float64(i%64)*19, 400, 14, 100, 4, 0, 1, [3]float64{0.3, 0.8, 0.5}))
	}
	orbAt := len(ops)
	for i := range orbs {
		ops = append(ops, batchOp(fill, 600, 300, 16, 16, 8, 0, 0.85, [3]float64{0.9, 0.5, 0.2}))
		_ = i
	}

	d := batchDisplay(ops)
	d.Width, d.Height = benchW, benchH

	step := func(frame int) {
		t := float64(frame) / 30
		for i := range cards {
			breathe := 1 + 0.04*math.Sin(t+float64(i))
			base := cardAt + 2*i
			x, y := 20+float64(i%8)*150, 20+float64(i/8)*90
			for k := range 2 {
				op := &d.Ops[base+k]
				op.W, op.H = 130*breathe/pxPerPt, 70*breathe/pxPerPt
				op.X, op.Y = (x-(130*breathe-130)/2)/pxPerPt, (y-(70*breathe-70)/2)/pxPerPt
				if transformed {
					cx, cy := op.X+op.W/2, op.Y+op.H/2
					sin, cos := math.Sincos(0.3 * math.Sin(t+float64(i)))
					op.SetXform(layout.BakeOrigin(layout.Matrix2D{A: cos, B: sin, C: -sin, D: cos}, cx, cy))
				}
			}
		}
		for i := range bars {
			h := 20 + 80*math.Abs(math.Sin(t*2+float64(i)*0.3))
			op := &d.Ops[barAt+i]
			op.H = h / pxPerPt
			op.Y = (500 - h) / pxPerPt
		}
		for i := range orbs {
			angle := t*0.8 + float64(i)*2*math.Pi/float64(orbs)
			ring := 80 + 140*float64(i%5)/4
			op := &d.Ops[orbAt+i]
			op.X = (640 + ring*math.Cos(angle) - 8) / pxPerPt
			op.Y = (580 + ring*0.5*math.Sin(angle) - 8) / pxPerPt
		}
	}

	return d, step
}

// benchResult is one measured scene.
type benchResult struct {
	name       string
	elements   int
	msPerFrame float64
	allocB     float64
	allocN     float64
	flushes    float64
	quads      float64
}

// runBenchScene paints frames frames and reports per-frame cost. Each frame
// ends with a one-pixel read so the GPU work is inside the timing.
func runBenchScene(name string, scale int, transformed, batched bool, frames int) benchResult {
	display, step := benchScene(scale, transformed)

	var renderer Renderer
	defer renderer.Close()
	renderer.SetBatching(batched)

	dst := newParityImage(benchW, benchH)
	defer dst.Deallocate()
	px := make([]byte, 4)
	probe, _ := dst.SubImage(image.Rect(0, 0, 1, 1)).(*ebiten.Image)

	frame := func(i int) {
		step(i)
		dst.Clear()
		renderer.Draw(dst, display, 0, 0)
		probe.ReadPixels(px)
	}

	for i := range 5 {
		frame(i)
	}
	renderer.ResetBatchStats()

	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	start := time.Now()
	for i := range frames {
		frame(5 + i)
	}
	elapsed := time.Since(start)
	runtime.ReadMemStats(&after)

	stats := renderer.BatchStats()
	n := float64(frames)

	return benchResult{
		name: name, elements: len(display.Ops) - 1,
		msPerFrame: float64(elapsed.Microseconds()) / 1000 / n,
		allocB:     max(float64(after.TotalAlloc-before.TotalAlloc)/n-benchReadback, 0),
		allocN:     float64(after.Mallocs-before.Mallocs) / n,
		flushes:    float64(stats.BatchFlushes) / n,
		quads:      float64(stats.BatchedQuads) / n,
	}
}

// benchFrameScale multiplies every scene's frame count. On a real GPU the
// default counts are short, so OWNFRAME_BENCH_FRAMES_X=5 gives steadier
// averages.
func benchFrameScale() int {
	if n, err := strconv.Atoi(os.Getenv("OWNFRAME_BENCH_FRAMES_X")); err == nil && n > 0 {
		return n
	}

	return 1
}

type benchGame struct {
	b       *testing.B
	results []benchResult
	done    bool
}

func (g *benchGame) Layout(int, int) (int, int) { return benchW, benchH }

func (g *benchGame) Update() error {
	if g.done {
		return ebiten.Termination
	}

	return nil
}

func (g *benchGame) Draw(*ebiten.Image) {
	if g.done {
		return
	}
	g.done = true

	type scene struct {
		name        string
		scale       int
		transformed bool
		frames      int
	}
	for _, sc := range []scene{
		{"240 retained", 1, false, 40},
		{"1200 retained", 5, false, 6},
		{"240 transformed cards", 1, true, 40},
		{"2400 retained", 10, false, 3},
	} {
		if sc.name == "2400 retained" && os.Getenv("OWNFRAME_BENCH_2400") != "1" {
			// Software OpenGL needs minutes per legacy frame at this size.
			continue
		}
		sc.frames *= benchFrameScale()
		for _, batched := range []bool{false, true} {
			label := sc.name + " legacy"
			if batched {
				label = sc.name + " batched"
			}
			g.results = append(g.results, runBenchScene(label, sc.scale, sc.transformed, batched, sc.frames))
		}
	}
}

// BenchmarkGPUBatchedReplay compares the legacy per-op painters with the
// GPU rect batcher on the animated scene from plans/v0.0.13. Ebiten runs one
// game per process, so the whole matrix runs inside one window and the table
// is the result:
//
//	OWNFRAME_REPLAY_GPU_TEST=1 go test -run '^$' -bench GPUBatchedReplay -benchtime=1x ./internal/replay
//
// Each row paints in place through Renderer.Draw, like a SetTick frame, and
// ends with a one-pixel read so the GPU time counts. Run it in a graphics
// session; under software OpenGL the ratios hold and the absolute times do
// not.
func BenchmarkGPUBatchedReplay(b *testing.B) {
	if os.Getenv("OWNFRAME_REPLAY_GPU_TEST") != "1" {
		b.Skip("requires an isolated graphics session")
	}

	g := &benchGame{b: b}
	ebiten.SetWindowSize(benchW/4, benchH/4)
	if err := ebiten.RunGame(g); err != nil {
		b.Fatal(err)
	}

	var table strings.Builder
	fmt.Fprintf(&table, "\n%-34s %8s %12s %12s %10s %8s %8s\n", "scene", "elements", "ms/frame", "alloc B*", "allocs", "flushes", "quads")
	for _, r := range g.results {
		fmt.Fprintf(&table, "%-34s %8d %12.3f %12.0f %10.0f %8.1f %8.0f\n", r.name, r.elements, r.msPerFrame, r.allocB, r.allocN, r.flushes, r.quads)
		b.ReportMetric(r.msPerFrame, strings.ReplaceAll(r.name, " ", "_")+"_ms/frame")
	}
	table.WriteString("* heap bytes per frame minus the 1280x720 readback buffer the timing read allocates\n")
	b.Log(table.String())
}
