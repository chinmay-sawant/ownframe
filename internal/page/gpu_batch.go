package page

// SetGPUBatching turns the window's GPU rect batcher on or off for this
// page. It is on by default. The window reads it each frame, so a benchmark
// or a debugging session can compare the batched and per-op painters live.
func (p *Page) SetGPUBatching(on bool) { p.gpuBatchOff.Store(!on) }

// GPUBatching reports whether the window batches rect draws for this page.
func (p *Page) GPUBatching() bool { return !p.gpuBatchOff.Load() }
