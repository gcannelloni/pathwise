package service

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/gcannelloni/pathwise/internal/advisor"
	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/skill"
	"github.com/gcannelloni/pathwise/internal/store"
)

// HeldSkill is a profile entry joined with its skill.
type HeldSkill struct {
	Skill skill.Skill
	Level skill.Level
	Years float64
}

// Overview is everything known about one user: profile, goal, gap and path.
type Overview struct {
	User     store.User
	Graph    *skill.Graph
	Holdings []HeldSkill
	Goal     *plan.Goal    // nil until a goal is set
	Targets  []skill.Skill // the goal's target skills
	Gap      plan.Gap
	Steps    []plan.Step
	Progress plan.Progress
	History  []store.Event
	// Advice is the advisor's last report, limited to steps still open; nil
	// if the advisor has not been asked.
	Advice *advisor.Report
}

// Suggestion returns the advisor's open suggestion for a step, or nil.
func (o *Overview) Suggestion(skillID int) *advisor.Suggestion {
	if o.Advice == nil {
		return nil
	}
	for i, sg := range o.Advice.Suggestions {
		if sg.SkillID == skillID {
			return &o.Advice.Suggestions[i]
		}
	}
	return nil
}

// Overview loads the full picture for one user.
func (s *Service) Overview(ctx context.Context, userID int64) (*Overview, error) {
	user, err := s.store.User(ctx, userID)
	if err != nil {
		return nil, err
	}
	graph, err := s.Graph(ctx)
	if err != nil {
		return nil, err
	}
	holdings, err := s.store.Holdings(ctx, userID)
	if err != nil {
		return nil, err
	}
	o := &Overview{User: user, Graph: graph}
	for _, h := range holdings {
		if sk, ok := graph.Skill(h.SkillID); ok {
			o.Holdings = append(o.Holdings, HeldSkill{Skill: sk, Level: h.Level, Years: h.Years})
		}
	}
	slices.SortFunc(o.Holdings, func(a, b HeldSkill) int {
		return cmp.Or(
			cmp.Compare(b.Level, a.Level),
			cmp.Compare(strings.ToLower(a.Skill.Name), strings.ToLower(b.Skill.Name)),
		)
	})

	goal, ok, err := s.store.Goal(ctx, userID)
	if err != nil {
		return nil, err
	}
	if ok {
		o.Goal = &goal
		for _, id := range goal.Targets {
			if sk, ok := graph.Skill(id); ok {
				o.Targets = append(o.Targets, sk)
			}
		}
		o.Gap = plan.Analyze(graph, plan.Levels(holdings), goal)
	}

	if o.Steps, err = s.store.Steps(ctx, userID); err != nil {
		return nil, err
	}
	o.Progress = plan.Summarize(o.Steps)
	if o.History, err = s.store.Events(ctx, userID, historySize); err != nil {
		return nil, err
	}
	if o.Advice, err = s.advice(ctx, userID, o.Steps); err != nil {
		return nil, err
	}
	return o, nil
}
