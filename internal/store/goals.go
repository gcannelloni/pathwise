package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/gcannelloni/pathwise/internal/plan"
)

// Goal returns the user's goal. The boolean is false if none is set.
func (s *Store) Goal(ctx context.Context, userID int64) (plan.Goal, bool, error) {
	var g plan.Goal
	err := s.db.QueryRowContext(ctx,
		"SELECT kind, title, level FROM goals WHERE user_id = ?", userID).Scan(&g.Kind, &g.Title, &g.Level)
	if errors.Is(err, sql.ErrNoRows) {
		return plan.Goal{}, false, nil
	}
	if err != nil {
		return plan.Goal{}, false, fmt.Errorf("load goal: %w", err)
	}
	rows, err := s.db.QueryContext(ctx,
		"SELECT skill_id, excluded FROM goal_skills WHERE user_id = ? ORDER BY skill_id", userID)
	if err != nil {
		return plan.Goal{}, false, fmt.Errorf("load goal skills: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var (
			id       int
			excluded bool
		)
		if err := rows.Scan(&id, &excluded); err != nil {
			return plan.Goal{}, false, fmt.Errorf("scan goal skill: %w", err)
		}
		if excluded {
			g.Excluded = append(g.Excluded, id)
		} else {
			g.Targets = append(g.Targets, id)
		}
	}
	return g, true, rows.Err()
}

// SaveGoal replaces the user's goal.
func (s *Store) SaveGoal(ctx context.Context, userID int64, g plan.Goal) error {
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO goals (user_id, kind, title, level) VALUES (?, ?, ?, ?)
			 ON CONFLICT (user_id) DO UPDATE SET kind = excluded.kind, title = excluded.title, level = excluded.level`,
			userID, g.Kind, g.Title, g.Level)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM goal_skills WHERE user_id = ?", userID); err != nil {
			return err
		}
		insert := func(ids []int, excluded bool) error {
			for _, id := range ids {
				_, err := tx.ExecContext(ctx,
					"INSERT OR IGNORE INTO goal_skills (user_id, skill_id, excluded) VALUES (?, ?, ?)",
					userID, id, excluded)
				if err != nil {
					return err
				}
			}
			return nil
		}
		if err := insert(g.Targets, false); err != nil {
			return err
		}
		return insert(g.Excluded, true)
	})
	if err != nil {
		return fmt.Errorf("save goal: %w", err)
	}
	return nil
}
