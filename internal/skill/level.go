package skill

import (
	"fmt"
	"strconv"
	"strings"
)

// Level is how well someone knows a skill. The zero value means not at all.
type Level int

// Levels, in increasing order.
const (
	None Level = iota
	Basic
	Intermediate
	Advanced
	Expert
)

// Levels lists every level a person can hold, lowest first.
var Levels = []Level{Basic, Intermediate, Advanced, Expert}

var levelNames = [...]string{"none", "basic", "intermediate", "advanced", "expert"}

// String returns the lower-case name of the level.
func (l Level) String() string {
	if l < None || l > Expert {
		return "level(" + strconv.Itoa(int(l)) + ")"
	}
	return levelNames[l]
}

// Valid reports whether l is a level a person can hold or aim for.
func (l Level) Valid() bool {
	return l >= Basic && l <= Expert
}

// ParseLevel reads a level from its name ("advanced") or number ("3").
func ParseLevel(s string) (Level, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	for i, name := range levelNames {
		if s == name {
			return Level(i), nil
		}
	}
	if n, err := strconv.Atoi(s); err == nil && n >= int(None) && n <= int(Expert) {
		return Level(n), nil
	}
	return None, fmt.Errorf("unknown level %q", s)
}

// MarshalText encodes the level by name, so JSON carries "advanced" rather
// than 3.
func (l Level) MarshalText() ([]byte, error) {
	if l < None || l > Expert {
		return nil, fmt.Errorf("invalid level %d", int(l))
	}
	return []byte(levelNames[l]), nil
}

// UnmarshalText decodes a level from its name or number.
func (l *Level) UnmarshalText(text []byte) error {
	parsed, err := ParseLevel(string(text))
	if err != nil {
		return err
	}
	*l = parsed
	return nil
}
