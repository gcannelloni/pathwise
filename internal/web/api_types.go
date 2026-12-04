package web

import (
	"time"

	"github.com/gcannelloni/pathwise/internal/advisor"

	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/service"
	"github.com/gcannelloni/pathwise/internal/skill"
)

// The types below are the wire format of the JSON API. They are kept apart
// from the domain types so that either can change without the other.

type userJSON struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type holdingJSON struct {
	SkillID int         `json:"skill_id"`
	Name    string      `json:"name"`
	Level   skill.Level `json:"level"`
	Years   float64     `json:"years"`
}

type goalJSON struct {
	Kind     plan.GoalKind `json:"kind"`
	Title    string        `json:"title"`
	Level    skill.Level   `json:"level"`
	Targets  []int         `json:"targets"`
	Excluded []int         `json:"excluded"`
}

type requirementJSON struct {
	SkillID        int         `json:"skill_id"`
	Name           string      `json:"name"`
	Have           skill.Level `json:"have"`
	Need           skill.Level `json:"need"`
	Target         bool        `json:"target"`
	PrerequisiteOf []string    `json:"prerequisite_of,omitempty"`
}

type gapJSON struct {
	Missing  []requirementJSON `json:"missing"`
	Covered  []requirementJSON `json:"covered"`
	Excluded []skill.Skill     `json:"excluded"`
}

type stepJSON struct {
	SkillID int         `json:"skill_id"`
	Name    string      `json:"name"`
	From    skill.Level `json:"from"`
	To      skill.Level `json:"to"`
	Hours   int         `json:"hours"`
	Status  plan.Status `json:"status"`
	Note    string      `json:"note,omitempty"`
	DoneAt  *time.Time  `json:"done_at,omitempty"`
}

type pathJSON struct {
	Steps       []stepJSON `json:"steps"`
	Done        int        `json:"done"`
	Skipped     int        `json:"skipped"`
	Total       int        `json:"total"`
	Percent     int        `json:"percent"`
	HoursLeft   int        `json:"hours_left"`
	NextSkillID *int       `json:"next_skill_id"` // null when nothing is left to do
}

type eventJSON struct {
	At     time.Time `json:"at"`
	Kind   string    `json:"kind"`
	Skill  string    `json:"skill"`
	Detail string    `json:"detail"`
}

type overviewJSON struct {
	User    userJSON      `json:"user"`
	Profile []holdingJSON `json:"profile"`
	Goal    *goalJSON     `json:"goal"` // null until a goal is set
	Gap     gapJSON       `json:"gap"`
	Path    pathJSON      `json:"path"`
	History []eventJSON   `json:"history"`
	// Advice is null until the advisor has been asked.
	Advice *advisor.Report `json:"advice"`
}

func newRequirementsJSON(reqs []plan.Requirement) []requirementJSON {
	out := make([]requirementJSON, len(reqs))
	for i, r := range reqs {
		out[i] = requirementJSON{
			SkillID: r.Skill.ID, Name: r.Skill.Name,
			Have: r.Have, Need: r.Need, Target: r.Target, PrerequisiteOf: r.For,
		}
	}
	return out
}

// orEmpty makes a nil slice encode as [] rather than null.
func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func newOverviewJSON(o *service.Overview) overviewJSON {
	out := overviewJSON{
		User:    userJSON{ID: o.User.ID, Name: o.User.Name},
		Profile: make([]holdingJSON, len(o.Holdings)),
		Gap: gapJSON{
			Missing:  newRequirementsJSON(o.Gap.Missing),
			Covered:  newRequirementsJSON(o.Gap.Covered),
			Excluded: orEmpty(o.Gap.Excluded),
		},
		Path: pathJSON{
			Steps:     make([]stepJSON, len(o.Steps)),
			Done:      o.Progress.Done,
			Skipped:   o.Progress.Skipped,
			Total:     o.Progress.Total,
			Percent:   o.Progress.Percent(),
			HoursLeft: o.Progress.HoursLeft,
		},
		History: make([]eventJSON, len(o.History)),
		Advice:  o.Advice,
	}
	for i, h := range o.Holdings {
		out.Profile[i] = holdingJSON{SkillID: h.Skill.ID, Name: h.Skill.Name, Level: h.Level, Years: h.Years}
	}
	if g := o.Goal; g != nil {
		out.Goal = &goalJSON{
			Kind: g.Kind, Title: g.Title, Level: g.Level,
			Targets: orEmpty(g.Targets), Excluded: orEmpty(g.Excluded),
		}
	}
	for i, st := range o.Steps {
		js := stepJSON{
			SkillID: st.SkillID, Name: st.Name, From: st.From, To: st.To,
			Hours: st.Hours, Status: st.Status, Note: st.Note,
		}
		if !st.DoneAt.IsZero() {
			js.DoneAt = &st.DoneAt
		}
		out.Path.Steps[i] = js
	}
	if next := o.Progress.Next; next != nil {
		out.Path.NextSkillID = &next.SkillID
	}
	for i, e := range o.History {
		out.History[i] = eventJSON{At: e.At, Kind: e.Kind, Skill: e.Skill, Detail: e.Detail}
	}
	return out
}
