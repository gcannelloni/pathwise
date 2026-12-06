package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// SaveAdvice stores the advisor's latest report for a user, replacing any
// earlier one. The report is opaque to the store.
func (s *Store) SaveAdvice(ctx context.Context, userID int64, report []byte) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO advice (user_id, report) VALUES (?, ?)
		 ON CONFLICT (user_id) DO UPDATE SET report = excluded.report`,
		userID, string(report))
	if err != nil {
		return fmt.Errorf("save advice: %w", err)
	}
	return nil
}

// Advice returns the stored report for a user, or nil if there is none.
func (s *Store) Advice(ctx context.Context, userID int64) ([]byte, error) {
	var report string
	err := s.db.QueryRowContext(ctx, "SELECT report FROM advice WHERE user_id = ?", userID).Scan(&report)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load advice: %w", err)
	}
	return []byte(report), nil
}

// ClearAdvice forgets the stored report for a user, if there is one.
func (s *Store) ClearAdvice(ctx context.Context, userID int64) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM advice WHERE user_id = ?", userID); err != nil {
		return fmt.Errorf("clear advice: %w", err)
	}
	return nil
}
