package plan

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/randomcash/pathwise/internal/skill"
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

// ChangeKind classifies how a path changed.
type ChangeKind string

// Kinds of path change.
const (
	Added      ChangeKind = "added"
	Removed    ChangeKind = "removed"
	Retargeted ChangeKind = "retargeted"
	Reopened   ChangeKind = "reopened"
)

// Change records one difference between a path and the one that replaced it.
type Change struct {
	Kind   ChangeKind
	Skill  string
	Detail string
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

// Reconcile brings a path in line with a freshly computed gap and reports
// what changed. Progress survives: finished steps stay first, in the order
// they were finished, and open steps keep their status, hours and note as
// long as their levels still match. Open steps follow the order of the gap.
func Reconcile(current []Step, gap Gap) ([]Step, []Change) {
	missing := make(map[int]Requirement, len(gap.Missing))
	for _, r := range gap.Missing {
		missing[r.Skill.ID] = r
	}

	var (
		finished []Step
		changes  []Change
		open     = make(map[int]Step)
		reopened = make(map[int]bool)
	)
	for _, st := range current {
		_, needed := missing[st.SkillID]
		switch {
		case st.Status == Done && needed:
			reopened[st.SkillID] = true
		case st.Status == Done:
			finished = append(finished, st)
		case needed:
			open[st.SkillID] = st
		default:
			changes = append(changes, Change{Removed, st.Name, "no longer part of the gap"})
		}
	}
	slices.SortStableFunc(finished, func(a, b Step) int { return a.DoneAt.Compare(b.DoneAt) })

	steps := finished
	for _, r := range gap.Missing {
		st, exists := open[r.Skill.ID]
		switch {
		case !exists:
			st = newStep(r)
			kind, detail := Added, fmt.Sprintf("%s → %s", r.Have, r.Need)
			if reopened[r.Skill.ID] {
				kind, detail = Reopened, fmt.Sprintf("now needs %s, held at %s", r.Need, r.Have)
			}
			changes = append(changes, Change{kind, st.Name, detail})
		case st.From != r.Have || st.To != r.Need:
			changes = append(changes, Change{Retargeted, st.Name,
				fmt.Sprintf("%s → %s became %s → %s", st.From, st.To, r.Have, r.Need)})
			st = newStep(r)
		}
		steps = append(steps, st)
	}
	return steps, changes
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

// Progress summarises a path.
type Progress struct {
	Done      int
	Skipped   int
	Total     int
	HoursLeft int
	Next      *Step // first step still to do; nil when the path is finished
}

// Percent is the share of steps that no longer need work, from 0 to 100.
func (p Progress) Percent() int {
	if p.Total == 0 {
		return 0
	}
	return (p.Done + p.Skipped) * 100 / p.Total
}

// Finished reports whether a non-empty path has no step left to do.
func (p Progress) Finished() bool {
	return p.Total > 0 && p.Next == nil
}

// Summarize counts progress and finds the next step.
func Summarize(steps []Step) Progress {
	p := Progress{Total: len(steps)}
	for i, st := range steps {
		switch st.Status {
		case Done:
			p.Done++
		case Skipped:
			p.Skipped++
		default:
			p.HoursLeft += st.Hours
			if p.Next == nil {
				p.Next = &steps[i]
			}
		}
	}
	return p
}
