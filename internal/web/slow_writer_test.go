package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// blockingWriter stalls its first Write until release is closed, like a
// client that stops reading its socket.
type blockingWriter struct {
	header  http.Header
	entered chan struct{}
	release chan struct{}
}

func (b *blockingWriter) Header() http.Header { return b.header }
func (b *blockingWriter) WriteHeader(int) {
	select {
	case b.entered <- struct{}{}:
	default:
	}
	<-b.release
}
func (b *blockingWriter) Write(p []byte) (int, error) {
	select {
	case b.entered <- struct{}{}:
	default:
	}
	<-b.release

	return len(p), nil
}

// TestHandlersReleaseLockBeforeSocketWrite proves the tick loop's mutex is
// free while a slow client holds a response write open.
func TestHandlersReleaseLockBeforeSocketWrite(t *testing.T) {
	handlers := map[string]struct {
		method string
		target string
		body   string
		pick   func(*server) http.HandlerFunc
	}{
		"/state":          {http.MethodGet, "/state", "", func(s *server) http.HandlerFunc { return s.state }},
		"/dom":            {http.MethodGet, "/dom", "", func(s *server) http.HandlerFunc { return s.dom }},
		"/":               {http.MethodGet, "/", "", func(s *server) http.HandlerFunc { return s.page }},
		"/debug/state":    {http.MethodGet, "/debug/state", "", func(s *server) http.HandlerFunc { return s.debug }},
		"/frame.png":      {http.MethodGet, "/frame.png", "", func(s *server) http.HandlerFunc { return s.frame }},
		"/click":          {http.MethodPost, "/click?x=5&y=5", "", func(s *server) http.HandlerFunc { return s.click }},
		"/click-bad":      {http.MethodPost, "/click?x=nope&y=5", "", func(s *server) http.HandlerFunc { return s.click }},
		"/type":           {http.MethodPost, "/type", "text=a", func(s *server) http.HandlerFunc { return s.typeText }},
		"/backspace":      {http.MethodPost, "/backspace", "", func(s *server) http.HandlerFunc { return s.backspace }},
		"/key":            {http.MethodPost, "/key", "key=a&down=1", func(s *server) http.HandlerFunc { return s.key }},
		"/wheel":          {http.MethodPost, "/wheel", "x=5&y=5&dx=0&dy=-1", func(s *server) http.HandlerFunc { return s.wheel }},
		"/hover":          {http.MethodPost, "/hover", "x=5&y=5", func(s *server) http.HandlerFunc { return s.hover }},
		"/change":         {http.MethodPost, "/change", "id=login&value=hi", func(s *server) http.HandlerFunc { return s.change }},
		"/change-caret":   {http.MethodPost, "/change", "id=login&caret=1", func(s *server) http.HandlerFunc { return s.change }},
		"/change-checked": {http.MethodPost, "/change", "id=login&checked=1", func(s *server) http.HandlerFunc { return s.change }},
	}
	for name, tc := range handlers {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			srv := &server{app: &pngScreen{domScreen{width: 100, height: 50, source: "<p>hi</p>"}}}
			w := &blockingWriter{header: http.Header{}, entered: make(chan struct{}, 1), release: make(chan struct{})}
			done := make(chan struct{})
			go func() {
				defer close(done)
				var bodyReader *strings.Reader
				if tc.body != "" {
					bodyReader = strings.NewReader(tc.body)
				}
				var r *http.Request
				if bodyReader != nil {
					r = httptest.NewRequestWithContext(t.Context(), tc.method, "http://example.com"+tc.target, bodyReader)
					r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				} else {
					r = httptest.NewRequestWithContext(t.Context(), tc.method, "http://example.com"+tc.target, nil)
				}
				r.Header.Set("Origin", "http://example.com")
				tc.pick(srv)(w, r)
			}()

			select {
			case <-w.entered:
			case <-time.After(2 * time.Second):
				t.Fatal("handler never wrote")
			}
			locked := make(chan struct{})
			go func() {
				srv.mu.Lock()
				srv.mu.Unlock() //nolint:staticcheck // reason: only acquisition is under test.
				close(locked)
			}()
			select {
			case <-locked:
			case <-time.After(2 * time.Second):
				close(w.release)
				t.Fatal("server mutex held across the socket write")
			}
			close(w.release)
			<-done
		})
	}
}

// pngScreen is a domScreen that serves a fixed PNG for /frame.png and stubs
// input/hover handlers so mutating routes execute under test.
type pngScreen struct{ domScreen }

func (*pngScreen) PNG() []byte                                   { return []byte("\x89PNG") }
func (*pngScreen) Type(context.Context, string) error            { return nil }
func (*pngScreen) Backspace(context.Context) error               { return nil }
func (*pngScreen) KeyDown(context.Context, string) error         { return nil }
func (*pngScreen) KeyUp(context.Context, string) error           { return nil }
func (*pngScreen) Submit(context.Context) error                  { return nil }
func (*pngScreen) Hover(context.Context, float64, float64) error { return nil }
