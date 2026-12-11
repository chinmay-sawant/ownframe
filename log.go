package ownframe

import (
	"log/slog"

	"github.com/chinmay-sawant/ownframe/internal/diag"
)

// SetLogger sets where ownframe writes the messages it has no caller to
// return an error to: a recovered panic in a background goroutine, a failed
// write in the -web preview server, a debug listener starting. Call it once,
// before New or Run. nil restores slog.Default, which writes through the
// standard log package unless the app has set its own default.
func SetLogger(l *slog.Logger) { diag.SetLogger(l) }
