// Package localhttp shares loopback HTTP binding, Host-header allowlisting,
// security headers, panic recovery, log sanitization, and display-op counting
// between internal/web and the optional window debug server.
package localhttp

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/chinmay-sawant/blinkless/layout"

	"github.com/chinmay-sawant/ownframe/internal/diag"
)

const sanitizeMaxLen = 500

// BindHostName returns the listen host from addr for Host-header matching.
func BindHostName(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return ""
	}
	return host
}

// AllowedHost reports whether host is a loopback host or matches configuredName.
func AllowedHost(host, configuredName string) bool {
	name := host
	if h, _, err := net.SplitHostPort(host); err == nil {
		name = h
	}
	name = strings.ToLower(strings.TrimSpace(name))
	name = strings.Trim(name, "[]")
	switch name {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	return configuredName != "" && name == strings.ToLower(configuredName)
}

// RequireLocalHost rejects DNS-rebinding Host headers before next runs.
func RequireLocalHost(configuredName string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !AllowedHost(r.Host, configuredName) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// SecurityHeaders sets nosniff, DENY framing, no-referrer, and a restrictive
// permissions policy on HTTP responses.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		next.ServeHTTP(w, r)
	})
}

// PanicRecovery converts a handler panic into HTTP 500 without crashing Serve.
func PanicRecovery(logPrefix string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				diag.Error(logPrefix+": handler panic", "panic", SanitizeLine(fmt.Sprint(rec)))
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// ValidateBindAddr checks that addr includes host and port and rejects
// unspecified/wildcard IPs. When requireLoopback is true, only localhost or
// loopback IPs pass.
func ValidateBindAddr(addr string, requireLoopback bool) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if host == "" || port == "" {
		return errors.New("bind address must include a non-empty host and port")
	}
	trimmed := strings.Trim(host, "[]")
	if ip := net.ParseIP(trimmed); ip != nil && ip.IsUnspecified() {
		return errors.New("bind address must not use an unspecified or wildcard IP")
	}
	if host == "0.0.0.0" || host == "::" || host == "[::]" {
		return errors.New("bind address must not use an unspecified or wildcard IP")
	}
	if !requireLoopback || strings.EqualFold(host, "localhost") {
		return nil
	}
	if ip := net.ParseIP(trimmed); ip == nil || !ip.IsLoopback() {
		return errors.New("bind address must be loopback (127.0.0.1, ::1, or localhost)")
	}
	return nil
}

// SanitizeLine strips CR/LF so error text cannot forge log or JSON lines, and
// truncates long messages.
func SanitizeLine(s string) string {
	s = strings.ReplaceAll(s, "\r", "_")
	s = strings.ReplaceAll(s, "\n", "_")
	if len(s) > sanitizeMaxLen {
		s = s[:sanitizeMaxLen]
	}
	return s
}

// OpCounts counts paintable operations in display, keyed by kind name.
func OpCounts(display *layout.Display) map[string]int {
	counts := map[string]int{}
	if display == nil {
		return counts
	}
	for i := range display.Ops {
		name := OpKindName(display.Ops[i].Kind)
		if name == "" {
			continue
		}
		counts[name]++
		counts["total"]++
	}
	return counts
}

// OpKindName returns the debug endpoint name for one operation kind, or empty
// for non-painting operations.
func OpKindName(kind layout.DisplayKind) string {
	switch kind {
	case layout.DisplayOpFillRect:
		return "fill"
	case layout.DisplayOpStrokeRect:
		return "stroke"
	case layout.DisplayOpLine:
		return "line"
	case layout.DisplayOpText:
		return "text"
	case layout.DisplayOpBullet:
		return "bullet"
	case layout.DisplayOpImage:
		return "image"
	case layout.DisplayOpGridRun:
		return "grid"
	case layout.DisplayOpPath:
		return "path"
	}
	return ""
}
