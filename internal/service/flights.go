package service

import (
	"context"
	"sync"

	"github.com/gcannelloni/pathwise/internal/advisor"
)

// flights lets concurrent requests for one user's advice share a single call
// to the advisor. A second click on the button, or a second tab, waits for
// the answer already on its way instead of starting another model run. The
// zero value is ready to use.
type flights struct {
	mu    sync.Mutex
	calls map[int64]*flight
}

type flight struct {
	done   chan struct{}
	report advisor.Report
	err    error
}

// do runs fn for userID unless a call for that user is already running, in
// which case it waits for that call and returns its result.
//
// fn gets a context that outlives the request: a browser that resubmits the
// form cancels its first request, and that must not kill the answer the
// second request is waiting for. The advisor has its own timeout.
func (f *flights) do(ctx context.Context, userID int64, fn func(context.Context) (advisor.Report, error)) (advisor.Report, error) {
	f.mu.Lock()
	if c, running := f.calls[userID]; running {
		f.mu.Unlock()
		select {
		case <-c.done:
			return c.report, c.err
		case <-ctx.Done():
			return advisor.Report{}, ctx.Err()
		}
	}
	c := &flight{done: make(chan struct{})}
	if f.calls == nil {
		f.calls = make(map[int64]*flight)
	}
	f.calls[userID] = c
	f.mu.Unlock()

	defer func() {
		f.mu.Lock()
		delete(f.calls, userID)
		f.mu.Unlock()
		close(c.done)
	}()
	c.report, c.err = fn(context.WithoutCancel(ctx))
	return c.report, c.err
}
