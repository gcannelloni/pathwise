// Package skill models the skill graph: a forest in which every skill has at
// most one parent, such as Nest.js under Node.js under JavaScript.
package skill

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

// Skill is one node of the graph.
type Skill struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	ParentID int    `json:"parent_id"` // 0 for a root; JSON null decodes to 0
	Custom   bool   `json:"custom,omitempty"`
}

// Decode reads a JSON array of skills.
func Decode(r io.Reader) ([]Skill, error) {
	var skills []Skill
	if err := json.NewDecoder(r).Decode(&skills); err != nil {
		return nil, fmt.Errorf("decode skills: %w", err)
	}
	return skills, nil
}

// Graph is an immutable, validated set of skills.
type Graph struct {
	byID     map[int]Skill
	children map[int][]int
	sorted   []Skill
}

// NewGraph validates skills and indexes them. It rejects duplicate or
// non-positive IDs, empty names, unknown parents and parent cycles.
func NewGraph(skills []Skill) (*Graph, error) {
	g := &Graph{
		byID:     make(map[int]Skill, len(skills)),
		children: make(map[int][]int),
		sorted:   slices.Clone(skills),
	}
	for _, s := range skills {
		if s.ID <= 0 {
			return nil, fmt.Errorf("skill %q: id %d is not positive", s.Name, s.ID)
		}
		if strings.TrimSpace(s.Name) == "" {
			return nil, fmt.Errorf("skill %d: empty name", s.ID)
		}
		if _, dup := g.byID[s.ID]; dup {
			return nil, fmt.Errorf("skill %d: duplicate id", s.ID)
		}
		g.byID[s.ID] = s
	}
	for _, s := range skills {
		if s.ParentID == 0 {
			continue
		}
		if _, ok := g.byID[s.ParentID]; !ok {
			return nil, fmt.Errorf("skill %q: unknown parent %d", s.Name, s.ParentID)
		}
		g.children[s.ParentID] = append(g.children[s.ParentID], s.ID)
	}
	for _, s := range skills {
		if err := g.checkCycle(s); err != nil {
			return nil, err
		}
	}
	slices.SortFunc(g.sorted, byName)
	return g, nil
}

func (g *Graph) checkCycle(s Skill) error {
	seen := map[int]bool{s.ID: true}
	for cur := s; cur.ParentID != 0; {
		if seen[cur.ParentID] {
			return fmt.Errorf("skill %q: parent cycle", s.Name)
		}
		seen[cur.ParentID] = true
		cur = g.byID[cur.ParentID]
	}
	return nil
}

func byName(a, b Skill) int {
	return cmp.Or(
		cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)),
		cmp.Compare(a.ID, b.ID),
	)
}

// Len returns the number of skills.
func (g *Graph) Len() int { return len(g.byID) }

// Skill returns the skill with the given ID.
func (g *Graph) Skill(id int) (Skill, bool) {
	s, ok := g.byID[id]
	return s, ok
}

// All returns every skill sorted by name. The caller must not modify it.
func (g *Graph) All() []Skill { return g.sorted }

// Ancestors returns the chain of parents of id, nearest first.
func (g *Graph) Ancestors(id int) []Skill {
	var out []Skill
	for cur := g.byID[id]; cur.ParentID != 0; {
		cur = g.byID[cur.ParentID]
		out = append(out, cur)
	}
	return out
}

// Depth returns how many ancestors id has; a root has depth 0.
func (g *Graph) Depth(id int) int { return len(g.Ancestors(id)) }

// Children returns the direct children of id, sorted by name.
func (g *Graph) Children(id int) []Skill {
	return g.lookup(g.children[id])
}

// Siblings returns the other skills that share a parent with id. Roots have
// no siblings: being top-level says nothing about two skills being related.
func (g *Graph) Siblings(id int) []Skill {
	s, ok := g.byID[id]
	if !ok || s.ParentID == 0 {
		return nil
	}
	ids := slices.DeleteFunc(slices.Clone(g.children[s.ParentID]), func(other int) bool {
		return other == id
	})
	return g.lookup(ids)
}

func (g *Graph) lookup(ids []int) []Skill {
	out := make([]Skill, 0, len(ids))
	for _, id := range ids {
		out = append(out, g.byID[id])
	}
	slices.SortFunc(out, byName)
	return out
}

// ErrNameTaken is returned by CheckNew when the name already exists.
var ErrNameTaken = errors.New("a skill with that name already exists")

// CheckNew reports whether a custom skill with this name and parent could be
// added to the graph.
func (g *Graph) CheckNew(name string, parentID int) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("skill name is empty")
	}
	for _, s := range g.sorted {
		if strings.EqualFold(s.Name, name) {
			return ErrNameTaken
		}
	}
	if parentID != 0 {
		if _, ok := g.byID[parentID]; !ok {
			return fmt.Errorf("unknown parent %d", parentID)
		}
	}
	return nil
}
