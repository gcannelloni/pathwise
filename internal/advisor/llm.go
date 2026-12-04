package advisor

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gcannelloni/pathwise/internal/llm"
)

// LLM asks a language model for advice.
type LLM struct {
	Client  llm.Client
	Timeout time.Duration // for the whole request, retry included
	Now     func() time.Time
}

// NewLLM returns an advisor backed by client.
func NewLLM(client llm.Client, timeout time.Duration) *LLM {
	return &LLM{Client: client, Timeout: timeout, Now: time.Now}
}

// Advise implements Advisor. A model that answers with something unusable
// gets one more try; a model that cannot be reached or runs out of time does
// not, because trying again would only make the user wait longer.
func (a *LLM) Advise(ctx context.Context, req Request) (Report, error) {
	prompt, err := buildPrompt(req)
	if err != nil {
		return Report{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, a.Timeout)
	defer cancel()

	const attempts = 2
	for attempt := 1; ; attempt++ {
		report, err := a.ask(ctx, prompt, req)
		if err == nil {
			return report, nil
		}
		if attempt == attempts || !errors.Is(err, ErrBadOutput) {
			return Report{}, fmt.Errorf("%s advisor: %w", a.Client.Name(), err)
		}
	}
}

func (a *LLM) ask(ctx context.Context, prompt string, req Request) (Report, error) {
	answer, err := a.Client.Complete(ctx, systemPrompt, prompt)
	if err != nil {
		return Report{}, err
	}
	summary, suggestions, err := parse(answer, req.Steps)
	if err != nil {
		return Report{}, err
	}
	return Report{Source: a.Client.Name(), Summary: summary, Suggestions: suggestions, At: a.Now()}, nil
}
