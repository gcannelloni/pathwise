package plan

import "github.com/gcannelloni/pathwise/internal/skill"

// Holding is one skill in a user's profile.
type Holding struct {
	SkillID int
	Level   skill.Level
	Years   float64 // experience with the skill; 0 when not given
}

// Levels indexes holdings by skill, the form Analyze works on.
func Levels(holdings []Holding) map[int]skill.Level {
	levels := make(map[int]skill.Level, len(holdings))
	for _, h := range holdings {
		levels[h.SkillID] = h.Level
	}
	return levels
}
