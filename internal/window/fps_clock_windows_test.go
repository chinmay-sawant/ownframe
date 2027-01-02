//go:build windows

package window

import (
	"syscall"
	"time"
	"unsafe"
)

var (
	kernel32FPS  = syscall.NewLazyDLL("kernel32.dll")
	qpcProc      = kernel32FPS.NewProc("QueryPerformanceCounter")
	qpcFrequency = func() int64 {
		var f int64
		_, _, _ = kernel32FPS.NewProc("QueryPerformanceFrequency").Call(uintptr(unsafe.Pointer(&f)))
		return f
	}()
)

// fpsNow reads the performance counter. time.Now on Windows advances in steps
// of about half a millisecond, too coarse to split a 6.9 ms frame.
func fpsNow() time.Duration {
	var c int64
	_, _, _ = qpcProc.Call(uintptr(unsafe.Pointer(&c)))
	return time.Duration(c/qpcFrequency)*time.Second + time.Duration(c%qpcFrequency*int64(time.Second)/qpcFrequency)
}
