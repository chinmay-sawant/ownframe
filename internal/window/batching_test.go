package window

import (
	"os"
	"testing"
)

// gpuBatchingDefaultOff reports a run under OWNFRAME_GPU_BATCH=0, where the
// process-wide switch keeps the batcher off whatever the screen asks.
func gpuBatchingDefaultOff() bool { return os.Getenv("OWNFRAME_GPU_BATCH") == "0" }

type batchingScreen struct {
	*fakeScreen
	on bool
}

func (b *batchingScreen) GPUBatching() bool { return b.on }

func TestSyncBatchingFollowsTheScreen(t *testing.T) {
	screen := &batchingScreen{fakeScreen: &fakeScreen{}, on: false}
	s := &shell{app: screen}

	if !s.renderer.Batching() && !gpuBatchingDefaultOff() {
		t.Fatal("a new renderer should batch")
	}

	s.syncBatching()
	if s.renderer.Batching() {
		t.Fatal("a screen that turned batching off must stop the renderer batching")
	}
	screen.on = true
	s.syncBatching()
	if gpuBatchingDefaultOff() {
		return
	}
	if !s.renderer.Batching() {
		t.Fatal("turning batching back on must resume it")
	}
}

func TestSyncBatchingIgnoresPlainScreens(t *testing.T) {
	s := &shell{app: &fakeScreen{}}
	before := s.renderer.Batching()
	s.syncBatching()
	if s.renderer.Batching() != before {
		t.Fatal("a screen without the role must not change batching")
	}
}
