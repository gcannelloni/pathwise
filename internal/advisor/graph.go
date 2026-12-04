package advisor

import (
	"context"
	"fmt"
	"time"

	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/skill"
)

// Graph advises from the skill graph alone, with no model: a skill is easier
// when the learner already holds something built on it or next to it. It
// knows far less than an LLM, but it always answers.
type Graph struct {
	Now func() time.Time
}

// GraphSource is the Source of reports made by Graph.
const GraphSource = "skill graph"

// carries is the level from which a held skill is taken to carry over.
const carries = skill.Intermediate

// Advise implements Advisor. It never fails.
func (a Graph) Advise(_ context.Context, req Request) (Report, error) {
	held := make(map[int]Held, len(req.Held))
	for _, h := range req.Held {
		if h.Level >= carries {
			held[h.SkillID] = h
		}
	}
	report := Report{Source: GraphSource, At: a.now()}
	for _, st := range req.Steps {
		if sg, ok := suggest(req.Graph, held, st); ok {
			report.Suggestions = append(report.Suggestions, sg)
		}
	}
	report.Summary = fmt.Sprintf("%d of %d steps overlap with skills you already hold, going by the skill graph.",
		len(report.Suggestions), len(req.Steps))
	return report, nil
}

func (a Graph) now() time.Time {
	if a.Now != nil {
		return a.Now()
	}
	return time.Now()
}

// suggest applies the two graph rules to one step.
func suggest(g *skill.Graph, held map[int]Held, st plan.Step) (Suggestion, bool) {
	// Rule 1: the learner holds something built on this skill, so they have
	// been using it all along.
	for _, child := range g.Children(st.SkillID) {
		h, ok := held[child.ID]
		if !ok {
			continue
		}
		sg := Suggestion{
			SkillID: st.SkillID,
			Reason:  fmt.Sprintf("You hold %s at %s level, and it is built on %s.", h.Name, h.Level, st.Name),
			From:    []string{h.Name},
		}
		if st.To <= plan.PrerequisiteLevel {
			sg.Verdict = Skip
			return sg, true
		}
		sg.Verdict, sg.Hours = Shorten, st.Hours/2
		sg.Focus = "The parts of " + st.Name + " that " + h.Name + " hides from you."
		return sg, sg.Hours > 0
	}
	// Rule 2: the learner holds a sibling, so the shared ground is familiar.
	for _, sibling := range g.Siblings(st.SkillID) {
		h, ok := held[sibling.ID]
		if !ok {
			continue
		}
		parent, _ := g.Skill(sibling.ParentID)
		sg := Suggestion{
			SkillID: st.SkillID,
			Verdict: Shorten,
			Hours:   st.Hours * 2 / 3,
			Reason:  fmt.Sprintf("You hold %s at %s level; both belong to %s and share its ground.", h.Name, h.Level, parent.Name),
			Focus:   "Where " + st.Name + " differs from " + h.Name + ".",
			From:    []string{h.Name},
		}
		return sg, sg.Hours > 0
	}
	return Suggestion{}, false
}
