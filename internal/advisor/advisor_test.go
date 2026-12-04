package advisor

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/gcannelloni/pathwise/internal/llm"
	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/skill"
)

// Skill IDs of the test graph.
const (
	js = iota + 1
	node
	ts
	sql
	postgres
	mysql
	rust
)

func testRequest(t *testing.T) Request {
	t.Helper()
	g, err := skill.NewGraph([]skill.Skill{
		{ID: js, Name: "JavaScript"},
		{ID: node, Name: "Node.js", ParentID: js},
		{ID: ts, Name: "TypeScript", ParentID: js},
		{ID: sql, Name: "SQL"},
		{ID: postgres, Name: "PostgreSQL", ParentID: sql},
		{ID: mysql, Name: "MySQL", ParentID: sql},
		{ID: rust, Name: "Rust"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return Request{
		Goal:  plan.Goal{Kind: plan.Stack, Title: "Node backend", Level: skill.Intermediate},
		Graph: g,
		Held: []Held{
			{SkillID: rust, Name: "Rust", Level: skill.Expert, Years: 6},
			{SkillID: mysql, Name: "MySQL", Level: skill.Advanced},
			{SkillID: ts, Name: "TypeScript", Level: skill.Intermediate},
		},
		Steps: []plan.Step{
			{SkillID: js, Name: "JavaScript", To: skill.Basic, Hours: 6, Status: plan.Todo},
			{SkillID: node, Name: "Node.js", To: skill.Intermediate, Hours: 18, Status: plan.Todo},
			{SkillID: postgres, Name: "PostgreSQL", To: skill.Intermediate, Hours: 18, Status: plan.Todo},
		},
	}
}

// scripted is an llm.Client that plays back answers in order.
type scripted struct {
	answers []string
	err     error
	calls   int
	prompt  string
}

func (s *scripted) Name() string { return "scripted" }

func (s *scripted) Complete(ctx context.Context, _, prompt string) (string, error) {
	s.prompt = prompt
	s.calls++
	if s.err != nil {
		return "", s.err
	}
	if s.calls > len(s.answers) {
		<-ctx.Done() // out of answers: hang like a stuck CLI
		return "", ctx.Err()
	}
	return s.answers[s.calls-1], nil
}

const goodAnswer = `{"summary":"Typing carries over.","suggestions":[
	{"skill_id":2,"verdict":"shorten","hours":8,"reason":"You know async from Rust.","focus":"The event loop.","transfers_from":["Rust"]}]}`

func TestLLMAdvise(t *testing.T) {
	tests := []struct {
		name      string
		client    *scripted
		wantCalls int
		wantErr   error
	}{
		{"good answer", &scripted{answers: []string{goodAnswer}}, 1, nil},
		{"bad answer is retried once", &scripted{answers: []string{"I cannot help.", goodAnswer}}, 2, nil},
		{"two bad answers fail", &scripted{answers: []string{"nope", "{}"}}, 2, ErrBadOutput},
		{"unavailable is not retried", &scripted{err: llm.ErrUnavailable}, 1, llm.ErrUnavailable},
		{"a stuck model times out", &scripted{}, 1, context.DeadlineExceeded},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := NewLLM(tt.client, 50*time.Millisecond)
			report, err := a.Advise(t.Context(), testRequest(t))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.client.calls != tt.wantCalls {
				t.Errorf("model was called %d times, want %d", tt.client.calls, tt.wantCalls)
			}
			if err == nil && (report.Source != "scripted" || len(report.Suggestions) != 1 || report.Degraded != "") {
				t.Errorf("report = %+v", report)
			}
		})
	}
}

func TestPromptCarriesTheRequest(t *testing.T) {
	client := &scripted{answers: []string{goodAnswer}}
	if _, err := NewLLM(client, time.Second).Advise(t.Context(), testRequest(t)); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"Rust"`, `"expert"`, `"years_of_experience": 6`, `"skill_id": 2`, `"part_of": "JavaScript"`, "Node backend"} {
		if !strings.Contains(client.prompt, want) {
			t.Errorf("prompt lacks %s:\n%s", want, client.prompt)
		}
	}
}

func TestGraphAdvise(t *testing.T) {
	report, err := Graph{}.Advise(t.Context(), testRequest(t))
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]struct {
		verdict Verdict
		hours   int
	}{
		js:       {Skip, 0},     // TypeScript is built on it, and only basic is needed
		postgres: {Shorten, 12}, // MySQL is a sibling
		// Node.js: TypeScript is a sibling, held at the level that carries over
		node: {Shorten, 12},
	}
	if len(report.Suggestions) != len(want) {
		t.Fatalf("got %d suggestions, want %d: %+v", len(report.Suggestions), len(want), report.Suggestions)
	}
	for _, sg := range report.Suggestions {
		w := want[sg.SkillID]
		if sg.Verdict != w.verdict || sg.Hours != w.hours || sg.Reason == "" {
			t.Errorf("skill %d: got %s %dh %q, want %s %dh with a reason", sg.SkillID, sg.Verdict, sg.Hours, sg.Reason, w.verdict, w.hours)
		}
	}
	if report.Source != GraphSource {
		t.Errorf("Source = %q, want %q", report.Source, GraphSource)
	}
}

func TestFallback(t *testing.T) {
	log := slog.New(slog.DiscardHandler)
	tests := []struct {
		name         string
		client       *scripted
		wantSource   string
		wantDegraded string
	}{
		{"primary answers", &scripted{answers: []string{goodAnswer}}, "scripted", ""},
		{"primary times out", &scripted{}, GraphSource, "took too long"},
		{"primary missing", &scripted{err: llm.ErrUnavailable}, GraphSource, "not available"},
		{"primary talks nonsense", &scripted{answers: []string{"a", "b"}}, GraphSource, "unusable"},
		{"primary breaks", &scripted{err: errors.New("exit status 1")}, GraphSource, "failed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := Fallback{Primary: NewLLM(tt.client, 50*time.Millisecond), Secondary: Graph{}, Log: log}
			report, err := f.Advise(t.Context(), testRequest(t))
			if err != nil {
				t.Fatal(err)
			}
			if report.Source != tt.wantSource || !strings.Contains(report.Degraded, tt.wantDegraded) {
				t.Errorf("Source = %q, Degraded = %q; want %q and %q", report.Source, report.Degraded, tt.wantSource, tt.wantDegraded)
			}
			if (report.Degraded == "") != (tt.wantDegraded == "") {
				t.Errorf("Degraded = %q", report.Degraded)
			}
		})
	}
}
