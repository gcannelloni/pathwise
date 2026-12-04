package advisor

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/gcannelloni/pathwise/internal/plan"
)

// ErrBadOutput means the model answered, but not with usable advice.
var ErrBadOutput = errors.New("unusable advice")

// maxText bounds the free text taken from a model into the UI.
const maxText = 280

// parse turns a model's answer into suggestions for the given steps. The
// answer is untrusted: anything that does not fit the steps is dropped, and
// an answer with nothing usable is an error.
func parse(answer string, steps []plan.Step) (summary string, suggestions []Suggestion, err error) {
	object, err := jsonObject(answer)
	if err != nil {
		return "", nil, err
	}
	var reply struct {
		Summary     string       `json:"summary"`
		Suggestions []Suggestion `json:"suggestions"`
	}
	if err := json.Unmarshal([]byte(object), &reply); err != nil {
		return "", nil, fmt.Errorf("%w: %v", ErrBadOutput, err)
	}

	byID := make(map[int]plan.Step, len(steps))
	for _, st := range steps {
		byID[st.SkillID] = st
	}
	seen := make(map[int]bool)
	for _, sg := range reply.Suggestions {
		st, known := byID[sg.SkillID]
		if !known || seen[sg.SkillID] {
			continue
		}
		if sg, ok := normalize(sg, st); ok {
			seen[sg.SkillID] = true
			suggestions = append(suggestions, sg)
		}
	}
	if len(suggestions) == 0 {
		return "", nil, fmt.Errorf("%w: no suggestion matches a step", ErrBadOutput)
	}
	return clip(reply.Summary), suggestions, nil
}

// normalize checks one suggestion against its step and makes hours agree
// with the verdict. It reports false when the suggestion cannot be used.
func normalize(sg Suggestion, st plan.Step) (Suggestion, bool) {
	sg.Reason, sg.Focus = clip(sg.Reason), clip(sg.Focus)
	for i, name := range sg.From {
		sg.From[i] = clip(name)
	}
	switch sg.Verdict {
	case Keep:
		sg.Hours = st.Hours
	case Skip:
		sg.Hours = 0
	case Shorten:
		if sg.Hours >= st.Hours {
			sg.Verdict, sg.Hours = Keep, st.Hours // not shorter, so not a shortening
		} else if sg.Hours <= 0 {
			return Suggestion{}, false
		}
	default:
		return Suggestion{}, false
	}
	if sg.Verdict != Keep && sg.Reason == "" {
		return Suggestion{}, false // no change without a stated reason
	}
	return sg, true
}

// jsonObject cuts the outermost JSON object out of an answer, tolerating
// code fences or prose around it.
func jsonObject(answer string) (string, error) {
	start := strings.IndexByte(answer, '{')
	end := strings.LastIndexByte(answer, '}')
	if start < 0 || end < start {
		return "", fmt.Errorf("%w: no JSON object in the answer", ErrBadOutput)
	}
	return answer[start : end+1], nil
}

// clip trims text and cuts it to maxText runes.
func clip(s string) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= maxText {
		return s
	}
	return string([]rune(s)[:maxText-1]) + "…"
}
