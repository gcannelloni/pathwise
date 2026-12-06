package web

import (
	"fmt"
	"slices"

	"github.com/gcannelloni/pathwise/internal/advisor"
	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/service"
	"github.com/gcannelloni/pathwise/internal/store"
)

// Box states shared by the stage strip and the path; they are also CSS class
// names.
const (
	boxDone    = "done"
	boxNow     = "now"  // where the user should act next
	boxWait    = "wait" // nothing to show yet
	boxSkipped = "skipped"
)

// stage is one box of the strip at the top of the user page.
type stage struct {
	Title  string
	Anchor string // id of the page section the box links to
	Detail string // one line saying where the stage stands
	State  string
}

// count renders n with its noun: "1 skill", "4 skills".
func count(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// newFlow describes how far the user is through the five stages.
func newFlow(o *service.Overview) []stage {
	p := o.Progress
	profile := stage{Title: "Profile", Anchor: "profile", Detail: "add what you know", State: boxNow}
	if n := len(o.Holdings); n > 0 {
		profile.Detail, profile.State = count(n, "skill"), boxDone
	}
	goal := stage{Title: "Goal", Anchor: "goal", Detail: "not set", State: boxWait}
	gap := stage{Title: "Gap", Anchor: "gap", Detail: "needs a goal", State: boxWait}
	switch {
	case o.Goal == nil:
		if profile.State == boxDone {
			goal.State = boxNow
		}
	case len(o.Targets) == 0:
		goal.Detail, goal.State = o.Goal.Title, boxDone
		gap.Detail, gap.State = "add target skills", boxNow
	default:
		goal.Detail, goal.State = o.Goal.Title, boxDone
		gap.State = boxDone
		gap.Detail = fmt.Sprintf("%d missing · %d covered", len(o.Gap.Missing), len(o.Gap.Covered))
	}
	path := stage{Title: "Path", Anchor: "path", Detail: "no steps yet", State: boxWait}
	progress := stage{Title: "Progress", Anchor: "path", Detail: "nothing to track", State: boxWait}
	if p.Total > 0 {
		path.State = boxDone
		path.Detail = fmt.Sprintf("%s · %d h left", count(p.Total, "step"), p.HoursLeft)
		progress.Detail, progress.State = "path complete", boxDone
		if p.Next != nil {
			progress.State = boxNow
			progress.Detail = fmt.Sprintf("%d of %d · next: %s", p.Done+p.Skipped, p.Total, p.Next.Name)
		}
	}
	stages := []stage{profile, goal, gap, path, progress}
	// Only the first stage that needs the user is highlighted.
	if first := slices.IndexFunc(stages, func(b stage) bool { return b.State == boxNow }); first >= 0 {
		for i := first + 1; i < len(stages); i++ {
			if stages[i].State == boxNow {
				stages[i].State = boxWait
			}
		}
	}
	return stages
}

// stepBox is one step of the path as the page draws it.
type stepBox struct {
	plan.Step
	State  string              // done, now, wait or skipped
	Change string              // latest path change that touched the step, if any
	Advice *advisor.Suggestion // open suggestion from the advisor, if any
}

// newPath turns the stored steps into boxes for the path.
func newPath(o *service.Overview) []stepBox {
	changes := recentChanges(o.History)
	boxes := make([]stepBox, len(o.Steps))
	for i, st := range o.Steps {
		b := stepBox{Step: st, State: boxWait}
		switch {
		case st.Status == plan.Done:
			b.State = boxDone
		case st.Status == plan.Skipped:
			b.State = boxSkipped
		case o.Progress.Next != nil && o.Progress.Next.SkillID == st.SkillID:
			b.State = boxNow
		}
		if st.Status == plan.Todo {
			b.Advice = o.Suggestion(st.SkillID)
			b.Change = changes[st.Name]
		}
		boxes[i] = b
	}
	return boxes
}

// recentChanges maps a skill name to the latest change a new profile or goal
// made to its step. History is newest first. Steps added by the oldest event
// on record are the original path, so they are not flagged.
func recentChanges(history []store.Event) map[string]string {
	changes := make(map[string]string, len(history))
	if len(history) == 0 {
		return changes
	}
	oldest := history[len(history)-1].At
	seen := make(map[string]bool, len(history))
	for _, e := range history {
		if seen[e.Skill] {
			continue
		}
		seen[e.Skill] = true
		switch plan.ChangeKind(e.Kind) {
		case plan.Retargeted, plan.Reopened:
			changes[e.Skill] = e.Kind
		case plan.Added:
			if e.At.After(oldest) {
				changes[e.Skill] = e.Kind
			}
		}
	}
	return changes
}
