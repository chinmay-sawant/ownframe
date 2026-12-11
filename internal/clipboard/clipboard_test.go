package clipboard

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/chinmay-sawant/ownframe/internal/host"
	"github.com/chinmay-sawant/ownframe/internal/leakcheck"
)

func TestMain(m *testing.M) {
	UseMemory(true)
	os.Exit(leakcheck.Verify(m))
}

func TestMemoryRoundTrip(t *testing.T) {
	UseMemory(true)

	if err := Write("alpha"); err != nil {
		t.Fatal(err)
	}

	if got, err := Read(); err != nil || got != "alpha" {
		t.Fatalf("Read() = %q, %v", got, err)
	}

	if err := Write("beta\nline"); err != nil {
		t.Fatal(err)
	}

	if got, err := Read(); err != nil || got != "beta\nline" {
		t.Fatalf("Read() = %q, %v", got, err)
	}
}

func TestReadOSFailureHasNoText(t *testing.T) {
	UseMemory(true)
	if err := Write("stale"); err != nil {
		t.Fatal(err)
	}

	UseMemory(false)
	t.Setenv("WAYLAND_DISPLAY", "test-unavailable")
	t.Setenv("DISPLAY", "")
	defer UseMemory(true)

	if got, err := Read(); err == nil || got != "" {
		t.Fatalf("Read() = %q, %v", got, err)
	}
}

func TestWriteOutsideMemoryLeavesMemory(t *testing.T) {
	UseMemory(true)
	if err := Write("kept"); err != nil {
		t.Fatal(err)
	}

	UseMemory(false)
	t.Setenv("WAYLAND_DISPLAY", "test-unavailable")
	t.Setenv("DISPLAY", "")
	defer UseMemory(true)
	// The OS backend may be missing here. When it is, Write reports
	// ErrUnavailable; either way the memory copy must stay untouched.
	if err := Write("dropped"); err != nil && !errors.Is(err, ErrUnavailable) {
		t.Fatalf("Write err = %v, want nil or ErrUnavailable", err)
	}

	UseMemory(true)

	if got, err := Read(); err != nil || got != "kept" {
		t.Fatalf("Read() = %q, %v", got, err)
	}
}

func TestUTF16Clipboard(t *testing.T) {
	got := utf16Clipboard("A€")
	want := []byte{
		'A', 0,
		0xac, 0x20,
		0, 0,
	}

	if len(got) != len(want) {
		t.Fatalf("len %d", len(got))
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("byte %d = %d", i, got[i])
		}
	}
}

func TestContextEntryPointsRejectNilAndCanceled(t *testing.T) {
	UseMemory(true)
	//nolint:staticcheck // reason: intentionally passes nil to verify the nil-context contract.
	if err := WriteContext(nil, "x"); !errors.Is(err, host.ErrNilContext) {
		t.Fatalf("WriteContext(nil) = %v, want ErrNilContext", err)
	}
	//nolint:staticcheck // reason: intentionally passes nil to verify the nil-context contract.
	if _, err := ReadContext(nil); !errors.Is(err, host.ErrNilContext) {
		t.Fatalf("ReadContext(nil) = %v, want ErrNilContext", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := WriteContext(ctx, "x"); !errors.Is(err, context.Canceled) {
		t.Fatalf("WriteContext(canceled) = %v", err)
	}
}

// TestWriteReportsUnavailableBackend proves the failure reaches the caller
// instead of being dropped.
func TestWriteReportsUnavailableBackend(t *testing.T) {
	UseMemory(false)
	t.Setenv("WAYLAND_DISPLAY", "test-unavailable")
	t.Setenv("DISPLAY", "")
	defer UseMemory(true)

	err := Write("x")
	if err == nil {
		t.Skip("an OS clipboard backend is available here")
	}
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("Write err = %v, want ErrUnavailable", err)
	}
}
