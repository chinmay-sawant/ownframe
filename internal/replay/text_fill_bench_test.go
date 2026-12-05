package replay

import (
	"context"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe/internal/render"
	"github.com/hajimehoshi/ebiten/v2"
)

// BenchmarkGradientTextPaint repaints one gradient text run with the composed
// run cache on and off, for a static page, whole-pixel scroll, sub-pixel scroll,
// zoom and a rotated run. It prints ms, Go bytes and Go allocations per frame.
// Run it with -benchtime=1x under an isolated graphics session:
//
//	OWNFRAME_REPLAY_GPU_TEST=1 xvfb-run -a -s '-screen 0 1920x1080x24' env LIBGL_ALWAYS_SOFTWARE=1 \
//	  EBITENGINE_GRAPHICS_LIBRARY=opengl go test -run '^$' -bench GradientTextPaint -benchtime=1x ./internal/replay
func BenchmarkGradientTextPaint(b *testing.B) {
	if os.Getenv("OWNFRAME_REPLAY_GPU_TEST") != "1" {
		b.Skip("requires an isolated graphics session")
	}

	const frames = 200

	type scene struct {
		name  string
		extra string
		zoom  func(i int) float64
		dy    func(i int) float64
	}

	one := func(int) float64 { return 1 }
	zero := func(int) float64 { return 0 }

	scenes := []scene{
		{"static", "", one, zero},
		{"scroll", "", one, func(i int) float64 { return float64(i % 40) }},
		{"subpixel", "", one, func(i int) float64 { return float64(i%40) + 0.37 }},
		{"zoom", "", func(i int) float64 { return 1 + float64(i%5)*0.25 }, zero},
		{"rotated", "transform:rotate(-15deg)", one, zero},
	}

	check := func() {
		b.Logf("%-9s %-7s %9s %12s %10s", "scene", "cache", "ms/frame", "bytes/frame", "allocs/frame")

		for _, sc := range scenes {
			page := `<body style="margin:0;background:#fff"><div style="position:absolute;left:12px;top:10px;white-space:nowrap;` +
				`font-size:34px;font-weight:700;fill-image:linear-gradient(90deg,#ef4444,#2563eb);` + sc.extra + `">Gradient</div></body>`

			d, err := render.DisplayList(context.Background(), page, 300, 120)
			if err != nil {
				b.Fatal(err)
			}

			for _, cacheOn := range []bool{false, true} {
				r := &Renderer{}
				r.SetGradientTextCache(cacheOn)

				// Warm up so the first bake and image allocation are not timed.
				target := newParityImage(1500, 600)
				r.DrawZoomed(target, d, sc.zoom(0), 0, sc.dy(0), 0, 0, 0)

				var before, after runtime.MemStats

				runtime.GC()
				runtime.ReadMemStats(&before)

				start := time.Now()

				for i := range frames {
					r.DrawZoomed(target, d, sc.zoom(i), 0, sc.dy(i), 0, 0, 0)
				}

				elapsed := time.Since(start)

				runtime.ReadMemStats(&after)

				label := "off"
				if cacheOn {
					label = "on"
				}

				b.Logf("%-9s %-7s %9.3f %12d %10d", sc.name, label,
					float64(elapsed.Microseconds())/1000/frames,
					(after.TotalAlloc-before.TotalAlloc)/frames,
					(after.Mallocs-before.Mallocs)/frames)

				target.Deallocate()
				r.Close()
			}
		}
	}

	if err := ebiten.RunGame(&zoomGame{check: check}); err != nil {
		b.Fatal(err)
	}
}
