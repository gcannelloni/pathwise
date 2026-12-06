package web

import (
	"net/http"
	"strconv"

	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/service"
	"github.com/gcannelloni/pathwise/internal/skill"
	"github.com/gcannelloni/pathwise/internal/store"
)

type indexPage struct {
	Users []store.User
	Error string
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	users, err := s.svc.Users(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, http.StatusOK, "index.html", indexPage{Users: users, Error: r.URL.Query().Get("error")})
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	user, err := s.svc.CreateUser(r.Context(), r.PostFormValue("name"))
	if err != nil {
		status, msg := statusFor(err)
		if status != http.StatusBadRequest {
			s.fail(w, r, err)
			return
		}
		users, _ := s.svc.Users(r.Context())
		s.render(w, status, "index.html", indexPage{Users: users, Error: msg})
		return
	}
	http.Redirect(w, r, "/users/"+strconv.FormatInt(user.ID, 10), http.StatusSeeOther)
}

// userPage is the view model of the user page.
type userPage struct {
	*service.Overview
	Flow      flowView
	Path      []stepBox
	Skills    []skill.Skill
	Levels    []skill.Level
	Kinds     []plan.GoalKind
	Templates []service.Template
	Error     string
}

func (s *Server) handleUser(w http.ResponseWriter, r *http.Request) {
	userID, err := pathID(r, "user")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	overview, err := s.svc.Overview(r.Context(), userID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, http.StatusOK, "user.html", userPage{
		Overview:  overview,
		Flow:      newFlow(overview),
		Path:      newPath(overview),
		Skills:    overview.Graph.All(),
		Levels:    skill.Levels,
		Kinds:     plan.GoalKinds,
		Templates: service.Templates,
		Error:     r.URL.Query().Get("error"),
	})
}
