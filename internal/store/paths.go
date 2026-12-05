package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/skill"
)

// Steps returns the user's learning path in order.
func (s *Store) Steps(ctx context.Context, userID int64) ([]plan.Step, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT st.skill_id, sk.name, st.from_level, st.to_level, st.hours, st.status, st.note, st.done_at
		 FROM steps st JOIN skills sk ON sk.id = st.skill_id
		 WHERE st.user_id = ? ORDER BY st.position`, userID)
	if err != nil {
		return nil, fmt.Errorf("list steps: %w", err)
	}
	defer rows.Close()
	var out []plan.Step
	for rows.Next() {
		var (
			st     plan.Step
			doneAt sql.NullInt64
		)
		err := rows.Scan(&st.SkillID, &st.Name, &st.From, &st.To, &st.Hours, &st.Status, &st.Note, &doneAt)
		if err != nil {
			return nil, fmt.Errorf("scan step: %w", err)
		}
		if doneAt.Valid {
			st.DoneAt = time.Unix(doneAt.Int64, 0)
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

// Event is one entry in a user's path history.
type Event struct {
	At     time.Time
	Kind   string
	Skill  string
	Detail string
}

// SavePath replaces the user's path and appends events to the history, in
// one transaction.
func (s *Store) SavePath(ctx context.Context, userID int64, steps []plan.Step, events []Event) error {
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		return savePath(ctx, tx, userID, steps, events)
	})
	if err != nil {
		return fmt.Errorf("save path: %w", err)
	}
	return nil
}

// CompleteStep records a finished step in one transaction: the skill rises
// to level in the profile, the path is replaced and the events are appended.
// Either all of it is stored or none, so the profile and the path cannot
// disagree about what has been learned.
func (s *Store) CompleteStep(ctx context.Context, userID int64, skillID int, level skill.Level, steps []plan.Step, events []Event) error {
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, raiseHolding, userID, skillID, level); err != nil {
			return fmt.Errorf("raise holding: %w", err)
		}
		return savePath(ctx, tx, userID, steps, events)
	})
	if err != nil {
		return fmt.Errorf("complete step: %w", err)
	}
	return nil
}

func savePath(ctx context.Context, tx *sql.Tx, userID int64, steps []plan.Step, events []Event) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM steps WHERE user_id = ?", userID); err != nil {
		return err
	}
	for i, st := range steps {
		var doneAt sql.NullInt64
		if !st.DoneAt.IsZero() {
			doneAt = sql.NullInt64{Int64: st.DoneAt.Unix(), Valid: true}
		}
		_, err := tx.ExecContext(ctx,
			`INSERT INTO steps (user_id, skill_id, position, from_level, to_level, hours, status, note, done_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			userID, st.SkillID, i, st.From, st.To, st.Hours, st.Status, st.Note, doneAt)
		if err != nil {
			return fmt.Errorf("step %q: %w", st.Name, err)
		}
	}
	for _, e := range events {
		_, err := tx.ExecContext(ctx,
			"INSERT INTO events (user_id, at, kind, skill, detail) VALUES (?, ?, ?, ?, ?)",
			userID, e.At.Unix(), e.Kind, e.Skill, e.Detail)
		if err != nil {
			return fmt.Errorf("event: %w", err)
		}
	}
	return nil
}

// Events returns the newest entries of a user's path history, newest first.
func (s *Store) Events(ctx context.Context, userID int64, limit int) ([]Event, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT at, kind, skill, detail FROM events WHERE user_id = ? ORDER BY id DESC LIMIT ?", userID, limit)
	if err != nil {
		return nil, fmt.Errorf("list events: %w", err)
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var (
			e  Event
			at int64
		)
		if err := rows.Scan(&at, &e.Kind, &e.Skill, &e.Detail); err != nil {
			return nil, fmt.Errorf("scan event: %w", err)
		}
		e.At = time.Unix(at, 0)
		out = append(out, e)
	}
	return out, rows.Err()
}
