package plan_test

import (
	"strings"
	"testing"
	"time"

	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/skill"
)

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
	if note := steps[0].Note; !strings.HasPrefix(note, "Finished at ") || !strings.HasSuffix(note, "the goal now asks for advanced.") {
		t.Errorf("reopened step note = %q, want what was finished and why it is back", note)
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
