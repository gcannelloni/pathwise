package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// User is someone with a profile.
type User struct {
	ID        int64
	Name      string
	CreatedAt time.Time
}

// CreateUser stores a new user.
func (s *Store) CreateUser(ctx context.Context, name string, at time.Time) (User, error) {
	res, err := s.db.ExecContext(ctx, "INSERT INTO users (name, created_at) VALUES (?, ?)", name, at.Unix())
	if err != nil {
		return User{}, fmt.Errorf("create user: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return User{}, fmt.Errorf("create user: %w", err)
	}
	return User{ID: id, Name: name, CreatedAt: at}, nil
}

// Users lists all users, oldest first.
func (s *Store) Users(ctx context.Context) ([]User, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, name, created_at FROM users ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()
	var out []User
	for rows.Next() {
		var (
			u       User
			created int64
		)
		if err := rows.Scan(&u.ID, &u.Name, &created); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		u.CreatedAt = time.Unix(created, 0)
		out = append(out, u)
	}
	return out, rows.Err()
}

// User returns one user, or ErrNotFound.
func (s *Store) User(ctx context.Context, id int64) (User, error) {
	u := User{ID: id}
	var created int64
	err := s.db.QueryRowContext(ctx, "SELECT name, created_at FROM users WHERE id = ?", id).Scan(&u.Name, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, fmt.Errorf("user %d: %w", id, ErrNotFound)
	}
	if err != nil {
		return User{}, fmt.Errorf("user %d: %w", id, err)
	}
	u.CreatedAt = time.Unix(created, 0)
	return u, nil
}
