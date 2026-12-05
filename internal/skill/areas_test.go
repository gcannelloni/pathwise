package skill_test

import (
	"bytes"
	"testing"

	"github.com/gcannelloni/pathwise"
	"github.com/gcannelloni/pathwise/internal/skill"
)

func starterGraph(t *testing.T, extra ...skill.Skill) *skill.Graph {
	t.Helper()
	skills, err := skill.Decode(bytes.NewReader(pathwise.SkillsJSON))
	if err != nil {
		t.Fatal(err)
	}
	g, err := skill.NewGraph(append(skills, extra...))
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestPrerequisitesLeaveOutAreas(t *testing.T) {
	const (
		nestJS     = 163
		kubernetes = 88
		kotlin     = 124
		powerBI    = 130
		azureDevOp = 1491
		restAPI    = 377
		devOps     = 177
	)
	g := starterGraph(t,
		skill.Skill{ID: 9001, Name: "Helm", ParentID: kubernetes, Custom: true},
		skill.Skill{ID: 9002, Name: "Platform team", ParentID: devOps, Custom: true},
	)
	tests := []struct {
		name string
		id   int
		want string
	}{
		{"built on its ancestors", nestJS, "Node.js,JavaScript"},
		{"filed under a field", kubernetes, ""},
		{"platform parent", kotlin, ""},
		{"two fields deep", powerBI, ""},
		{"field above a real parent", azureDevOp, "Azure"},
		{"API is a field", restAPI, ""},
		{"custom skill under a real parent", 9001, "Kubernetes"},
		{"custom skill under a field", 9002, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := names(g.Prerequisites(tt.id)); got != tt.want {
				t.Errorf("Prerequisites() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestEveryAreaIsInTheStarterGraph(t *testing.T) {
	g := starterGraph(t)
	found := 0
	for _, s := range g.All() {
		if s.IsArea() {
			found++
			if len(g.Children(s.ID)) == 0 {
				t.Errorf("%s is listed as an area but has no children", s.Name)
			}
		}
	}
	if found != skill.AreaCount() {
		t.Errorf("%d areas found in the starter graph, %d listed: a name is misspelt", found, skill.AreaCount())
	}

	custom := skill.Skill{ID: 1, Name: "DevOps", Custom: true}
	if custom.IsArea() {
		t.Error("a custom skill named like an area is treated as one")
	}
}
