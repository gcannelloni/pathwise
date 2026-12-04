package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/gcannelloni/pathwise/internal/skill"
)

// SeedSkills inserts the starter graph if the skills table is empty. Parents
// may come after their children in the input, so foreign keys are checked at
// commit.
func (s *Store) SeedSkills(ctx context.Context, skills []skill.Skill) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM skills").Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return nil
		}
		if _, err := tx.ExecContext(ctx, "PRAGMA defer_foreign_keys = ON"); err != nil {
			return err
		}
		stmt, err := tx.PrepareContext(ctx, "INSERT INTO skills (id, name, parent_id) VALUES (?, ?, ?)")
		if err != nil {
			return err
		}
		defer stmt.Close()
		for _, sk := range skills {
			if _, err := stmt.ExecContext(ctx, sk.ID, sk.Name, nullInt(sk.ParentID)); err != nil {
				return fmt.Errorf("seed skill %q: %w", sk.Name, err)
			}
		}
		return nil
	})
}

// Skills returns every skill, starter and custom.
func (s *Store) Skills(ctx context.Context) ([]skill.Skill, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, name, COALESCE(parent_id, 0), custom FROM skills")
	if err != nil {
		return nil, fmt.Errorf("list skills: %w", err)
	}
	defer rows.Close()
	var out []skill.Skill
	for rows.Next() {
		var sk skill.Skill
		if err := rows.Scan(&sk.ID, &sk.Name, &sk.ParentID, &sk.Custom); err != nil {
			return nil, fmt.Errorf("scan skill: %w", err)
		}
		out = append(out, sk)
	}
	return out, rows.Err()
}

// AddSkill stores a custom skill and returns it with its new ID.
func (s *Store) AddSkill(ctx context.Context, name string, parentID int) (skill.Skill, error) {
	res, err := s.db.ExecContext(ctx,
		"INSERT INTO skills (name, parent_id, custom) VALUES (?, ?, 1)", name, nullInt(parentID))
	if err != nil {
		return skill.Skill{}, fmt.Errorf("add skill %q: %w", name, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return skill.Skill{}, fmt.Errorf("add skill %q: %w", name, err)
	}
	return skill.Skill{ID: int(id), Name: name, ParentID: parentID, Custom: true}, nil
}
