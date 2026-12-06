package service

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/gcannelloni/pathwise/internal/advisor"
)

func TestFlightsShareOneCallPerUser(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var (
			f       flights
			calls   atomic.Int32
			release = make(chan struct{})
			reports = make(chan advisor.Report, 3)
		)
		ask := func(ctx context.Context) (advisor.Report, error) {
			calls.Add(1)
			<-release
			return advisor.Report{Source: "model"}, ctx.Err()
		}

		// The first request is cancelled while the advisor works, as when
		// a browser resubmits the form. Its call must go on for the others.
		first, cancel := context.WithCancel(t.Context())
		go f.do(first, 1, ask)
		synctest.Wait()
		cancel()

		for range 3 {
			go func() {
				report, err := f.do(t.Context(), 1, ask)
				if err != nil {
					t.Errorf("waiting request: %v", err)
				}
				reports <- report
			}()
		}
		// Another user is not held up by user 1.
		other, err := f.do(t.Context(), 2, func(context.Context) (advisor.Report, error) {
			return advisor.Report{Source: "other"}, nil
		})
		if err != nil || other.Source != "other" {
			t.Errorf("other user = %+v, %v", other, err)
		}

		synctest.Wait() // all three are waiting on the first call
		close(release)
		for range 3 {
			if report := <-reports; report.Source != "model" {
				t.Errorf("waiting request got %+v, want the shared report", report)
			}
		}
		if n := calls.Load(); n != 1 {
			t.Errorf("advisor ran %d times, want 1", n)
		}
	})
}
