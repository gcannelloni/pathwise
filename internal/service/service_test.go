package service_test

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gcannelloni/pathwise"
	"github.com/gcannelloni/pathwise/internal/advisor"
	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/service"
	"github.com/gcannelloni/pathwise/internal/skill"
	"github.com/gcannelloni/pathwise/internal/store"
)

// IDs from the starter skill graph.
const (
	javaScript = 7
	nodeJS     = 33
	nestJS     = 163
	docker     = 13
)

// newService returns a service on a fresh database seeded with the starter
// graph, and the ID of a new user.
func newService(t *testing.T) (*service.Service, int64) {
	t.Helper()
	ctx := t.Context()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	starter, err := skill.Decode(bytes.NewReader(pathwise.SkillsJSON))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SeedSkills(ctx, starter); err != nil {
		t.Fatal(err)
	}
	svc := service.New(st, advisor.Graph{})
	user, err := svc.CreateUser(ctx, " Ada ")
	if err != nil {
		t.Fatal(err)
	}
	if user.Name != "Ada" {
		t.Errorf("CreateUser trimmed name = %q, want Ada", user.Name)
	}
	return svc, user.ID
}

func path(t *testing.T, svc *service.Service, userID int64) string {
	t.Helper()
	o, err := svc.Overview(t.Context(), userID)
	if err != nil {
		t.Fatal(err)
	}
	parts := make([]string, len(o.Steps))
	for i, st := range o.Steps {
		parts[i] = st.Name + ":" + string(st.Status)
	}
	return strings.Join(parts, ",")
}

func TestPathFollowsProfileAndGoal(t *testing.T) {
	ctx := t.Context()
	svc, user := newService(t)

	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	expect := func(want string) {
		t.Helper()
		if got := path(t, svc, user); got != want {
			t.Errorf("path = %q\nwant   %q", got, want)
		}
	}

	must(svc.SetGoal(ctx, user, plan.Stack, "Nest backend", skill.Intermediate, []int{nestJS}))
	expect("JavaScript:todo,Node.js:todo,Nest.js:todo")

	// Knowing the prerequisite already takes it off the path.
	must(svc.SetHolding(ctx, user, service.SkillRef{ID: javaScript}, skill.Advanced, 4))
	expect("Node.js:todo,Nest.js:todo")

	// Finishing a step keeps it on the path and raises the profile.
	_, err := svc.CompleteStep(ctx, user, nodeJS)
	must(err)
	expect("Node.js:done,Nest.js:todo")
	o, err := svc.Overview(ctx, user)
	must(err)
	if next := o.Progress.Next; next == nil || next.SkillID != nestJS {
		t.Errorf("next step = %v, want Nest.js", next)
	}
	if len(o.Gap.Covered) != 2 {
		t.Errorf("covered = %d requirements, want JavaScript and Node.js", len(o.Gap.Covered))
	}

	// Editing the gap by hand: add a skill, remove another.
	must(svc.AddTarget(ctx, user, service.SkillRef{ID: docker}))
	must(svc.Exclude(ctx, user, nestJS))
	expect("Node.js:done,Docker:todo")
	must(svc.Include(ctx, user, nestJS))
	expect("Node.js:done,Docker:todo,Nest.js:todo")

	// A custom skill joins the graph and can be a target.
	must(svc.AddTarget(ctx, user, service.SkillRef{NewName: "Fastify", ParentID: nodeJS}))
	expect("Node.js:done,Docker:todo,Fastify:todo,Nest.js:todo")

	if len(o.History) == 0 {
		t.Error("history is empty, want the path changes recorded")
	}
}

func TestApplyTemplate(t *testing.T) {
	ctx := t.Context()
	svc, user := newService(t)
	if err := svc.ApplyTemplate(ctx, user, "backend-node"); err != nil {
		t.Fatal(err)
	}
	o, err := svc.Overview(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if o.Goal == nil || o.Goal.Kind != plan.Role || len(o.Targets) != 5 {
		t.Errorf("goal = %+v with %d targets, want a role with 5 targets", o.Goal, len(o.Targets))
	}
	if len(o.Steps) <= len(o.Targets) {
		t.Errorf("%d steps for %d targets, want prerequisites added", len(o.Steps), len(o.Targets))
	}
}

func TestInvalidInput(t *testing.T) {
	ctx := t.Context()
	svc, user := newService(t)
	tests := []struct {
		name string
		do   func() error
		want error
	}{
		{"empty user name", func() error { _, err := svc.CreateUser(ctx, "  "); return err }, service.ErrInvalid},
		{"level none", func() error {
			return svc.SetHolding(ctx, user, service.SkillRef{ID: docker}, skill.None, 0)
		}, service.ErrInvalid},
		{"negative years", func() error {
			return svc.SetHolding(ctx, user, service.SkillRef{ID: docker}, skill.Basic, -1)
		}, service.ErrInvalid},
		{"no skill chosen", func() error {
			return svc.SetHolding(ctx, user, service.SkillRef{}, skill.Basic, 0)
		}, service.ErrInvalid},
		{"custom skill name taken", func() error {
			return svc.SetHolding(ctx, user, service.SkillRef{NewName: "docker"}, skill.Basic, 0)
		}, service.ErrInvalid},
		{"unknown user", func() error {
			return svc.SetHolding(ctx, user+1, service.SkillRef{ID: docker}, skill.Basic, 0)
		}, store.ErrNotFound},
		{"bad goal kind", func() error {
			return svc.SetGoal(ctx, user, "dream", "x", skill.Basic, nil)
		}, service.ErrInvalid},
		{"unknown target", func() error {
			return svc.SetGoal(ctx, user, plan.Stack, "x", skill.Basic, []int{99999})
		}, service.ErrInvalid},
		{"target without goal", func() error {
			return svc.AddTarget(ctx, user, service.SkillRef{ID: docker})
		}, service.ErrInvalid},
		{"exclude unknown skill", func() error {
			if err := svc.SetGoal(ctx, user, plan.Stack, "x", skill.Basic, nil); err != nil {
				return err
			}
			return svc.Exclude(ctx, user, 99999)
		}, service.ErrInvalid},
		{"unknown template", func() error { return svc.ApplyTemplate(ctx, user, "nope") }, service.ErrInvalid},
		{"complete missing step", func() error { _, err := svc.CompleteStep(ctx, user, docker); return err }, service.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.do(); !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
		})
	}
}
