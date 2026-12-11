package window

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"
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

type hoverBatchErrScreen struct {
	*fakeScreen
	err error
}

func (b *hoverBatchErrScreen) BeginRedrawBatch()                    {}
func (b *hoverBatchErrScreen) EndRedrawBatch(context.Context) error { return nil }
func (b *hoverBatchErrScreen) LongPress(context.Context, float64, float64) (bool, error) {
	return false, b.err
}

func TestUpdateClearsHoverBatchedOnStageError(t *testing.T) {
	want := errors.New("stage boom")
	screen := &hoverBatchErrScreen{
		fakeScreen: &fakeScreen{width: 200, height: 200},
		err:        want,
	}
	s := newShell(context.Background(), screen)
	s.screenW = 200
	s.screenH = 200
	s.seq = 1
	s.frame.seen = true
	s.hold = longPressWatch{
		armed: true,
		start: time.Now().Add(-time.Second),
	}

	err := s.Update()
	if !errors.Is(err, want) {
		t.Fatalf("Update() err = %v, want %v", err, want)
	}
	if s.hover.batched {
		t.Fatal("s.hover.batched remained true after batched stage error")
	}
}
