package web

import (
	"context"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/chinmay-sawant/ownframe/internal/debugtag"
	"github.com/chinmay-sawant/ownframe/internal/diag"
	"github.com/chinmay-sawant/ownframe/internal/host"
	"github.com/chinmay-sawant/ownframe/internal/localhttp"
)

const shutdownTimeout = 2 * time.Second

// ServeWithOptions listens on addr.
func ServeWithOptions(app host.Screen, addr string, opts Options) error {
	return ServeWithOptionsContext(context.Background(), app, addr, opts)
}

// ServeWithOptionsContext stops on ctx end.
func ServeWithOptionsContext(ctx context.Context, app host.Screen, addr string, opts Options) error {
	if ctx == nil {
		return ErrNilContext
	}
	if app == nil {
		return ErrNilApp
	}
	if opts.Listener != nil {
		if laddr := opts.Listener.Addr(); laddr != nil && (addr == "" || strings.HasSuffix(addr, ":0")) {
			addr = laddr.String()
		}
	}
	if err := checkBindAddr(addr, opts); err != nil {
		return err
	}
	t, err := template.New("shell").Parse(shellHTML)
	if err != nil {
		return err
	}
	srv := &server{app: app, shell: t, perf: effectivePprof(opts), debugEnabled: effectiveDebug(opts), redactPasswords: opts.InsecureAllowRemoteBind, poll: opts.PollFunc, subs: map[chan []byte]struct{}{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", srv.page)
	mux.HandleFunc("GET /frame.png", srv.frame)
	mux.HandleFunc("GET /state", srv.state)
	mux.HandleFunc("GET /events", srv.events)
	mux.HandleFunc("GET /dom", srv.dom)
	mux.HandleFunc("GET /audio", srv.audio)
	// After the fixed routes. A template url("logo") asks for /logo.
	mux.HandleFunc("GET /{img...}", srv.image)
	if srv.debugEnabled {
		if debugtag.Enabled {
			mux.HandleFunc("GET /debug/state", srv.debug)
		} else {
			diag.Warn("web: debug endpoints need -tags ownframe_debug")
		}
	}
	if effectivePprof(opts) {
		registerPprof(mux)
	}
	mux.Handle("POST /hover", srv.limit(http.HandlerFunc(srv.hover)))
	mux.Handle("POST /click", srv.limit(http.HandlerFunc(srv.click)))
	mux.Handle("POST /type", srv.limit(http.HandlerFunc(srv.typeText)))
	mux.Handle("POST /backspace", srv.limit(http.HandlerFunc(srv.backspace)))
	mux.Handle("POST /key", srv.limit(http.HandlerFunc(srv.key)))
	mux.Handle("POST /wheel", srv.limit(http.HandlerFunc(srv.wheel)))
	mux.Handle("POST /change", srv.limit(http.HandlerFunc(srv.change)))
	var ln net.Listener
	if opts.Listener != nil {
		ln = opts.Listener
	} else {
		var err error
		ln, err = (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
		if err != nil {
			return err
		}
	}
	stopTick := srv.startTick(ctx)
	defer stopTick()
	fmt.Println("http://" + ln.Addr().String() + "/")
	// WriteTimeout stays zero so the long-lived GET /events stream is not
	// cut mid-connection. The service binds loopback only and serves small
	// JSON/PNG bodies; slow-loris protection comes from the read timeouts.
	hs := &http.Server{
		Handler:           localhttp.PanicRecovery("web handler panic", localhttp.SecurityHeaders(localhttp.RequireLocalHost(localhttp.BindHostName(addr), mux))),
		BaseContext:       func(net.Listener) context.Context { return ctx },
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		IdleTimeout:       idleTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
	}
	stop := context.AfterFunc(ctx, func() {
		srv.closeSubs()
		shutCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		_ = hs.Shutdown(shutCtx)
	})
	defer stop()
	err = hs.Serve(ln)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}
