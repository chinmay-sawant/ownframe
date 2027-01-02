//go:build windows

package window

import (
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	winmmDLL            = syscall.NewLazyDLL("winmm.dll")
	procTimeBeginPeriod = winmmDLL.NewProc("timeBeginPeriod")
	procTimeEndPeriod   = winmmDLL.NewProc("timeEndPeriod")

	paceKernel32  = syscall.NewLazyDLL("kernel32.dll")
	paceCounter   = paceKernel32.NewProc("QueryPerformanceCounter")
	paceFrequency = paceKernel32.NewProc("QueryPerformanceFrequency")
)

// paceEpoch ties the performance counter to one time.Now reading. A zero freq
// means the counter is missing.
type paceEpoch struct {
	proc        uintptr
	freq, start int64
	at          time.Time
}

var paceClock = sync.OnceValue(func() paceEpoch {
	if paceCounter.Find() != nil || paceFrequency.Find() != nil {
		return paceEpoch{}
	}
	e := paceEpoch{proc: paceCounter.Addr()}
	if ok, _, _ := syscall.SyscallN(paceFrequency.Addr(), uintptr(unsafe.Pointer(&e.freq))); ok == 0 || e.freq <= 0 {
		return paceEpoch{}
	}
	_, _, _ = syscall.SyscallN(e.proc, uintptr(unsafe.Pointer(&e.start)))
	e.at = time.Now()

	return e
})

// paceNow reads the limiter's clock. time.Now on Windows advances in steps of
// about half a millisecond, so a deadline checked against it is met up to one
// step late. The performance counter has no such steps. Compare its times only
// with each other: the two clocks may drift apart over a long run.
func paceNow() time.Time {
	e := paceClock()
	if e.freq == 0 {
		return time.Now()
	}
	var ticks int64
	_, _, _ = syscall.SyscallN(e.proc, uintptr(unsafe.Pointer(&ticks)))

	return e.at.Add(counterDuration(ticks-e.start, e.freq))
}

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

// paceSleepUntil sleeps for most of the wait and polls the performance counter
// for the last stretch, so 120-240 Hz frame pacing does not lose 1-2 ms per
// frame to Windows scheduler wakeup jitter. deadline is a paceNow time.
func paceSleepUntil(deadline time.Time) {
	wait := deadline.Sub(paceNow())
	if wait <= 0 {
		return
	}

	const spinTail = 1200 * time.Microsecond
	if sleep := wait - spinTail; sleep > 0 {
		time.Sleep(sleep)
	}
	for paceNow().Before(deadline) {
		// Short tail for accurate high-Hz present pacing.
	}
}
