package web

import (
	"context"
	"errors"
	"testing"
)

func TestReloadRunsPollFuncUnderServer(t *testing.T) {
	t.Parallel()

	calls := 0
	s := &server{poll: func(context.Context) error { calls++; return nil }}

	s.reload(context.Background())
	s.reload(context.Background())

	if calls != 2 {
		t.Fatalf("poll calls = %d, want 2", calls)
	}
	if !s.watching() {
		t.Fatal("a server with PollFunc must make the shell refresh")
	}
}

func TestReloadSurvivesPollFuncError(t *testing.T) {
	t.Parallel()

	s := &server{poll: func(context.Context) error { return errors.New("inbox closed") }}

	s.reload(context.Background())

	if s.lastNote != "poll: inbox closed" {
		t.Fatalf("lastNote = %q", s.lastNote)
	}
}

func TestWatchingIsFalseWithoutPollFunc(t *testing.T) {
	t.Parallel()

	if (&server{}).watching() {
		t.Fatal("plain server must not refresh the shell")
	}
}
