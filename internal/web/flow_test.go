package web

import (
	"testing"
	"time"

	"github.com/gcannelloni/pathwise/internal/advisor"
	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/service"
	"github.com/gcannelloni/pathwise/internal/skill"
	"github.com/gcannelloni/pathwise/internal/store"
)

func TestNewFlow(t *testing.T) {
	steps := []plan.Step{
		{SkillID: 1, Name: "SQL", Status: plan.Done},
		{SkillID: 2, Name: "PostgreSQL", Status: plan.Todo, Hours: 18},
	}
	goal := &plan.Goal{Kind: plan.Stack, Title: "Postgres"}
	held := []service.HeldSkill{{Skill: skill.Skill{ID: 5, Name: "MySQL"}}}
	underWay := service.Overview{
		Holdings: held, Goal: goal, Targets: []skill.Skill{{ID: 2}},
		Gap:      plan.Gap{Missing: make([]plan.Requirement, 1)},
		Steps:    steps,
		Progress: plan.Summarize(steps),
	}
	tests := []struct {
		name     string
		overview service.Overview
		// want lists state and detail of the five stages, in order.
		want [5][2]string
	}{
		{"new user", service.Overview{}, [5][2]string{
			{boxNow, "add what you know"}, {boxWait, "not set"}, {boxWait, "needs a goal"},
			{boxWait, "no steps yet"}, {boxWait, "nothing to track"}}},
		{"profile only", service.Overview{Holdings: held}, [5][2]string{
			{boxDone, "1 skill"}, {boxNow, "not set"}, {boxWait, "needs a goal"},
			{boxWait, "no steps yet"}, {boxWait, "nothing to track"}}},
		{"goal before profile", service.Overview{Goal: goal}, [5][2]string{
			{boxNow, "add what you know"}, {boxDone, "Postgres"}, {boxWait, "add target skills"},
			{boxWait, "no steps yet"}, {boxWait, "nothing to track"}}},
		{"goal without targets", service.Overview{Holdings: held, Goal: goal}, [5][2]string{
			{boxDone, "1 skill"}, {boxDone, "Postgres"}, {boxNow, "add target skills"},
			{boxWait, "no steps yet"}, {boxWait, "nothing to track"}}},
		{"path under way", underWay, [5][2]string{
			{boxDone, "1 skill"}, {boxDone, "Postgres"}, {boxDone, "1 missing · 0 covered"},
			{boxDone, "2 steps · 18 h left"}, {boxNow, "1 of 2 · next: PostgreSQL"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i, b := range newFlow(&tt.overview) {
				if got := [2]string{b.State, b.Detail}; got != tt.want[i] {
					t.Errorf("%s = %v, want %v", b.Title, got, tt.want[i])
				}
			}
		})
	}
}

func TestNewPath(t *testing.T) {
	day := time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)
	steps := []plan.Step{
		{SkillID: 1, Name: "SQL", Status: plan.Done},
		{SkillID: 2, Name: "Docker", Status: plan.Skipped},
		{SkillID: 3, Name: "PostgreSQL", Status: plan.Todo},
		{SkillID: 4, Name: "Helm", Status: plan.Todo},
		{SkillID: 5, Name: "Redis", Status: plan.Todo},
	}
	o := &service.Overview{
		Steps:    steps,
		Progress: plan.Summarize(steps),
		Advice:   &advisor.Report{Suggestions: []advisor.Suggestion{{SkillID: 3, Verdict: advisor.Shorten}}},
		History: []store.Event{ // newest first
			{At: day.Add(2 * time.Hour), Kind: "reopened", Skill: "Redis"},
			{At: day.Add(time.Hour), Kind: "added", Skill: "Helm"},
			{At: day, Kind: "added", Skill: "Redis"},
			{At: day, Kind: "added", Skill: "PostgreSQL"},
		},
	}
	want := []struct {
		state, change string
		advice        bool
	}{
		{boxDone, "", false},
		{boxSkipped, "", false},
		{boxNow, "", true}, // part of the original path: not flagged
		{boxWait, "added", false},
		{boxWait, "reopened", false},
	}
	got := newPath(o)
	if len(got) != len(want) {
		t.Fatalf("got %d boxes, want %d", len(got), len(want))
	}
	for i, w := range want {
		b := got[i]
		if b.State != w.state || b.Change != w.change || (b.Advice != nil) != w.advice {
			t.Errorf("%s: state %q change %q advice %t, want %q %q %t",
				b.Name, b.State, b.Change, b.Advice != nil, w.state, w.change, w.advice)
		}
	}
}
