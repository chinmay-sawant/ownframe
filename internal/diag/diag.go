// Package diag is where ownframe sends the messages it has no caller to
// return an error to: a recovered panic, a failed HTTP write in the preview
// server, a debug listener starting. The host app owns the destination
// through ownframe.SetLogger, so the library never writes to a process-wide
// logger the host cannot reach.
//
// diag imports nothing from ownframe, so every internal package can use it.
package diag

import (
	"log/slog"
	"sync/atomic"
)

// logger holds the host's logger. nil means slog.Default, which follows the
// host's slog.SetDefault and otherwise writes through the standard log
// package, the same place the library used to write directly.
//
//nolint:gochecknoglobals // reason: one process-wide sink the host sets once through ownframe.SetLogger; a library with no instance to hang it on (safego, ipc, clipboard) needs a package-level slot.
var logger atomic.Pointer[slog.Logger]

// SetLogger sets the logger for library messages. nil restores slog.Default.
func SetLogger(l *slog.Logger) { logger.Store(l) }

// Logger returns the logger library messages go to.
func Logger() *slog.Logger {
	if l := logger.Load(); l != nil {
		return l
	}

	return slog.Default()
}

// Info reports a normal event, such as a debug listener starting.
func Info(msg string, args ...any) { Logger().Info(msg, args...) }

// Warn reports a failure the library recovered from.
func Warn(msg string, args ...any) { Logger().Warn(msg, args...) }

// Error reports a failure the library had to contain, such as a panic.
func Error(msg string, args ...any) { Logger().Error(msg, args...) }
