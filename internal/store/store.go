// Package store persists skills, users, goals and learning paths in SQLite.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"time"

	_ "modernc.org/sqlite" // registers the "sqlite" database/sql driver

	"github.com/randomcash/pathwise/internal/plan"
	"github.com/randomcash/pathwise/internal/skill"
)

// ErrNotFound is returned when a requested row does not exist.
var ErrNotFound = errors.New("not found")

// Store is a SQLite-backed repository. It is safe for concurrent use.
type Store struct {
	db *sql.DB
}

// migrations are applied in order; PRAGMA user_version records how many ran.
var migrations = []string{
	`CREATE TABLE skills (
		id        INTEGER PRIMARY KEY,
		name      TEXT NOT NULL UNIQUE COLLATE NOCASE,
		parent_id INTEGER REFERENCES skills(id),
		custom    INTEGER NOT NULL DEFAULT 0
	);
	CREATE TABLE users (
		id         INTEGER PRIMARY KEY,
		name       TEXT NOT NULL,
		created_at INTEGER NOT NULL
	);
	CREATE TABLE holdings (
		user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		skill_id INTEGER NOT NULL REFERENCES skills(id),
		level    INTEGER NOT NULL CHECK (level BETWEEN 1 AND 4),
		years    REAL NOT NULL DEFAULT 0 CHECK (years >= 0),
		PRIMARY KEY (user_id, skill_id)
	);
	CREATE TABLE goals (
		user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
		kind    TEXT NOT NULL,
		title   TEXT NOT NULL,
		level   INTEGER NOT NULL CHECK (level BETWEEN 1 AND 4)
	);
	CREATE TABLE goal_skills (
		user_id  INTEGER NOT NULL REFERENCES goals(user_id) ON DELETE CASCADE,
		skill_id INTEGER NOT NULL REFERENCES skills(id),
		excluded INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (user_id, skill_id, excluded)
	);
	CREATE TABLE steps (
		user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		skill_id   INTEGER NOT NULL REFERENCES skills(id),
		position   INTEGER NOT NULL,
		from_level INTEGER NOT NULL,
		to_level   INTEGER NOT NULL,
		hours      INTEGER NOT NULL,
		status     TEXT NOT NULL,
		note       TEXT NOT NULL DEFAULT '',
		done_at    INTEGER,
		PRIMARY KEY (user_id, skill_id)
	);
	CREATE TABLE events (
		id      INTEGER PRIMARY KEY,
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		at      INTEGER NOT NULL,
		kind    TEXT NOT NULL,
		skill   TEXT NOT NULL,
		detail  TEXT NOT NULL
	);`,
}

// Open opens the database at path, creating and migrating it as needed.
func Open(ctx context.Context, path string) (*Store, error) {
	dsn := "file:" + path + "?" + url.Values{
		"_pragma": {"foreign_keys(1)", "busy_timeout(5000)", "journal_mode(WAL)"},
	}.Encode()
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	s := &Store{db: db}
	if err := s.migrate(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate %s: %w", path, err)
	}
	return s, nil
}

// Close releases the database.
func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate(ctx context.Context) error {
	var version int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	for i := version; i < len(migrations); i++ {
		err := s.inTx(ctx, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, migrations[i]); err != nil {
				return err
			}
			// PRAGMA takes no bound parameters; the value is our own counter.
			_, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", i+1))
			return err
		})
		if err != nil {
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
	}
	return nil
}

// inTx runs fn in a transaction, committing if it returns nil.
func (s *Store) inTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // no-op once committed
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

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
	})
	if err != nil {
		return fmt.Errorf("save path: %w", err)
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

// nullInt maps the zero ID to SQL NULL.
func nullInt(id int) sql.NullInt64 {
	return sql.NullInt64{Int64: int64(id), Valid: id != 0}
}
