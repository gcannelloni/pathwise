// Package pathwise holds the data files shipped inside the binary.
package pathwise

import _ "embed"

// SkillsJSON is the starter skill graph: a flat list of skills, each with an
// optional parent. It seeds the database on first start.
//
//go:embed skills.json
var SkillsJSON []byte
