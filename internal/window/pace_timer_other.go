//go:build !windows

package window

import "time"

func beginPaceTimer() func() { return func() {} }

// paceNow reads the limiter's clock.
func paceNow() time.Time { return time.Now() }

func paceSleepUntil(deadline time.Time) {
	wait := time.Until(deadline)
	if wait > 0 {
		time.Sleep(wait)
	}
}

// monitorWindowFound reports that the refresh-rate probe can see the window.
func monitorWindowFound() bool { return true }
