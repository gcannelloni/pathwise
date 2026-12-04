package store

import (
	"context"
	"fmt"

	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/skill"
)

// Holdings returns the skills in a user's profile.
func (s *Store) Holdings(ctx context.Context, userID int64) ([]plan.Holding, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT skill_id, level, years FROM holdings WHERE user_id = ?", userID)
	if err != nil {
		return nil, fmt.Errorf("list holdings: %w", err)
	}
	defer rows.Close()
	var out []plan.Holding
	for rows.Next() {
		var h plan.Holding
		if err := rows.Scan(&h.SkillID, &h.Level, &h.Years); err != nil {
			return nil, fmt.Errorf("scan holding: %w", err)
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// SetHolding adds a skill to a profile or updates it.
func (s *Store) SetHolding(ctx context.Context, userID int64, h plan.Holding) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO holdings (user_id, skill_id, level, years) VALUES (?, ?, ?, ?)
		 ON CONFLICT (user_id, skill_id) DO UPDATE SET level = excluded.level, years = excluded.years`,
		userID, h.SkillID, h.Level, h.Years)
	if err != nil {
		return fmt.Errorf("set holding: %w", err)
	}
	return nil
}

// RaiseHolding lifts a skill in a profile to at least level, keeping the
// years already recorded. It never lowers a level.
func (s *Store) RaiseHolding(ctx context.Context, userID int64, skillID int, level skill.Level) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO holdings (user_id, skill_id, level) VALUES (?, ?, ?)
		 ON CONFLICT (user_id, skill_id) DO UPDATE SET level = MAX(level, excluded.level)`,
		userID, skillID, level)
	if err != nil {
		return fmt.Errorf("raise holding: %w", err)
	}
	return nil
}

// DeleteHolding removes a skill from a profile. Removing one that is not
// there is not an error.
func (s *Store) DeleteHolding(ctx context.Context, userID int64, skillID int) error {
	_, err := s.db.ExecContext(ctx,
		"DELETE FROM holdings WHERE user_id = ? AND skill_id = ?", userID, skillID)
	if err != nil {
		return fmt.Errorf("delete holding: %w", err)
	}
	return nil
}
