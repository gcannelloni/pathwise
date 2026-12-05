package skill

// areas are the starter-graph skills that name a field of work or a platform
// rather than something to learn first. The graph is a taxonomy: "Kubernetes
// under DevOps" files Kubernetes in a field, while "Nest.js under Node.js"
// says Nest.js is built on Node.js. Only the second kind of parent is a
// prerequisite, and nothing in the data tells them apart, so the fields are
// listed here by hand.
var areas = map[string]bool{
	"AI":                       true,
	"Android":                  true, // parent of Kotlin, which does not need it
	"API":                      true,
	"Data Analytics":           true,
	"Design":                   true,
	"DevOps":                   true,
	"Microsoft Power Platform": true,
	"Mobile":                   true,
	"MS 365":                   true,
	"NoSQL":                    true,
	"Project Management":       true,
	"QA":                       true,
}

// IsArea reports whether the skill is a field of work rather than a
// prerequisite of its children. Skills added by users never are: whoever
// names a parent for a new skill means "built on".
func (s Skill) IsArea() bool {
	return !s.Custom && areas[s.Name]
}

// Prerequisites returns the ancestors of id that must be learned before it,
// nearest first: every ancestor that is not an area.
func (g *Graph) Prerequisites(id int) []Skill {
	var out []Skill
	for _, ancestor := range g.Ancestors(id) {
		if !ancestor.IsArea() {
			out = append(out, ancestor)
		}
	}
	return out
}
