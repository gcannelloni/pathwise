package service_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/gcannelloni/pathwise/internal/advisor"
	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/service"
	"github.com/gcannelloni/pathwise/internal/skill"
)

// More IDs from the starter skill graph.
const (
	sqlSkill   = 92
	postgreSQL = 14
	mySQL      = 5
)

func TestAdviceIsASuggestionUntilApplied(t *testing.T) {
	ctx := t.Context()
	svc, user := newService(t) // advised by advisor.Graph

	if _, err := svc.Advise(ctx, user); !errors.Is(err, service.ErrInvalid) {
		t.Fatalf("Advise with no open steps: error = %v, want ErrInvalid", err)
	}
	if err := svc.ApplySuggestion(ctx, user, postgreSQL); !errors.Is(err, service.ErrInvalid) {
		t.Fatalf("ApplySuggestion before asking: error = %v, want ErrInvalid", err)
	}

	// MySQL is held; PostgreSQL is its sibling under SQL.
	if err := svc.SetHolding(ctx, user, service.SkillRef{ID: mySQL}, skill.Advanced, 3); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetGoal(ctx, user, plan.Stack, "Postgres", skill.Intermediate, []int{postgreSQL}); err != nil {
		t.Fatal(err)
	}
	before := path(t, svc, user)

	report, err := svc.Advise(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if report.Source != advisor.GraphSource || len(report.Suggestions) != 2 {
		t.Fatalf("report = %+v, want two suggestions from the skill graph", report)
	}
	if after := path(t, svc, user); after != before {
		t.Errorf("asking for advice changed the path: %q → %q", before, after)
	}

	o, err := svc.Overview(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if sg := o.Suggestion(sqlSkill); sg == nil || sg.Verdict != advisor.Skip {
		t.Errorf("suggestion for SQL = %+v, want skip: MySQL is built on it", sg)
	}
	if sg := o.Suggestion(postgreSQL); sg == nil || sg.Verdict != advisor.Shorten || sg.Hours != 12 {
		t.Errorf("suggestion for PostgreSQL = %+v, want shorten to 12 h", sg)
	}

	// Applying carries the advice out and uses the suggestion up.
	if err := svc.ApplySuggestion(ctx, user, sqlSkill); err != nil {
		t.Fatal(err)
	}
	if err := svc.ApplySuggestion(ctx, user, postgreSQL); err != nil {
		t.Fatal(err)
	}
	o, err = svc.Overview(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := path(t, svc, user), "SQL:skipped,PostgreSQL:todo"; got != want {
		t.Errorf("path = %q, want %q", got, want)
	}
	if st := o.Steps[1]; st.Hours != 12 || !strings.Contains(st.Note, "MySQL") {
		t.Errorf("PostgreSQL step = %+v, want 12 h with the advisor's reason as note", st)
	}
	if o.Suggestion(sqlSkill) != nil || o.Suggestion(postgreSQL) != nil {
		t.Error("applied suggestions are still offered")
	}
	if err := svc.ApplySuggestion(ctx, user, postgreSQL); !errors.Is(err, service.ErrInvalid) {
		t.Errorf("applying twice: error = %v, want ErrInvalid", err)
	}
	if kind := o.History[0].Kind; kind != "shortened" {
		t.Errorf("newest history entry = %q, want shortened", kind)
	}

	// A skipped step can come back at full length.
	if err := svc.RestoreStep(ctx, user, sqlSkill); err != nil {
		t.Fatal(err)
	}
	if got, want := path(t, svc, user), "SQL:todo,PostgreSQL:todo"; got != want {
		t.Errorf("path after restore = %q, want %q", got, want)
	}
}
