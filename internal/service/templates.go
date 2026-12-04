package service

import (
	"strings"

	"github.com/gcannelloni/pathwise/internal/skill"
)

// Template is a predefined role: a title and the skills it usually asks for.
// The skill graph has no roles of its own, so these give a role goal a
// starting set of targets that the user then edits.
type Template struct {
	Key    string
	Title  string
	Skills []string // names as they appear in the skill graph
}

// Templates are the roles offered when setting a goal.
var Templates = []Template{
	{"backend-node", "Backend developer (Node.js)", []string{"TypeScript", "Nest.js", "PostgreSQL", "REST API", "Docker"}},
	{"backend-go", "Backend developer (Go)", []string{"Golang", "PostgreSQL", "REST API", "Docker", "Microservices"}},
	{"frontend-react", "Frontend developer (React)", []string{"TypeScript", "React.js", "Next.js", "Tailwind", "Jest"}},
	{"devops", "DevOps engineer", []string{"Kubernetes", "Terraform", "AWS", "GitHub Actions", "Grafana", "Bash"}},
	{"ai-engineer", "AI engineer", []string{"Python", "AI Engineering", "RAG", "LangChain", "Prompt Engineering", "FastAPI"}},
	{"mobile-flutter", "Mobile developer (Flutter)", []string{"Flutter", "Firebase", "REST API", "Git"}},
}

// targets resolves the template's skill names against the graph, dropping
// any the graph does not know.
func (t Template) targets(g *skill.Graph) []int {
	var ids []int
	for _, name := range t.Skills {
		for _, sk := range g.All() {
			if strings.EqualFold(sk.Name, name) {
				ids = append(ids, sk.ID)
				break
			}
		}
	}
	return ids
}
