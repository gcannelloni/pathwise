package plan

import (
	"fmt"
	"slices"
)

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

// Reconcile brings a path in line with a freshly computed gap and reports
// what changed. Progress survives: finished steps stay first, in the order
// they were finished, and open steps keep their status, hours and note as
// long as their levels still match. Open steps follow the order of the gap.
// A finished step that the gap asks for again is reopened, with a note that
// says what had been finished and why that is no longer enough.
func Reconcile(current []Step, gap Gap) ([]Step, []Change) {
	missing := make(map[int]Requirement, len(gap.Missing))
	for _, r := range gap.Missing {
		missing[r.Skill.ID] = r
	}

	var (
		finished []Step
		changes  []Change
		open     = make(map[int]Step)
		reopened = make(map[int]Step)
	)
	for _, st := range current {
		_, needed := missing[st.SkillID]
		switch {
		case st.Status == Done && needed:
			reopened[st.SkillID] = st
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
			if was, ok := reopened[r.Skill.ID]; ok {
				kind, detail = Reopened, fmt.Sprintf("now needs %s, held at %s", r.Need, r.Have)
				st.Note = reopenNote(was, r)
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

// reopenNote says what a reopened step had already achieved and why it is
// back: the goal moved past it, or the profile dropped below it.
func reopenNote(was Step, r Requirement) string {
	finished := fmt.Sprintf("Finished at %s on %s", was.To, was.DoneAt.Format("2 Jan"))
	if r.Have < was.To {
		return fmt.Sprintf("%s, but the profile now says %s.", finished, r.Have)
	}
	return fmt.Sprintf("%s; the goal now asks for %s.", finished, r.Need)
}
