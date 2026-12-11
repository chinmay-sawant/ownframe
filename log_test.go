package ownframe

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/chinmay-sawant/ownframe/internal/diag"
)

// TestSetLoggerReachesLibraryMessages proves the public hook is the one the
// internal packages log through.
func TestSetLoggerReachesLibraryMessages(t *testing.T) {
	var buf bytes.Buffer
	SetLogger(slog.New(slog.NewTextHandler(&buf, nil)))
	defer SetLogger(nil)

	diag.Warn("probe", "k", "v")

	if got := buf.String(); !strings.Contains(got, "msg=probe k=v") {
		t.Fatalf("host logger got %q, want the probe message", got)
	}
}
