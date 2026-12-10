//go:build !js

// Command springs opens the spring motion example in a native window.
// Pass -web to serve the picture in a browser instead.
package main

import (
	"context"
	"flag"
	"log"
	"strings"

	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe/examples/springs/springs"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	webMode := flag.Bool("web", false, "serve the picture in a browser on -addr")
	addr := flag.String("addr", "127.0.0.1:8153", "listen address for -web")
	maxFPS := flag.Int("maxfps", 0, "present cap: 0 paces to the monitor refresh rate, -1 is uncapped, 30 to 1000 is an explicit cap")
	width := flag.Int("width", 0, "window width (0 uses the example default)")
	height := flag.Int("height", 0, "window height (0 uses the example default)")
	monitor := flag.Int("monitor", -1, "monitor index to open on (-1 uses the current monitor)")
	move := flag.Bool("move", false, "start the balls moving at launch, as if Right had been clicked; for frame-rate runs without input")
	perf := flag.Bool("perf", false, "record pipeline and frame timings for the DevTools Frame tab and -debug-addr")
	debugAddr := flag.String("debug-addr", "", "serve window profiling on this loopback address (needs -tags ownframe_debug)")
	play := flag.String("play", "", "comma-separated showcase lanes to start at launch, for example lean,tint; one of "+strings.Join(springs.Lanes(), ", "))
	ballPeriod := flag.Duration("ball-period", 0, "period of the ball springs (0 keeps 600ms); a long period keeps one click moving for seconds")
	ballBounce := flag.Float64("ball-bounce", springs.DefaultBallBounce, "bounce of the bouncy ball, used with -ball-period")
	flag.Parse()

	app, err := springs.New()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	if *width > 0 && *height > 0 {
		app.Page().SetSize(*width, *height)
		if err := app.Page().Redraw(ctx); err != nil {
			log.Fatal(err)
		}
	}
	if *monitor >= 0 {
		if monitors := ebiten.AppendMonitors(nil); *monitor < len(monitors) {
			ebiten.SetMonitor(monitors[*monitor])
		}
	}
	app.SetBallPhysics(*ballPeriod, *ballBounce)
	if *move {
		app.StartTrip()
	}
	if *play != "" {
		if err := app.Play(strings.Split(*play, ",")...); err != nil {
			log.Fatal(err)
		}
	}

	if *webMode {
		if err := ownframe.Serve(ctx, app.Page(), *addr); err != nil {
			log.Fatal(err)
		}

		return
	}

	if err := ownframe.RunWithOptions(ctx, app.Page(), ownframe.WindowOptions{Perf: *perf, DebugAddr: *debugAddr, MaxFPS: *maxFPS}); err != nil {
		log.Fatal(err)
	}
}
