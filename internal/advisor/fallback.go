package advisor

import (
	"context"
	"errors"
	"log/slog"

	"github.com/gcannelloni/pathwise/internal/llm"
)

// Fallback asks Primary and, if that fails, answers from Secondary and says
// so in the report. The user always gets advice, and always learns where it
// came from.
type Fallback struct {
	Primary   Advisor
	Secondary Advisor
	Log       *slog.Logger
}

// Advise implements Advisor.
func (f Fallback) Advise(ctx context.Context, req Request) (Report, error) {
	report, err := f.Primary.Advise(ctx, req)
	if err == nil {
		return report, nil
	}
	if ctx.Err() != nil {
		return Report{}, ctx.Err() // the caller went away; nobody is waiting
	}
	f.Log.Warn("advisor failed, falling back", "err", err)

	report, fallbackErr := f.Secondary.Advise(ctx, req)
	if fallbackErr != nil {
		return Report{}, errors.Join(err, fallbackErr)
	}
	report.Degraded = explain(err)
	return report, nil
}

// explain words a failure for the user without leaking command output.
func explain(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "The AI advisor took too long to answer."
	case errors.Is(err, llm.ErrUnavailable):
		return "The AI advisor is not available on this machine."
	case errors.Is(err, ErrBadOutput):
		return "The AI advisor answered with something unusable."
	default:
		return "The AI advisor failed."
	}
}
