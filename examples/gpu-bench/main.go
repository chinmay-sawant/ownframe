// Command gpu-bench opens a window with a heavy animated scene so the GPU
// rect batcher can be compared with the per-op painters by eye and by number.
//
// The scene is the one from plans/v0.0.13: 16 breathing cards with borders,
// spectrum bars, and orbiting orbs, all mutated in place every frame. The
// header shows the live frame rate. Press B or click the mode button to switch
// between the batched painter and the legacy per-op painters.
//
//	go run ./examples/gpu-bench                  # 240 elements
//	go run ./examples/gpu-bench -elements 1200   # 1,200 elements
//	go run ./examples/gpu-bench -auto            # alternate modes and print the averages
//	go run ./examples/gpu-bench -maxfps -1       # uncapped: the highest frame rate the painter reaches
//
// The default -maxfps 0 paces the window to the monitor's refresh rate, so a
// 60 Hz screen reads at most 60 FPS however fast the painter is.
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"

	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe/examples/gpu-bench/bench"
)

const defaultSeconds = 6

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	elements := flag.Int("elements", bench.BaseElements, "animated elements: 240, 1200 or 2400")
	auto := flag.Bool("auto", false, "alternate batched and legacy painters and print the average frame rate of each")
	seconds := flag.Int("seconds", defaultSeconds, "seconds per mode with -auto")
	maxFPS := flag.Int("maxfps", 0, "present cap: 0 paces to the monitor refresh rate (the default), -1 is uncapped, 30 to 1000 is an explicit cap")
	legacy := flag.Bool("legacy", false, "start with the legacy per-op painters")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	app, err := bench.New(*elements, *auto, *seconds, !*legacy)
	if err != nil {
		return err
	}

	err = ownframe.RunWithOptions(ctx, app.Page(), ownframe.WindowOptions{Perf: true, NoIdlePace: true, MaxFPS: *maxFPS})
	app.Report()
	if err != nil && ctx.Err() == nil {
		return err
	}

	return nil
}
