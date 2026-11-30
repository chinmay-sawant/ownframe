//go:build android || ios

package mobile

import (
	"context"
	"fmt"

	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe/examples/gpu-bench/bench"
)

// autoSeconds is how long each painter is sampled on the phone. The run starts
// by itself and logs both averages under the GoLog tag in logcat.
const autoSeconds = 8

func start() error {
	app, err := bench.New(bench.BaseElements, true, autoSeconds, true)
	if err != nil {
		return fmt.Errorf("mobile: gpu-bench: %w", err)
	}

	if err := ownframe.BindMobile(context.Background(), app.Page()); err != nil {
		return fmt.Errorf("mobile: bind: %w", err)
	}

	return nil
}
