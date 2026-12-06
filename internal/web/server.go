// Package web serves the HTML pages and the JSON API. Handlers only parse
// requests and render results; the rules live in the service package.
package web

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/gcannelloni/pathwise/internal/service"
)

//go:embed templates/*.html static
var assets embed.FS

// Server holds what the handlers need.
type Server struct {
	svc   *service.Service
	log   *slog.Logger
	pages map[string]*template.Template
}

// New parses the embedded templates and returns a Server.
func New(svc *service.Service, log *slog.Logger) (*Server, error) {
	s := &Server{svc: svc, log: log, pages: make(map[string]*template.Template)}
	for _, page := range []string{"index.html", "user.html"} {
		t, err := template.New("layout.html").Funcs(funcs).
			ParseFS(assets, "templates/layout.html", "templates/flow.html", "templates/"+page)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", page, err)
		}
		s.pages[page] = t
	}
	return s, nil
}

// Handler returns the routes wrapped in cross-origin protection, logging and
// panic recovery.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	static, err := fs.Sub(assets, "static")
	if err != nil {
		panic(err) // the directory is embedded at build time
	}
	files := http.StripPrefix("/static/", http.FileServerFS(static))
	mux.HandleFunc("GET /static/", func(w http.ResponseWriter, r *http.Request) {
		// Embedded files carry no modification time, so a browser cannot
		// tell a stale copy from a fresh one after an upgrade. Ask it to
		// fetch each time; the files are small.
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, "ok")
	})

	// Pages.
	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("POST /users", s.handleCreateUser)
	mux.HandleFunc("GET /users/{user}", s.handleUser)

	// Form actions; each redirects back to a section of the user page.
	mux.HandleFunc("POST /users/{user}/skills", s.action("profile", s.setHolding))
	mux.HandleFunc("POST /users/{user}/skills/{skill}/delete", s.action("profile", onSkill(s.svc.RemoveHolding)))
	mux.HandleFunc("POST /users/{user}/goal", s.action("goal", s.setGoal))
	mux.HandleFunc("POST /users/{user}/goal/template", s.action("goal", s.applyTemplate))
	mux.HandleFunc("POST /users/{user}/targets", s.action("gap", s.addTarget))
	mux.HandleFunc("POST /users/{user}/targets/{skill}/delete", s.action("goal", onSkill(s.svc.RemoveTarget)))
	mux.HandleFunc("POST /users/{user}/gap/{skill}/exclude", s.action("gap", onSkill(s.svc.Exclude)))
	mux.HandleFunc("POST /users/{user}/gap/{skill}/include", s.action("gap", onSkill(s.svc.Include)))
	mux.HandleFunc("POST /users/{user}/steps/{skill}/complete", s.action("path", onSkill(s.completeStep)))
	mux.HandleFunc("POST /users/{user}/steps/{skill}/restore", s.action("path", onSkill(s.svc.RestoreStep)))

	mux.HandleFunc("POST /users/{user}/advice", s.action("path", s.advise))
	mux.HandleFunc("POST /users/{user}/advice/{skill}/apply", s.action("path", onSkill(s.svc.ApplySuggestion)))

	s.routeAPI(mux)
	// Reject state-changing requests that a browser sends from another site.
	// Requests without browser headers, such as curl against the API, pass.
	protected := http.NewCrossOriginProtection().Handler(mux)
	return s.recoverPanic(s.logRequests(protected))
}

// statusRecorder remembers the status code a handler wrote.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		s.log.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", time.Since(start).Round(time.Millisecond),
		)
	})
}

func (s *Server) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				s.log.Error("panic", "path", r.URL.Path, "value", v)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
