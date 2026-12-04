package skill_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gcannelloni/pathwise"
	"github.com/gcannelloni/pathwise/internal/skill"
)

func names(skills []skill.Skill) string {
	out := make([]string, len(skills))
	for i, s := range skills {
		out[i] = s.Name
	}
	return strings.Join(out, ",")
}

func testGraph(t *testing.T) *skill.Graph {
	t.Helper()
	g, err := skill.NewGraph([]skill.Skill{
		{ID: 1, Name: "JavaScript"},
		{ID: 2, Name: "Node.js", ParentID: 1},
		{ID: 3, Name: "TypeScript", ParentID: 1},
		{ID: 4, Name: "Nest.js", ParentID: 2},
		{ID: 5, Name: "Express.js", ParentID: 2},
		{ID: 6, Name: "Docker"},
	})
	if err != nil {
		t.Fatalf("NewGraph: %v", err)
	}
	return g
}

func TestStarterGraphIsValid(t *testing.T) {
	skills, err := skill.Decode(bytes.NewReader(pathwise.SkillsJSON))
	if err != nil {
		t.Fatal(err)
	}
	g, err := skill.NewGraph(skills)
	if err != nil {
		t.Fatal(err)
	}
	if g.Len() != 100 {
		t.Errorf("Len() = %d, want 100", g.Len())
	}
}

func TestNewGraphRejects(t *testing.T) {
	tests := []struct {
		name   string
		skills []skill.Skill
		want   string
	}{
		{"duplicate id", []skill.Skill{{ID: 1, Name: "A"}, {ID: 1, Name: "B"}}, "duplicate id"},
		{"zero id", []skill.Skill{{ID: 0, Name: "A"}}, "not positive"},
		{"empty name", []skill.Skill{{ID: 1, Name: " "}}, "empty name"},
		{"unknown parent", []skill.Skill{{ID: 1, Name: "A", ParentID: 9}}, "unknown parent"},
		{"cycle", []skill.Skill{{ID: 1, Name: "A", ParentID: 2}, {ID: 2, Name: "B", ParentID: 1}}, "cycle"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := skill.NewGraph(tt.skills)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("NewGraph() error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestGraphRelations(t *testing.T) {
	g := testGraph(t)
	tests := []struct {
		name string
		got  []skill.Skill
		want string
	}{
		{"ancestors nearest first", g.Ancestors(4), "Node.js,JavaScript"},
		{"ancestors of root", g.Ancestors(1), ""},
		{"children by name", g.Children(1), "Node.js,TypeScript"},
		{"siblings", g.Siblings(4), "Express.js"},
		{"roots have no siblings", g.Siblings(6), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := names(tt.got); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
	if d := g.Depth(4); d != 2 {
		t.Errorf("Depth(Nest.js) = %d, want 2", d)
	}
}

func TestCheckNew(t *testing.T) {
	g := testGraph(t)
	tests := []struct {
		name    string
		skill   string
		parent  int
		wantErr bool
	}{
		{"new root", "Rust", 0, false},
		{"new child", "Fastify", 2, false},
		{"name taken, other case", "docker", 0, true},
		{"empty", "  ", 0, true},
		{"unknown parent", "Rust", 42, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := g.CheckNew(tt.skill, tt.parent); (err != nil) != tt.wantErr {
				t.Errorf("CheckNew() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestParseLevel(t *testing.T) {
	tests := []struct {
		in      string
		want    skill.Level
		wantErr bool
	}{
		{"advanced", skill.Advanced, false},
		{" Expert ", skill.Expert, false},
		{"2", skill.Intermediate, false},
		{"0", skill.None, false},
		{"7", skill.None, true},
		{"guru", skill.None, true},
	}
	for _, tt := range tests {
		got, err := skill.ParseLevel(tt.in)
		if got != tt.want || (err != nil) != tt.wantErr {
			t.Errorf("ParseLevel(%q) = %v, %v; want %v, wantErr %v", tt.in, got, err, tt.want, tt.wantErr)
		}
	}
}
