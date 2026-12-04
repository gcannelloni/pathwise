package store_test

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/randomcash/pathwise/internal/plan"
	"github.com/randomcash/pathwise/internal/skill"
	"github.com/randomcash/pathwise/internal/store"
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

func TestHoldings(t *testing.T) {
	ctx := t.Context()
	s := open(t)
	u := newUser(ctx, t, s)

	steps := []struct {
		name string
		do   func() error
		want []plan.Holding
	}{
		{"add", func() error {
			return s.SetHolding(ctx, u.ID, plan.Holding{SkillID: 1, Level: skill.Basic, Years: 2})
		}, []plan.Holding{{SkillID: 1, Level: skill.Basic, Years: 2}}},
		{"raise keeps years", func() error {
			return s.RaiseHolding(ctx, u.ID, 1, skill.Advanced)
		}, []plan.Holding{{SkillID: 1, Level: skill.Advanced, Years: 2}}},
		{"raise never lowers", func() error {
			return s.RaiseHolding(ctx, u.ID, 1, skill.Basic)
		}, []plan.Holding{{SkillID: 1, Level: skill.Advanced, Years: 2}}},
		{"update", func() error {
			return s.SetHolding(ctx, u.ID, plan.Holding{SkillID: 1, Level: skill.Expert, Years: 5})
		}, []plan.Holding{{SkillID: 1, Level: skill.Expert, Years: 5}}},
		{"delete", func() error { return s.DeleteHolding(ctx, u.ID, 1) }, nil},
		{"delete again", func() error { return s.DeleteHolding(ctx, u.ID, 1) }, nil},
	}
	for _, st := range steps {
		if err := st.do(); err != nil {
			t.Fatalf("%s: %v", st.name, err)
		}
		got, err := s.Holdings(ctx, u.ID)
		if err != nil {
			t.Fatalf("%s: Holdings: %v", st.name, err)
		}
		if !reflect.DeepEqual(got, st.want) {
			t.Errorf("%s: Holdings() = %+v, want %+v", st.name, got, st.want)
		}
	}

	if err := s.SetHolding(ctx, u.ID, plan.Holding{SkillID: 1, Level: skill.None}); err == nil {
		t.Error("SetHolding(level none) succeeded, want a constraint error")
	}
	if err := s.SetHolding(ctx, u.ID, plan.Holding{SkillID: 99, Level: skill.Basic}); err == nil {
		t.Error("SetHolding(unknown skill) succeeded, want a foreign key error")
	}
}

func TestGoal(t *testing.T) {
	ctx := t.Context()
	s := open(t)
	u := newUser(ctx, t, s)

	if _, ok, err := s.Goal(ctx, u.ID); ok || err != nil {
		t.Fatalf("Goal() before saving = %v, %v; want false, nil", ok, err)
	}

	want := plan.Goal{Kind: plan.Stack, Title: "Node backend", Level: skill.Intermediate, Targets: []int{2, 3}, Excluded: []int{1}}
	if err := s.SaveGoal(ctx, u.ID, want); err != nil {
		t.Fatal(err)
	}
	got, ok, err := s.Goal(ctx, u.ID)
	if err != nil || !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("Goal() = %+v, %v, %v; want %+v", got, ok, err, want)
	}

	want = plan.Goal{Kind: plan.Role, Title: "DevOps", Level: skill.Advanced, Targets: []int{3}}
	if err := s.SaveGoal(ctx, u.ID, want); err != nil {
		t.Fatal(err)
	}
	got, _, err = s.Goal(ctx, u.ID)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Goal() after replacing = %+v, %v; want %+v", got, err, want)
	}
}

func TestPath(t *testing.T) {
	ctx := t.Context()
	s := open(t)
	u := newUser(ctx, t, s)
	at := time.Unix(1_800_000_100, 0)

	want := []plan.Step{
		{SkillID: 1, Name: "JavaScript", From: skill.None, To: skill.Basic, Hours: 6, Status: plan.Done, DoneAt: at},
		{SkillID: 2, Name: "Node.js", From: skill.None, To: skill.Intermediate, Hours: 9, Status: plan.Todo, Note: "event loop only"},
	}
	events := []store.Event{
		{At: at, Kind: "added", Skill: "JavaScript", Detail: "none → basic"},
		{At: at, Kind: "completed", Skill: "JavaScript", Detail: "reached basic"},
	}
	if err := s.SavePath(ctx, u.ID, want, events); err != nil {
		t.Fatal(err)
	}

	got, err := s.Steps(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Steps() = %+v\nwant      %+v", got, want)
	}

	// Saving again replaces the steps and extends the history.
	if err := s.SavePath(ctx, u.ID, want[1:], events[:1]); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Steps(ctx, u.ID); len(got) != 1 {
		t.Errorf("after replacing: %d steps, want 1", len(got))
	}
	history, err := s.Events(ctx, u.ID, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 || history[0].Kind != "added" || history[1].Kind != "completed" {
		t.Errorf("Events(limit 2) = %+v, want the two newest, newest first", history)
	}
}
