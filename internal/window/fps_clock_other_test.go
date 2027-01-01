//go:build !windows && !js && !android && !ios

package window

import "time"

var fpsEpoch = time.Now()

func fpsNow() time.Duration { return time.Since(fpsEpoch) }
