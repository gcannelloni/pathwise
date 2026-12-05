package service

import (
	"context"
	"slices"

	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/skill"
)

// SetGoal sets what the user is aiming for. A nil targets keeps the target
// skills of an existing goal; anything else replaces them. Skills removed
// from the gap by hand stay removed.
func (s *Service) SetGoal(ctx context.Context, userID int64, kind plan.GoalKind, title string, level skill.Level, targets []int) error {
	if !slices.Contains(plan.GoalKinds, kind) {
		return invalidf("choose a goal kind")
	}
	title, err := cleanName("goal title", title)
	if err != nil {
		return err
	}
	if !level.Valid() {
		return invalidf("choose a target level from basic to expert")
	}
	if targets != nil {
		graph, err := s.Graph(ctx)
		if err != nil {
			return err
		}
		for _, id := range targets {
			if _, ok := graph.Skill(id); !ok {
				return invalidf("unknown target skill %d", id)
			}
		}
	}
	return s.updateGoal(ctx, userID, true, func(g *plan.Goal) {
		g.Kind, g.Title, g.Level = kind, title, level
		if targets != nil {
			g.Targets = slices.Compact(slices.Sorted(slices.Values(targets)))
		}
	})
}

// ApplyTemplate replaces the user's goal with a predefined role.
func (s *Service) ApplyTemplate(ctx context.Context, userID int64, key string) error {
	i := slices.IndexFunc(Templates, func(t Template) bool { return t.Key == key })
	if i < 0 {
		return invalidf("unknown role template %q", key)
	}
	graph, err := s.Graph(ctx)
	if err != nil {
		return err
	}
	tmpl := Templates[i]
	return s.updateGoal(ctx, userID, true, func(g *plan.Goal) {
		*g = plan.Goal{Kind: plan.Role, Title: tmpl.Title, Level: skill.Intermediate, Targets: tmpl.targets(graph)}
	})
}

// AddTarget adds a skill to the goal, which also brings it back if it had
// been removed from the gap.
func (s *Service) AddTarget(ctx context.Context, userID int64, ref SkillRef) error {
	if err := s.requireGoal(ctx, userID); err != nil {
		return err
	}
	id, err := s.resolve(ctx, ref)
	if err != nil {
		return err
	}
	return s.updateGoal(ctx, userID, false, func(g *plan.Goal) {
		if !slices.Contains(g.Targets, id) {
			g.Targets = append(g.Targets, id)
		}
		g.Excluded = without(g.Excluded, id)
	})
}

// RemoveTarget drops a target skill from the goal.
func (s *Service) RemoveTarget(ctx context.Context, userID int64, skillID int) error {
	return s.updateGoal(ctx, userID, false, func(g *plan.Goal) {
		g.Targets = without(g.Targets, skillID)
	})
}

// Exclude removes a skill from the gap without changing the goal's targets:
// the user's way of saying "I do not need this one".
func (s *Service) Exclude(ctx context.Context, userID int64, skillID int) error {
	graph, err := s.Graph(ctx)
	if err != nil {
		return err
	}
	if _, ok := graph.Skill(skillID); !ok {
		return invalidf("unknown skill %d", skillID)
	}
	return s.updateGoal(ctx, userID, false, func(g *plan.Goal) {
		if !slices.Contains(g.Excluded, skillID) {
			g.Excluded = append(g.Excluded, skillID)
		}
	})
}

// Include undoes Exclude.
func (s *Service) Include(ctx context.Context, userID int64, skillID int) error {
	return s.updateGoal(ctx, userID, false, func(g *plan.Goal) {
		g.Excluded = without(g.Excluded, skillID)
	})
}

func without(ids []int, id int) []int {
	return slices.DeleteFunc(slices.Clone(ids), func(other int) bool { return other == id })
}

func (s *Service) requireGoal(ctx context.Context, userID int64) error {
	if _, err := s.store.User(ctx, userID); err != nil {
		return err
	}
	_, ok, err := s.store.Goal(ctx, userID)
	if err != nil {
		return err
	}
	if !ok {
		return invalidf("set a goal first")
	}
	return nil
}

// updateGoal loads the user's goal, applies change, saves it and reconciles
// the path. With create false, a missing goal is an error.
func (s *Service) updateGoal(ctx context.Context, userID int64, create bool, change func(*plan.Goal)) error {
	if _, err := s.store.User(ctx, userID); err != nil {
		return err
	}
	goal, ok, err := s.store.Goal(ctx, userID)
	if err != nil {
		return err
	}
	if !ok && !create {
		return invalidf("set a goal first")
	}
	change(&goal)
	if err := s.store.SaveGoal(ctx, userID, goal); err != nil {
		return err
	}
	return s.reconcile(ctx, userID)
}
