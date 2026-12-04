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
