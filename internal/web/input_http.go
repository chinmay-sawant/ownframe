package web

import (
	"net/http"

	"github.com/chinmay-sawant/ownframe/internal/diag"
	"github.com/chinmay-sawant/ownframe/internal/localhttp"
)

func (s *server) typeText(w http.ResponseWriter, r *http.Request) {
	if !requireOrigin(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	if err := s.kbd().Type(r.Context(), r.PostFormValue("text")); err != nil {
		s.mu.Unlock()
		diag.Warn("type", "err", localhttp.SanitizeLine(err.Error()))
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	s.publishIfChangedLocked()
	s.mu.Unlock()
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *server) backspace(w http.ResponseWriter, r *http.Request) {
	if !requireOrigin(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	if err := s.kbd().Backspace(r.Context()); err != nil {
		s.mu.Unlock()
		diag.Warn("backspace", "err", localhttp.SanitizeLine(err.Error()))
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	s.publishIfChangedLocked()
	s.mu.Unlock()
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
