package web

import (
	"fmt"
	"slices"

	"github.com/gcannelloni/pathwise/internal/advisor"
	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/service"
	"github.com/gcannelloni/pathwise/internal/store"
)

// Box states shared by the stage strip and the path diagram; they are also
// CSS class names.
const (
	boxDone    = "done"
	boxNow     = "now"  // where the user should act next
	boxWait    = "wait" // nothing to show yet
	boxSkipped = "skipped"
	boxWarn    = "warn" // the advisor answered from its fallback
)

// box is one node of the stage strip at the top of the user page.
type box struct {
	Title  string
	Anchor string // id of the page section the box links to
	Badge  string // the count in the corner; empty for none
	Detail string
	State  string
	Edge   string // label on the arrow to the next box; empty for none
}

// flowView is the stage strip: the five stages in order, and the advisor
// that hangs off the path.
type flowView struct {
	Stages  []box
	Advisor box
}

// newFlow describes how far the user is through the five stages.
func newFlow(o *service.Overview) flowView {
	p := o.Progress
	profile := box{Title: "Profile", Anchor: "profile", Detail: "what you know", State: boxNow}
	if n := len(o.Holdings); n > 0 {
		profile.Badge, profile.State = fmt.Sprint(n), boxDone
	}
	goal := box{Title: "Goal", Anchor: "goal", Detail: "not set", State: boxWait}
	gap := box{Title: "Gap", Anchor: "gap", Detail: "needs a goal", State: boxWait}
	if o.Goal != nil {
		goal.Detail, goal.State = o.Goal.Title, boxDone
		goal.Badge = string(o.Goal.Kind)
		gap.Badge, gap.State = fmt.Sprint(len(o.Gap.Missing)), boxDone
		gap.Detail = fmt.Sprintf("missing · %d covered", len(o.Gap.Covered))
		if len(o.Targets) == 0 {
			gap.Detail, gap.State = "add target skills", boxNow
		}
	} else if profile.State == boxDone {
		goal.State = boxNow
	}
	path := box{Title: "Path", Anchor: "path", Detail: "needs a gap", State: boxWait}
	progress := box{Title: "Progress", Anchor: "path", Detail: "nothing to track", State: boxWait}
	if p.Total > 0 {
		path.Badge, path.State = fmt.Sprint(p.Total), boxDone
		path.Detail = fmt.Sprintf("steps · %d h left", p.HoursLeft)
		progress.Badge = fmt.Sprintf("%d/%d", p.Done+p.Skipped, p.Total)
		progress.Detail, progress.State = "path complete", boxDone
		if p.Next != nil {
			progress.Detail, progress.State = "next: "+p.Next.Name, boxNow
		}
	}

	adv := box{Title: "Advisor", Anchor: "advisor", Detail: "not asked yet", State: boxWait}
	if a := o.Advice; a != nil {
		adv.Badge, adv.State = fmt.Sprint(len(a.Suggestions)), boxDone
		adv.Detail = "advice from " + a.Source
		if a.Degraded != "" {
			adv.Detail, adv.State = "fell back to "+a.Source, boxWarn
		}
	}
	// What turns each stage into the next one.
	profile.Edge, goal.Edge, gap.Edge, path.Edge = "aims at", "compare", "order", "work"
	stages := []box{profile, goal, gap, path, progress}
	// Only the first stage that needs the user is highlighted.
	if first := slices.IndexFunc(stages, func(b box) bool { return b.State == boxNow }); first >= 0 {
		for i := first + 1; i < len(stages); i++ {
			if stages[i].State == boxNow {
				stages[i].State = boxWait
			}
		}
	}
	return flowView{Stages: stages, Advisor: adv}
}

// stepBox is one step of the path drawn as a box.
type stepBox struct {
	plan.Step
	State  string              // done, now, wait or skipped
	Change string              // latest path change that touched the step, if any
	Advice *advisor.Suggestion // open suggestion from the advisor, if any
}

// newPath turns the stored steps into boxes for the path diagram.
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
