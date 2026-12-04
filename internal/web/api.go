package web

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/service"
	"github.com/gcannelloni/pathwise/internal/skill"
)

// routeAPI registers the JSON API. Every change to a user answers with that
// user's fresh overview, so a client never has to guess what moved.
func (s *Server) routeAPI(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/skills", s.apiSkills)
	mux.HandleFunc("GET /api/v1/users", s.apiUsers)
	mux.HandleFunc("POST /api/v1/users", s.apiCreateUser)
	mux.HandleFunc("GET /api/v1/users/{user}", s.apiUser(nil))
	mux.HandleFunc("PUT /api/v1/users/{user}/skills/{skill}", s.apiUser(s.apiSetHolding))
	mux.HandleFunc("DELETE /api/v1/users/{user}/skills/{skill}", s.apiUser(onSkill(s.svc.RemoveHolding)))
	mux.HandleFunc("PUT /api/v1/users/{user}/goal", s.apiUser(s.apiSetGoal))
	mux.HandleFunc("PUT /api/v1/users/{user}/gap/excluded/{skill}", s.apiUser(onSkill(s.svc.Exclude)))
	mux.HandleFunc("DELETE /api/v1/users/{user}/gap/excluded/{skill}", s.apiUser(onSkill(s.svc.Include)))
	mux.HandleFunc("POST /api/v1/users/{user}/steps/{skill}/complete", s.apiUser(onSkill(s.completeStep)))
	mux.HandleFunc("POST /api/v1/users/{user}/advice", s.apiUser(s.advise))
	mux.HandleFunc("POST /api/v1/users/{user}/advice/{skill}/apply", s.apiUser(onSkill(s.svc.ApplySuggestion)))
}

func (s *Server) writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		s.log.Debug("write response", "err", err)
	}
}

func (s *Server) apiFail(w http.ResponseWriter, r *http.Request, err error) {
	status, msg := statusFor(err)
	if status == http.StatusInternalServerError {
		s.log.Error("request failed", "path", r.URL.Path, "err", err)
	}
	s.writeJSON(w, status, map[string]string{"error": msg})
}

// decode reads a JSON body into v, rejecting unknown fields. The caller
// bounds the body size.
func decode(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return invalid(fmt.Errorf("bad JSON body: %v", err))
	}
	return nil
}

// apiUser adapts a handler that changes one user: it runs change, if any,
// and answers with the user's overview.
func (s *Server) apiUser(change func(r *http.Request, userID int64) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := pathID(r, "user")
		if err == nil && change != nil {
			r.Body = http.MaxBytesReader(w, r.Body, maxBody)
			err = change(r, userID)
		}
		if err != nil {
			s.apiFail(w, r, err)
			return
		}
		overview, err := s.svc.Overview(r.Context(), userID)
		if err != nil {
			s.apiFail(w, r, err)
			return
		}
		s.writeJSON(w, http.StatusOK, newOverviewJSON(overview))
	}
}

func (s *Server) apiSkills(w http.ResponseWriter, r *http.Request) {
	graph, err := s.svc.Graph(r.Context())
	if err != nil {
		s.apiFail(w, r, err)
		return
	}
	s.writeJSON(w, http.StatusOK, graph.All())
}

func (s *Server) apiUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.svc.Users(r.Context())
	if err != nil {
		s.apiFail(w, r, err)
		return
	}
	out := make([]userJSON, len(users))
	for i, u := range users {
		out[i] = userJSON{ID: u.ID, Name: u.Name}
	}
	s.writeJSON(w, http.StatusOK, out)
}

func (s *Server) apiCreateUser(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	if err := decode(r, &body); err != nil {
		s.apiFail(w, r, err)
		return
	}
	user, err := s.svc.CreateUser(r.Context(), body.Name)
	if err != nil {
		s.apiFail(w, r, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/api/v1/users/%d", user.ID))
	s.writeJSON(w, http.StatusCreated, userJSON{ID: user.ID, Name: user.Name})
}

func (s *Server) apiSetHolding(r *http.Request, userID int64) error {
	id, err := pathID(r, "skill")
	if err != nil {
		return err
	}
	var body struct {
		Level skill.Level `json:"level"`
		Years float64     `json:"years"`
	}
	if err := decode(r, &body); err != nil {
		return err
	}
	ref := service.SkillRef{ID: int(id)}
	return s.svc.SetHolding(r.Context(), userID, ref, body.Level, body.Years)
}

func (s *Server) apiSetGoal(r *http.Request, userID int64) error {
	var body struct {
		Kind    plan.GoalKind `json:"kind"`
		Title   string        `json:"title"`
		Level   skill.Level   `json:"level"`
		Targets []int         `json:"targets"`
	}
	if err := decode(r, &body); err != nil {
		return err
	}
	return s.svc.SetGoal(r.Context(), userID, body.Kind, body.Title, body.Level, body.Targets)
}
