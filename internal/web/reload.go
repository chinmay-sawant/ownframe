package web

import (
	"context"
	"fmt"
	"os"

	"github.com/chinmay-sawant/ownframe/internal/host"
	"github.com/chinmay-sawant/ownframe/internal/localhttp"
)

// reload rereads the screen's files before a request is answered.
func (s *server) reload(ctx context.Context) {
	if s.poll != nil {
		if err := s.poll(ctx); err != nil {
			s.noteReload("poll: ", err)

			return
		}
	}

	reloader, ok := s.app.(host.Reloader)
	if !ok {
		return
	}

	if _, err := reloader.PollReload(ctx); err != nil {
		s.noteReload("hot reload: ", err)

		return
	}

	s.lastNote = ""
}

// noteReload prints err once per distinct message.
func (s *server) noteReload(prefix string, err error) {
	if line, show := s.reloadNote(prefix, err); show {
		fmt.Fprintln(os.Stderr, line)
	}
}

// watching reports whether the shell page should refresh its frame.
func (s *server) watching() bool {
	if s.poll != nil {
		return true
	}

	w, ok := s.app.(host.Watcher)

	return ok && w.Watching()
}

// reloadNote returns the stderr line for err, once per distinct message.
// The text is sanitized so a path cannot forge extra log lines.
func (s *server) reloadNote(prefix string, err error) (string, bool) {
	line := prefix + localhttp.SanitizeLine(err.Error())
	if line == s.lastNote {
		return "", false
	}

	s.lastNote = line

	return line, true
}
