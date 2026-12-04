package plan_test

import (
	"strings"
	"testing"

	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/skill"
)

func reqNames(reqs []plan.Requirement) string {
	out := make([]string, len(reqs))
	for i, r := range reqs {
		out[i] = r.Skill.Name
	}
	return strings.Join(out, ",")
}

func TestAnalyze(t *testing.T) {
	g := testGraph(t)
	tests := []struct {
		name         string
		held         map[int]skill.Level
		goal         plan.Goal
		wantMissing  string
		wantCovered  string
		wantExcluded int
	}{
		{
			name:        "targets pull in their ancestors, prerequisites first",
			goal:        plan.Goal{Level: skill.Intermediate, Targets: []int{nest, postgres}},
			wantMissing: "JavaScript,SQL,Node.js,PostgreSQL,Nest.js",
		},
		{
			name:        "held skills at the needed level are covered",
			held:        map[int]skill.Level{sql: skill.Advanced, js: skill.Basic, docker: skill.Expert},
			goal:        plan.Goal{Level: skill.Intermediate, Targets: []int{nest, postgres, docker}},
			wantMissing: "Node.js,PostgreSQL,Nest.js",
			wantCovered: "Docker,JavaScript,SQL",
		},
		{
			name:        "a target held below the goal level is still missing",
			held:        map[int]skill.Level{docker: skill.Basic},
			goal:        plan.Goal{Level: skill.Advanced, Targets: []int{docker}},
			wantMissing: "Docker",
		},
		{
			name:         "excluded skills leave the gap",
			goal:         plan.Goal{Level: skill.Basic, Targets: []int{nest}, Excluded: []int{js, docker}},
			wantMissing:  "Node.js,Nest.js",
			wantExcluded: 1, // Docker was never required, so it is not listed
		},
		{
			name: "unknown targets are ignored",
			goal: plan.Goal{Level: skill.Basic, Targets: []int{999}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gap := plan.Analyze(g, tt.held, tt.goal)
			if got := reqNames(gap.Missing); got != tt.wantMissing {
				t.Errorf("Missing = %q, want %q", got, tt.wantMissing)
			}
			if got := reqNames(gap.Covered); got != tt.wantCovered {
				t.Errorf("Covered = %q, want %q", got, tt.wantCovered)
			}
			if got := len(gap.Excluded); got != tt.wantExcluded {
				t.Errorf("len(Excluded) = %d, want %d", got, tt.wantExcluded)
			}
		})
	}
}

func TestAnalyzeRequirementDetails(t *testing.T) {
	g := testGraph(t)
	gap := plan.Analyze(g, nil, plan.Goal{Level: skill.Advanced, Targets: []int{nest, ts, js}})

	byName := make(map[string]plan.Requirement)
	for _, r := range gap.Missing {
		byName[r.Skill.Name] = r
	}
	if r := byName["JavaScript"]; !r.Target || r.Need != skill.Advanced {
		t.Errorf("JavaScript is a target and a prerequisite: got Target=%v Need=%v, want true advanced", r.Target, r.Need)
	}
	if got := strings.Join(byName["JavaScript"].For, ","); got != "Nest.js,TypeScript" {
		t.Errorf("JavaScript.For = %q, want Nest.js,TypeScript", got)
	}
	if r := byName["Node.js"]; r.Target || r.Need != plan.PrerequisiteLevel {
		t.Errorf("Node.js: got Target=%v Need=%v, want false %v", r.Target, r.Need, plan.PrerequisiteLevel)
	}
}
