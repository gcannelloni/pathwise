package service

import (
	"context"
	"strings"

	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/skill"
)

// SkillRef names a skill either by ID or, for one not in the graph yet, by
// name and optional parent.
type SkillRef struct {
	ID       int
	NewName  string
	ParentID int
}

// resolve returns the ID of the referenced skill, creating a custom skill
// when the reference is by name.
func (s *Service) resolve(ctx context.Context, ref SkillRef) (int, error) {
	graph, err := s.Graph(ctx)
	if err != nil {
		return 0, err
	}
	if strings.TrimSpace(ref.NewName) == "" {
		if _, ok := graph.Skill(ref.ID); !ok {
			return 0, invalidf("choose a skill or name a new one")
		}
		return ref.ID, nil
	}
	name, err := cleanName("skill name", ref.NewName)
	if err != nil {
		return 0, err
	}
	if err := graph.CheckNew(name, ref.ParentID); err != nil {
		return 0, invalidf("%v", err)
	}
	sk, err := s.store.AddSkill(ctx, name, ref.ParentID)
	if err != nil {
		return 0, err
	}
	return sk.ID, nil
}

// SetHolding adds a skill to the user's profile or updates its level.
func (s *Service) SetHolding(ctx context.Context, userID int64, ref SkillRef, level skill.Level, years float64) error {
	if !level.Valid() {
		return invalidf("choose a level from basic to expert")
	}
	if years < 0 || years > maxYears {
		return invalidf("years of experience must be between 0 and %d", maxYears)
	}
	if _, err := s.store.User(ctx, userID); err != nil {
		return err
	}
	id, err := s.resolve(ctx, ref)
	if err != nil {
		return err
	}
	if err := s.store.SetHolding(ctx, userID, plan.Holding{SkillID: id, Level: level, Years: years}); err != nil {
		return err
	}
	return s.reconcile(ctx, userID)
}

// RemoveHolding takes a skill out of the user's profile.
func (s *Service) RemoveHolding(ctx context.Context, userID int64, skillID int) error {
	if err := s.store.DeleteHolding(ctx, userID, skillID); err != nil {
		return err
	}
	return s.reconcile(ctx, userID)
}
