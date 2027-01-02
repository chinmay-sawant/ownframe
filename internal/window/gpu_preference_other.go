//go:build !windows

package window

// requestHighPerformanceGPU does nothing: only Windows keeps a GPU preference
// per executable.
func requestHighPerformanceGPU() error { return nil }
