package window

// batchingSource is a screen that chooses whether the GPU rect batcher runs.
// The page implements it; a custom screen keeps the default (on).
type batchingSource interface{ GPUBatching() bool }

// syncBatching applies the screen's batching choice before the frame paints.
func (s *shell) syncBatching() {
	src, ok := s.app.(batchingSource)
	if !ok {
		return
	}
	if on := src.GPUBatching(); on != s.renderer.Batching() {
		s.renderer.SetBatching(on)
	}
}
