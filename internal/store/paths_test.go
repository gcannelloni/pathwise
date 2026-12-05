package store_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/skill"
	"github.com/gcannelloni/pathwise/internal/store"
)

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

func TestCompleteStepIsAllOrNothing(t *testing.T) {
	ctx := t.Context()
	s := open(t)
	u := newUser(ctx, t, s)
	at := time.Unix(1_800_000_100, 0)
	if err := s.SetHolding(ctx, u.ID, plan.Holding{SkillID: 1, Level: skill.Basic, Years: 2}); err != nil {
		t.Fatal(err)
	}
	done := plan.Step{SkillID: 1, Name: "JavaScript", From: skill.Basic, To: skill.Advanced, Hours: 32, Status: plan.Done, DoneAt: at}
	event := store.Event{At: at, Kind: "completed", Skill: "JavaScript", Detail: "reached advanced"}

	// A path that cannot be stored (unknown skill 99) must not raise the
	// level either.
	broken := []plan.Step{done, {SkillID: 99, Name: "Ghost", Status: plan.Todo}}
	if err := s.CompleteStep(ctx, u.ID, 1, skill.Advanced, broken, []store.Event{event}); err == nil {
		t.Fatal("CompleteStep with an unknown skill succeeded")
	}
	want := []plan.Holding{{SkillID: 1, Level: skill.Basic, Years: 2}}
	if got, _ := s.Holdings(ctx, u.ID); !reflect.DeepEqual(got, want) {
		t.Errorf("after a failed completion Holdings() = %+v, want %+v", got, want)
	}
	if history, _ := s.Events(ctx, u.ID, 10); len(history) != 0 {
		t.Errorf("after a failed completion history has %d entries, want 0", len(history))
	}

	// A good one stores everything, keeps the years and never lowers a level.
	if err := s.CompleteStep(ctx, u.ID, 1, skill.Advanced, []plan.Step{done}, []store.Event{event}); err != nil {
		t.Fatal(err)
	}
	if err := s.CompleteStep(ctx, u.ID, 1, skill.Basic, []plan.Step{done}, nil); err != nil {
		t.Fatal(err)
	}
	want[0].Level = skill.Advanced
	if got, _ := s.Holdings(ctx, u.ID); !reflect.DeepEqual(got, want) {
		t.Errorf("Holdings() = %+v, want %+v", got, want)
	}
	if steps, _ := s.Steps(ctx, u.ID); len(steps) != 1 || steps[0].Status != plan.Done {
		t.Errorf("Steps() = %+v, want the one finished step", steps)
	}
}
