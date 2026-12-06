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
	tests := []struct {
		name     string
		overview service.Overview
		// want lists state and badge per box: the five stages, then the advisor.
		want [6][2]string
	}{
		{
			name: "new user",
			want: [6][2]string{{boxNow, ""}, {boxWait, ""}, {boxWait, ""}, {boxWait, ""}, {boxWait, ""}, {boxWait, ""}},
		},
		{
			name:     "profile only",
			overview: service.Overview{Holdings: held},
			want:     [6][2]string{{boxDone, "1"}, {boxNow, ""}, {boxWait, ""}, {boxWait, ""}, {boxWait, ""}, {boxWait, ""}},
		},
		{
			name:     "goal before profile",
			overview: service.Overview{Goal: goal},
			want:     [6][2]string{{boxNow, ""}, {boxDone, "stack"}, {boxWait, "0"}, {boxWait, ""}, {boxWait, ""}, {boxWait, ""}},
		},
		{
			name:     "goal without targets",
			overview: service.Overview{Holdings: held, Goal: goal},
			want:     [6][2]string{{boxDone, "1"}, {boxDone, "stack"}, {boxNow, "0"}, {boxWait, ""}, {boxWait, ""}, {boxWait, ""}},
		},
		{
			name: "path under way, advisor fell back",
			overview: service.Overview{
				Holdings: held, Goal: goal, Targets: []skill.Skill{{ID: 2}},
				Gap:      plan.Gap{Missing: make([]plan.Requirement, 1)},
				Steps:    steps,
				Progress: plan.Summarize(steps),
				Advice:   &advisor.Report{Source: "skill graph", Degraded: "timed out", Suggestions: make([]advisor.Suggestion, 1)},
			},
			want: [6][2]string{{boxDone, "1"}, {boxDone, "stack"}, {boxDone, "1"}, {boxDone, "2"}, {boxNow, "1/2"}, {boxWarn, "1"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flow := newFlow(&tt.overview)
			boxes := append(flow.Stages, flow.Advisor)
			for i, b := range boxes {
				if got := [2]string{b.State, b.Badge}; got != tt.want[i] {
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
