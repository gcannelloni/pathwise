package service

import (
	"context"

	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/store"
)

// reconcile recomputes the gap and brings the stored path in line with it,
// recording every change in the user's history.
func (s *Service) reconcile(ctx context.Context, userID int64) error {
	graph, err := s.Graph(ctx)
	if err != nil {
		return err
	}
	holdings, err := s.store.Holdings(ctx, userID)
	if err != nil {
		return err
	}
	goal, _, err := s.store.Goal(ctx, userID)
	if err != nil {
		return err
	}
	current, err := s.store.Steps(ctx, userID)
	if err != nil {
		return err
	}
	steps, changes := plan.Reconcile(current, plan.Analyze(graph, plan.Levels(holdings), goal))

	now := s.now()
	events := make([]store.Event, len(changes))
	for i, c := range changes {
		events[i] = store.Event{At: now, Kind: string(c.Kind), Skill: c.Skill, Detail: c.Detail}
	}
	return s.store.SavePath(ctx, userID, steps, events)
}

// CompleteStep marks a step as done and raises the skill in the profile to
// the level the step was aiming for. It returns the finished step.
func (s *Service) CompleteStep(ctx context.Context, userID int64, skillID int) (plan.Step, error) {
	steps, err := s.steps(ctx, userID)
	if err != nil {
		return plan.Step{}, err
	}
	steps, done, err := plan.Complete(steps, skillID, s.now())
	if err != nil {
		return plan.Step{}, invalidf("%v", err)
	}
	event := store.Event{At: done.DoneAt, Kind: "completed", Skill: done.Name, Detail: "reached " + done.To.String()}
	if err := s.store.SavePath(ctx, userID, steps, []store.Event{event}); err != nil {
		return plan.Step{}, err
	}
	if err := s.store.RaiseHolding(ctx, userID, skillID, done.To); err != nil {
		return plan.Step{}, err
	}
	return done, s.reconcile(ctx, userID)
}

// RestoreStep puts a skipped step back on the path.
func (s *Service) RestoreStep(ctx context.Context, userID int64, skillID int) error {
	steps, err := s.steps(ctx, userID)
	if err != nil {
		return err
	}
	steps, err = plan.Restore(steps, skillID)
	if err != nil {
		return invalidf("%v", err)
	}
	return s.store.SavePath(ctx, userID, steps, nil)
}

func (s *Service) steps(ctx context.Context, userID int64) ([]plan.Step, error) {
	if _, err := s.store.User(ctx, userID); err != nil {
		return nil, err
	}
	return s.store.Steps(ctx, userID)
}
