package web

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/service"
	"github.com/gcannelloni/pathwise/internal/skill"
)

func invalid(err error) error {
	return fmt.Errorf("%w: %v", service.ErrInvalid, err)
}

// skillRef reads the "pick one or name a new one" fields shared by the
// profile and gap forms.
func skillRef(r *http.Request) service.SkillRef {
	return service.SkillRef{
		ID:       formInt(r, "skill_id"),
		NewName:  r.PostFormValue("new_skill"),
		ParentID: formInt(r, "parent_id"),
	}
}

// onSkill adapts a service method that acts on one skill of one user, taking
// the skill from the {skill} path value.
func onSkill(fn func(ctx context.Context, userID int64, skillID int) error) func(*http.Request, int64) error {
	return func(r *http.Request, userID int64) error {
		id, err := pathID(r, "skill")
		if err != nil {
			return err
		}
		return fn(r.Context(), userID, int(id))
	}
}

func (s *Server) setHolding(r *http.Request, userID int64) error {
	level, err := skill.ParseLevel(r.PostFormValue("level"))
	if err != nil {
		return invalid(err)
	}
	var years float64
	if v := strings.TrimSpace(r.PostFormValue("years")); v != "" {
		if years, err = strconv.ParseFloat(v, 64); err != nil {
			return invalid(fmt.Errorf("years of experience must be a number"))
		}
	}
	return s.svc.SetHolding(r.Context(), userID, skillRef(r), level, years)
}

func (s *Server) setGoal(r *http.Request, userID int64) error {
	kind, err := plan.ParseGoalKind(r.PostFormValue("kind"))
	if err != nil {
		return invalid(err)
	}
	level, err := skill.ParseLevel(r.PostFormValue("level"))
	if err != nil {
		return invalid(err)
	}
	return s.svc.SetGoal(r.Context(), userID, kind, r.PostFormValue("title"), level, nil)
}

func (s *Server) applyTemplate(r *http.Request, userID int64) error {
	return s.svc.ApplyTemplate(r.Context(), userID, r.PostFormValue("template"))
}

func (s *Server) addTarget(r *http.Request, userID int64) error {
	return s.svc.AddTarget(r.Context(), userID, skillRef(r))
}

func (s *Server) completeStep(ctx context.Context, userID int64, skillID int) error {
	_, err := s.svc.CompleteStep(ctx, userID, skillID)
	return err
}

// advise asks the advisor and stores its report; the page then shows it.
func (s *Server) advise(r *http.Request, userID int64) error {
	_, err := s.svc.Advise(r.Context(), userID)
	return err
}
