package plan_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/randomcash/pathwise/internal/plan"
	"github.com/randomcash/pathwise/internal/skill"
)

// Skill IDs of the test graph.
const (
	js = iota + 1
	node
	ts
	nest
	sql
	postgres
	docker
)

func testGraph(t *testing.T) *skill.Graph {
	t.Helper()
	g, err := skill.NewGraph([]skill.Skill{
		{ID: js, Name: "JavaScript"},
		{ID: node, Name: "Node.js", ParentID: js},
		{ID: ts, Name: "TypeScript", ParentID: js},
		{ID: nest, Name: "Nest.js", ParentID: node},
		{ID: sql, Name: "SQL"},
		{ID: postgres, Name: "PostgreSQL", ParentID: sql},
		{ID: docker, Name: "Docker"},
	})
	if err != nil {
		t.Fatalf("NewGraph: %v", err)
	}
	return g
}

func reqNames(reqs []plan.Requirement) string {
	out := make([]string, len(reqs))
	for i, r := range reqs {
		out[i] = r.Skill.Name
	}
	return strings.Join(out, ",")
}

func stepNames(steps []plan.Step) string {
	out := make([]string, len(steps))
	for i, st := range steps {
		out[i] = st.Name + ":" + string(st.Status)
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

func TestEstimateHours(t *testing.T) {
	tests := []struct {
		from, to skill.Level
		want     int
	}{
		{skill.None, skill.Basic, 6},
		{skill.None, skill.Intermediate, 18},
		{skill.Basic, skill.Expert, 62},
		{skill.Advanced, skill.Advanced, 0},
		{skill.Expert, skill.Basic, 0},
	}
	for _, tt := range tests {
		if got := plan.EstimateHours(tt.from, tt.to); got != tt.want {
			t.Errorf("EstimateHours(%v, %v) = %d, want %d", tt.from, tt.to, got, tt.want)
		}
	}
}

func TestReconcileFollowsTheGap(t *testing.T) {
	g := testGraph(t)
	held := map[int]skill.Level{}
	goal := plan.Goal{Level: skill.Intermediate, Targets: []int{nest}}
	day := time.Date(2026, 12, 4, 9, 0, 0, 0, time.UTC)

	steps, changes := plan.Reconcile(nil, plan.Analyze(g, held, goal))
	if got, want := stepNames(steps), "JavaScript:todo,Node.js:todo,Nest.js:todo"; got != want {
		t.Fatalf("first path = %q, want %q", got, want)
	}
	if len(changes) != 3 {
		t.Fatalf("first path: %d changes, want 3 additions", len(changes))
	}

	// Finish JavaScript: the profile now holds it, so it leaves the gap, but
	// the finished step stays on the path.
	steps, done, err := plan.Complete(steps, js, day)
	if err != nil {
		t.Fatal(err)
	}
	held[js] = done.To
	steps, changes = plan.Reconcile(steps, plan.Analyze(g, held, goal))
	if got, want := stepNames(steps), "JavaScript:done,Node.js:todo,Nest.js:todo"; got != want {
		t.Errorf("after completing = %q, want %q", got, want)
	}
	if len(changes) != 0 {
		t.Errorf("completing a step reported changes: %v", changes)
	}

	// Shorten Node.js, then change the goal: PostgreSQL in, Nest.js out.
	steps, err = plan.Shorten(steps, node, 2, "known from Deno")
	if err != nil {
		t.Fatal(err)
	}
	goal.Targets = []int{node, postgres}
	steps, changes = plan.Reconcile(steps, plan.Analyze(g, held, goal))
	if got, want := stepNames(steps), "JavaScript:done,SQL:todo,Node.js:todo,PostgreSQL:todo"; got != want {
		t.Errorf("after goal change = %q, want %q", got, want)
	}
	var kinds []string
	for _, c := range changes {
		kinds = append(kinds, string(c.Kind)+" "+c.Skill)
	}
	want := "removed Nest.js,added SQL,retargeted Node.js,added PostgreSQL"
	if got := strings.Join(kinds, ","); got != want {
		t.Errorf("changes = %q, want %q", got, want)
	}

	// Raising the goal reopens a finished step.
	goal.Targets = []int{js}
	goal.Level = skill.Advanced
	steps, changes = plan.Reconcile(steps, plan.Analyze(g, held, goal))
	if got, want := stepNames(steps), "JavaScript:todo"; got != want {
		t.Errorf("after raising the goal = %q, want %q", got, want)
	}
	if last := changes[len(changes)-1]; last.Kind != plan.Reopened {
		t.Errorf("last change = %v, want a reopened JavaScript", last)
	}
}

func TestReconcileKeepsAdjustedSteps(t *testing.T) {
	g := testGraph(t)
	goal := plan.Goal{Level: skill.Intermediate, Targets: []int{nest}}
	gap := plan.Analyze(g, nil, goal)
	steps, _ := plan.Reconcile(nil, gap)

	steps, err := plan.Shorten(steps, node, 3, "event loop only")
	if err != nil {
		t.Fatal(err)
	}
	steps, err = plan.Skip(steps, js, "known through TypeScript")
	if err != nil {
		t.Fatal(err)
	}

	steps, changes := plan.Reconcile(steps, gap)
	if len(changes) != 0 {
		t.Errorf("unchanged gap reported changes: %v", changes)
	}
	if steps[0].Status != plan.Skipped || steps[1].Hours != 3 || steps[1].Note != "event loop only" {
		t.Errorf("adjustments lost: %+v", steps[:2])
	}

	steps, err = plan.Restore(steps, js)
	if err != nil {
		t.Fatal(err)
	}
	if steps[0].Status != plan.Todo || steps[0].Note != "" {
		t.Errorf("restored step = %+v, want a plain todo", steps[0])
	}
}

func TestStepTransitionsRejectWrongState(t *testing.T) {
	steps := []plan.Step{
		{SkillID: 1, Name: "A", Hours: 10, Status: plan.Todo},
		{SkillID: 2, Name: "B", Hours: 10, Status: plan.Done},
	}
	if _, _, err := plan.Complete(steps, 2, time.Now()); !errors.Is(err, plan.ErrNoOpenStep) {
		t.Errorf("Complete(done step) error = %v, want ErrNoOpenStep", err)
	}
	if _, err := plan.Skip(steps, 9, ""); !errors.Is(err, plan.ErrNoOpenStep) {
		t.Errorf("Skip(unknown step) error = %v, want ErrNoOpenStep", err)
	}
	if _, err := plan.Restore(steps, 1); !errors.Is(err, plan.ErrNoOpenStep) {
		t.Errorf("Restore(todo step) error = %v, want ErrNoOpenStep", err)
	}
	for _, hours := range []int{0, 10, 11} {
		if _, err := plan.Shorten(steps, 1, hours, ""); err == nil {
			t.Errorf("Shorten(to %dh) succeeded, want an error", hours)
		}
	}
	if steps[0].Status != plan.Todo || steps[0].Hours != 10 {
		t.Errorf("failed transitions modified the input: %+v", steps[0])
	}
}

func TestSummarize(t *testing.T) {
	steps := []plan.Step{
		{Name: "A", Hours: 6, Status: plan.Done},
		{Name: "B", Hours: 6, Status: plan.Skipped},
		{Name: "C", Hours: 12, Status: plan.Todo},
		{Name: "D", Hours: 20, Status: plan.Todo},
	}
	p := plan.Summarize(steps)
	if p.Done != 1 || p.Skipped != 1 || p.Total != 4 || p.HoursLeft != 32 {
		t.Errorf("Summarize() = %+v", p)
	}
	if p.Next == nil || p.Next.Name != "C" {
		t.Errorf("Next = %v, want step C", p.Next)
	}
	if p.Percent() != 50 || p.Finished() {
		t.Errorf("Percent() = %d, Finished() = %v; want 50, false", p.Percent(), p.Finished())
	}

	empty := plan.Summarize(nil)
	if empty.Percent() != 0 || empty.Finished() {
		t.Errorf("empty path: Percent() = %d, Finished() = %v; want 0, false", empty.Percent(), empty.Finished())
	}
}
