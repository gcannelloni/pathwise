// Package plan holds the pure planning logic: what a goal requires, which of
// that is missing, and how a learning path follows the gap as it changes.
// Nothing here touches storage, HTTP or an LLM.
package plan

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/gcannelloni/pathwise/internal/skill"
)

// GoalKind says what the user is aiming for.
type GoalKind string

// The goal kinds named in the challenge brief.
const (
	Role    GoalKind = "role"
	Project GoalKind = "project"
	Stack   GoalKind = "stack"
)

// GoalKinds lists every valid kind.
var GoalKinds = []GoalKind{Role, Project, Stack}

// ParseGoalKind validates a goal kind read from user input.
func ParseGoalKind(s string) (GoalKind, error) {
	k := GoalKind(strings.ToLower(strings.TrimSpace(s)))
	if !slices.Contains(GoalKinds, k) {
		return "", fmt.Errorf("unknown goal kind %q", s)
	}
	return k, nil
}

// Goal is what a user wants to reach: target skills at a level. Excluded
// lists skills the user removed from the gap by hand.
type Goal struct {
	Kind     GoalKind
	Title    string
	Level    skill.Level
	Targets  []int
	Excluded []int
}

// Requirement is one skill the goal asks for, compared with what is held.
type Requirement struct {
	Skill  skill.Skill
	Have   skill.Level
	Need   skill.Level
	Target bool     // named by the goal itself rather than implied by the graph
	For    []string // target skills this one is a prerequisite of
}

// Gap is the outcome of comparing a profile with a goal.
type Gap struct {
	Missing  []Requirement // in learning order: prerequisites first
	Covered  []Requirement // required and already held at the needed level
	Excluded []skill.Skill // required, but removed by the user
}

// PrerequisiteLevel is the level needed in the prerequisites of a target skill:
// enough of the parent to start on the child.
const PrerequisiteLevel = skill.Basic

// Analyze compares held skill levels with the goal. Every target is required
// at the goal level and every prerequisite of a target at PrerequisiteLevel.
// Targets unknown to the graph are ignored.
func Analyze(g *skill.Graph, held map[int]skill.Level, goal Goal) Gap {
	required := make(map[int]*Requirement)
	require := func(s skill.Skill, need skill.Level) *Requirement {
		r, ok := required[s.ID]
		if !ok {
			r = &Requirement{Skill: s, Have: held[s.ID]}
			required[s.ID] = r
		}
		r.Need = max(r.Need, need)
		return r
	}
	for _, id := range goal.Targets {
		target, ok := g.Skill(id)
		if !ok {
			continue
		}
		require(target, goal.Level).Target = true
		for _, ancestor := range g.Prerequisites(id) {
			r := require(ancestor, PrerequisiteLevel)
			if !slices.Contains(r.For, target.Name) {
				r.For = append(r.For, target.Name)
			}
		}
	}

	var gap Gap
	for id, r := range required {
		slices.Sort(r.For)
		switch {
		case slices.Contains(goal.Excluded, id):
			gap.Excluded = append(gap.Excluded, r.Skill)
		case r.Have >= r.Need:
			gap.Covered = append(gap.Covered, *r)
		default:
			gap.Missing = append(gap.Missing, *r)
		}
	}

	// Depth first keeps every prerequisite ahead of what builds on it; the
	// name makes the order stable across map iteration.
	learningOrder := func(a, b Requirement) int {
		return cmp.Or(
			cmp.Compare(g.Depth(a.Skill.ID), g.Depth(b.Skill.ID)),
			cmp.Compare(strings.ToLower(a.Skill.Name), strings.ToLower(b.Skill.Name)),
		)
	}
	slices.SortFunc(gap.Missing, learningOrder)
	slices.SortFunc(gap.Covered, learningOrder)
	slices.SortFunc(gap.Excluded, func(a, b skill.Skill) int {
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return gap
}
