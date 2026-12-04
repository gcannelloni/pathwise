package advisor

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/gcannelloni/pathwise/internal/plan"
)

func TestParse(t *testing.T) {
	steps := []plan.Step{
		{SkillID: 1, Name: "A", Hours: 10},
		{SkillID: 2, Name: "B", Hours: 20},
	}
	tests := []struct {
		name    string
		answer  string
		want    string // "id:verdict:hours" joined by spaces
		wantErr bool
	}{
		{
			name:   "plain object",
			answer: `{"suggestions":[{"skill_id":1,"verdict":"skip","hours":3,"reason":"r"},{"skill_id":2,"verdict":"shorten","hours":5,"reason":"r"}]}`,
			want:   "1:skip:0 2:shorten:5",
		},
		{
			name:   "code fence and prose around it",
			answer: "Here you go:\n```json\n{\"suggestions\":[{\"skill_id\":2,\"verdict\":\"keep\",\"hours\":1}]}\n```\nGood luck!",
			want:   "2:keep:20",
		},
		{
			name:   "shorten that is not shorter becomes keep",
			answer: `{"suggestions":[{"skill_id":1,"verdict":"shorten","hours":10,"reason":"r"}]}`,
			want:   "1:keep:10",
		},
		{
			name: "unusable entries are dropped, usable ones kept",
			answer: `{"suggestions":[
				{"skill_id":99,"verdict":"skip","reason":"unknown step"},
				{"skill_id":1,"verdict":"delete","reason":"unknown verdict"},
				{"skill_id":1,"verdict":"skip"},
				{"skill_id":1,"verdict":"shorten","hours":-4,"reason":"negative"},
				{"skill_id":2,"verdict":"skip","reason":"fine"},
				{"skill_id":2,"verdict":"keep","reason":"duplicate"}]}`,
			want: "2:skip:0",
		},
		{name: "no object", answer: "Sorry, I cannot do that.", wantErr: true},
		{name: "broken json", answer: `{"suggestions":[{"skill_id":`, wantErr: true},
		{name: "wrong types", answer: `{"suggestions":"all good"}`, wantErr: true},
		{name: "nothing usable", answer: `{"suggestions":[{"skill_id":7,"verdict":"skip","reason":"r"}]}`, wantErr: true},
		{name: "empty", answer: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, got, err := parse(tt.answer, steps)
			if tt.wantErr {
				if !errors.Is(err, ErrBadOutput) {
					t.Fatalf("error = %v, want ErrBadOutput", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			parts := make([]string, len(got))
			for i, sg := range got {
				parts[i] = fmt.Sprintf("%d:%s:%d", sg.SkillID, sg.Verdict, sg.Hours)
			}
			if s := strings.Join(parts, " "); s != tt.want {
				t.Errorf("got %q, want %q", s, tt.want)
			}
		})
	}
}

func TestParseClipsLongText(t *testing.T) {
	long := strings.Repeat("é", 1000)
	answer := `{"summary":"` + long + `","suggestions":[{"skill_id":1,"verdict":"skip","reason":"` + long + `"}]}`
	summary, got, err := parse(answer, []plan.Step{{SkillID: 1, Hours: 5}})
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{summary, got[0].Reason} {
		if n := len([]rune(text)); n != maxText {
			t.Errorf("text has %d runes, want it clipped to %d", n, maxText)
		}
	}
}
