package store_test

import (
	"reflect"
	"testing"

	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/skill"
)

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
