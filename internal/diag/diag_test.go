package diag

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestSetLoggerRoutesMessages(t *testing.T) {
	var buf bytes.Buffer
	SetLogger(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer SetLogger(nil)

	Info("started", "addr", "127.0.0.1:1")
	Warn("write failed", "err", "boom")
	Error("panicked", "where", "tick")

	got := buf.String()
	for _, want := range []string{"level=INFO msg=started", "level=WARN msg=\"write failed\" err=boom", "level=ERROR msg=panicked where=tick"} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}

func TestNilLoggerFallsBackToDefault(t *testing.T) {
	SetLogger(slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)))
	SetLogger(nil)

	if Logger() != slog.Default() {
		t.Fatal("nil logger did not restore slog.Default")
	}
}
