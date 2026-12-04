package plan_test

import (
	"strings"
	"testing"

	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/skill"
)

// Skill IDs of the test graph.
const (
	js = iota + 1
	node
	ts
	nest
	sql
	postgres
	docker
)

func testGraph(t *testing.T) *skill.Graph {
	t.Helper()
	g, err := skill.NewGraph([]skill.Skill{
		{ID: js, Name: "JavaScript"},
		{ID: node, Name: "Node.js", ParentID: js},
		{ID: ts, Name: "TypeScript", ParentID: js},
		{ID: nest, Name: "Nest.js", ParentID: node},
		{ID: sql, Name: "SQL"},
		{ID: postgres, Name: "PostgreSQL", ParentID: sql},
		{ID: docker, Name: "Docker"},
	})
	if err != nil {
		t.Fatalf("NewGraph: %v", err)
	}
	return g
}

func stepNames(steps []plan.Step) string {
	out := make([]string, len(steps))
	for i, st := range steps {
		out[i] = st.Name + ":" + string(st.Status)
	}
	return strings.Join(out, ",")
}
