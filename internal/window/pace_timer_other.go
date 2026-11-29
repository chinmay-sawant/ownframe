//go:build !windows

package window

import "time"

func beginPaceTimer() func() { return func() {} }

func paceSleep(wait time.Duration) {
	if wait > 0 {
		time.Sleep(wait)
	}
}
