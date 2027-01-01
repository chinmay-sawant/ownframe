//go:build windows

package window

import (
	"sync"
	"syscall"
	"time"
)

var (
	winmmDLL            = syscall.NewLazyDLL("winmm.dll")
	procTimeBeginPeriod = winmmDLL.NewProc("timeBeginPeriod")
	procTimeEndPeriod   = winmmDLL.NewProc("timeEndPeriod")
)

// beginPaceTimer requests 1 ms system timer resolution on Windows so
// time.Sleep in the frame pacer does not overshoot 6.94 ms (144 Hz) waits to
// the default 15.6 ms tick (~64 Hz).
func beginPaceTimer() func() {
	r, _, _ := procTimeBeginPeriod.Call(1)
	if r != 0 {
		return func() {}
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			_, _, _ = procTimeEndPeriod.Call(1)
		})
	}
}

// paceSleepUntil sleeps for most of wait and finishes the last sub-millisecond with
// a brief monotonic check so 120-240 Hz frame pacing does not lose 1-2 ms per
// frame to Windows scheduler wakeup jitter.
func paceSleepUntil(deadline time.Time) {
	wait := time.Until(deadline)
	if wait <= 0 {
		return
	}

	const spinTail = 1200 * time.Microsecond
	if sleep := wait - spinTail; sleep > 0 {
		time.Sleep(sleep)
	}
	for time.Now().Before(deadline) {
		// Short sub-millisecond tail for accurate high-Hz present pacing.
	}
}
