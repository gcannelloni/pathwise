package plan

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/gcannelloni/pathwise/internal/skill"
)

// Status is where a step stands.
type Status string

// Step statuses.
const (
	Todo    Status = "todo"
	Done    Status = "done"
	Skipped Status = "skipped" // the user accepted that it need not be studied
)

// Step is one unit of the learning path: take one skill from a level to
// another.
type Step struct {
	SkillID int
	Name    string
	From    skill.Level
	To      skill.Level
	Hours   int
	Status  Status
	Note    string    // why the step was shortened or skipped, if it was
	DoneAt  time.Time // zero unless Status is Done
}

// hoursToReach is the study time to reach each level from the one below it.
var hoursToReach = [...]int{
	skill.Basic:        6,
	skill.Intermediate: 12,
	skill.Advanced:     20,
	skill.Expert:       30,
}

// EstimateHours is the default study time to move from one level to another.
func EstimateHours(from, to skill.Level) int {
	hours := 0
	for l := from + 1; l <= to && int(l) < len(hoursToReach); l++ {
		hours += hoursToReach[l]
	}
	return hours
}

func newStep(r Requirement) Step {
	return Step{
		SkillID: r.Skill.ID,
		Name:    r.Skill.Name,
		From:    r.Have,
		To:      r.Need,
		Hours:   EstimateHours(r.Have, r.Need),
		Status:  Todo,
	}
}

// ErrNoOpenStep is returned when a step is missing or not waiting to be done.
var ErrNoOpenStep = errors.New("no open step for that skill")

// find returns the index of the step for skillID if it has the given status.
func find(steps []Step, skillID int, status Status) (int, error) {
	i := slices.IndexFunc(steps, func(st Step) bool { return st.SkillID == skillID })
	if i < 0 || steps[i].Status != status {
		return 0, ErrNoOpenStep
	}
	return i, nil
}

// Complete marks the step for skillID as done at the given time and returns
// the updated path and the finished step. The input is not modified.
func Complete(steps []Step, skillID int, at time.Time) ([]Step, Step, error) {
	i, err := find(steps, skillID, Todo)
	if err != nil {
		return nil, Step{}, err
	}
	out := slices.Clone(steps)
	out[i].Status = Done
	out[i].DoneAt = at
	return out, out[i], nil
}

// Skip marks the open step for skillID as not needing study.
func Skip(steps []Step, skillID int, note string) ([]Step, error) {
	i, err := find(steps, skillID, Todo)
	if err != nil {
		return nil, err
	}
	out := slices.Clone(steps)
	out[i].Status = Skipped
	out[i].Note = note
	return out, nil
}

// Shorten lowers the hours of the open step for skillID. Hours outside
// (0, current) are rejected: that would not be a shortening.
func Shorten(steps []Step, skillID, hours int, note string) ([]Step, error) {
	i, err := find(steps, skillID, Todo)
	if err != nil {
		return nil, err
	}
	if hours <= 0 || hours >= steps[i].Hours {
		return nil, fmt.Errorf("cannot shorten %s from %dh to %dh", steps[i].Name, steps[i].Hours, hours)
	}
	out := slices.Clone(steps)
	out[i].Hours = hours
	out[i].Note = note
	return out, nil
}

// Restore puts a skipped step back on the path at its default length.
func Restore(steps []Step, skillID int) ([]Step, error) {
	i, err := find(steps, skillID, Skipped)
	if err != nil {
		return nil, err
	}
	out := slices.Clone(steps)
	out[i].Status = Todo
	out[i].Note = ""
	out[i].Hours = EstimateHours(out[i].From, out[i].To)
	return out, nil
}
