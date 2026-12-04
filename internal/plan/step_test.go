package plan_test

import (
	"errors"
	"testing"
	"time"

	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/skill"
)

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
