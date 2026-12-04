// Package advisor suggests which steps of a learning path can be skipped or
// shortened because of what the learner already knows. An LLM gives the
// advice; a rule over the skill graph stands in when the LLM cannot.
package advisor

import (
	"context"
	"time"

	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/skill"
)

// Verdict is what to do with a step.
type Verdict string

// Verdicts.
const (
	Keep    Verdict = "keep"
	Shorten Verdict = "shorten"
	Skip    Verdict = "skip"
)

// Suggestion is advice about one step. It changes nothing until the user
// applies it.
type Suggestion struct {
	SkillID int      `json:"skill_id"`
	Verdict Verdict  `json:"verdict"`
	Hours   int      `json:"hours"`           // suggested study time; 0 for skip
	Reason  string   `json:"reason"`          // why knowledge carries over
	Focus   string   `json:"focus,omitempty"` // what is new and deserves the time
	From    []string `json:"transfers_from,omitempty"`
}

// Report is the outcome of one request for advice.
type Report struct {
	Source      string       `json:"source"` // who answered: an LLM backend or "skill graph"
	Summary     string       `json:"summary,omitempty"`
	Suggestions []Suggestion `json:"suggestions"`
	// Degraded is set when the first-choice advisor failed and Source is the
	// stand-in. It says, in words fit for the user, what went wrong.
	Degraded string    `json:"degraded,omitempty"`
	At       time.Time `json:"at"`
}

// Held is one skill of the learner's profile.
type Held struct {
	SkillID int
	Name    string
	Level   skill.Level
	Years   float64
}

// Request is what an advisor needs to know.
type Request struct {
	Goal  plan.Goal
	Held  []Held
	Steps []plan.Step // the steps still to do
	Graph *skill.Graph
}

// Advisor reviews the open steps of a path.
type Advisor interface {
	Advise(ctx context.Context, req Request) (Report, error)
}
