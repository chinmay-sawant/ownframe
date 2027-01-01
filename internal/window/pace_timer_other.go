//go:build !windows

package window

import "time"

func beginPaceTimer() func() { return func() {} }

func paceSleepUntil(deadline time.Time) {
	wait := time.Until(deadline)
	if wait > 0 {
		time.Sleep(wait)
	}
}
