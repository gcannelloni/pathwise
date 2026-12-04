package store_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/gcannelloni/pathwise/internal/skill"
	"github.com/gcannelloni/pathwise/internal/store"
)

var seed = []skill.Skill{
	{ID: 2, Name: "Node.js", ParentID: 1}, // child before its parent, as in skills.json
	{ID: 1, Name: "JavaScript"},
	{ID: 3, Name: "Docker"},
}

func open(t *testing.T) *store.Store {
	t.Helper()
	s, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.SeedSkills(t.Context(), seed); err != nil {
		t.Fatalf("SeedSkills: %v", err)
	}
	return s
}

func newUser(ctx context.Context, t *testing.T, s *store.Store) store.User {
	t.Helper()
	u, err := s.CreateUser(ctx, "Ada", time.Unix(1_800_000_000, 0))
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	return u
}

func TestOpenTwiceKeepsData(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "test.db")
	for range 2 {
		s, err := store.Open(ctx, path)
		if err != nil {
			t.Fatalf("Open: %v", err)
		}
		if err := s.SeedSkills(ctx, seed); err != nil {
			t.Fatalf("SeedSkills: %v", err)
		}
		skills, err := s.Skills(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(skills) != len(seed) {
			t.Errorf("got %d skills, want %d: seeding must happen once", len(skills), len(seed))
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSkills(t *testing.T) {
	ctx := t.Context()
	s := open(t)

	rust, err := s.AddSkill(ctx, "Rust", 0)
	if err != nil {
		t.Fatal(err)
	}
	if !rust.Custom || rust.ID == 0 {
		t.Errorf("AddSkill() = %+v, want a custom skill with an ID", rust)
	}
	if _, err := s.AddSkill(ctx, "docker", 0); err == nil {
		t.Error("AddSkill(duplicate name in another case) succeeded")
	}

	skills, err := s.Skills(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := skill.NewGraph(skills); err != nil {
		t.Errorf("stored skills do not form a graph: %v", err)
	}
}

func TestUsers(t *testing.T) {
	ctx := t.Context()
	s := open(t)
	u := newUser(ctx, t, s)

	got, err := s.User(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != u.Name || !got.CreatedAt.Equal(u.CreatedAt) {
		t.Errorf("User() = %+v, want %+v", got, u)
	}
	if _, err := s.User(ctx, u.ID+1); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("User(unknown) error = %v, want ErrNotFound", err)
	}
	users, err := s.Users(ctx)
	if err != nil || len(users) != 1 {
		t.Errorf("Users() = %v, %v; want one user", users, err)
	}
}
