package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"

	"github.com/gcannelloni/pathwise/internal/service"
	"github.com/gcannelloni/pathwise/internal/skill"
	"github.com/gcannelloni/pathwise/internal/store"
)

// maxBody bounds form and JSON request bodies.
const maxBody = 64 << 10

var funcs = template.FuncMap{
	"cssVersion": sync.OnceValue(cssVersion),
	"join":       strings.Join,
	"inc":        func(i int) int { return i + 1 },
	// lineage renders the ancestors of a skill, root first: "JavaScript › Node.js".
	"lineage": func(g *skill.Graph, id int) string {
		ancestors := g.Ancestors(id)
		names := make([]string, len(ancestors))
		for i, a := range ancestors {
			names[len(ancestors)-1-i] = a.Name
		}
		return strings.Join(names, " › ")
	},
}

// cssVersion is a short hash of the embedded stylesheet. The layout puts it
// in the stylesheet's URL, so a browser never shows a new page with the
// stylesheet of an older build.
func cssVersion() string {
	data, err := assets.ReadFile("static/style.css")
	if err != nil {
		return "0"
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:4])
}

// render executes a page into a buffer first, so a template error becomes a
// clean 500 instead of half a page.
func (s *Server) render(w http.ResponseWriter, status int, page string, data any) {
	var buf bytes.Buffer
	if err := s.pages[page].Execute(&buf, data); err != nil {
		s.log.Error("render", "page", page, "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := buf.WriteTo(w); err != nil {
		s.log.Debug("write response", "err", err)
	}
}

// statusFor maps an error to an HTTP status and a message safe to show.
func statusFor(err error) (int, string) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return http.StatusNotFound, "not found"
	case errors.Is(err, service.ErrInvalid):
		return http.StatusBadRequest, strings.TrimPrefix(err.Error(), service.ErrInvalid.Error()+": ")
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}

// fail writes an error as a plain-text page.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	status, msg := statusFor(err)
	if status == http.StatusInternalServerError {
		s.log.Error("request failed", "path", r.URL.Path, "err", err)
	}
	http.Error(w, msg, status)
}

// pathID reads a positive integer path value such as {user} or {skill}.
func pathID(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id <= 0 {
		return 0, store.ErrNotFound
	}
	return id, nil
}

// action adapts a form handler: it resolves the user, parses the form, runs
// fn and redirects back to a section of the user page. Bad input comes back
// as a message on that page rather than as an error page.
func (s *Server) action(section string, fn func(r *http.Request, userID int64) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := pathID(r, "user")
		if err != nil {
			s.fail(w, r, err)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad form", http.StatusBadRequest)
			return
		}
		target := url.URL{Path: "/users/" + strconv.FormatInt(userID, 10), Fragment: section}
		if err := fn(r, userID); err != nil {
			status, msg := statusFor(err)
			if status != http.StatusBadRequest {
				s.fail(w, r, err)
				return
			}
			target.RawQuery = url.Values{"error": {msg}}.Encode()
		}
		http.Redirect(w, r, target.String(), http.StatusSeeOther)
	}
}

// formInt reads an optional integer form field; empty or malformed is 0.
func formInt(r *http.Request, name string) int {
	n, _ := strconv.Atoi(r.PostFormValue(name))
	return n
}
