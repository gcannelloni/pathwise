package service

import (
	"context"
	"time"

	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/skill"
	"github.com/gcannelloni/pathwise/internal/store"
)

// state is what planning works on: the graph, the profile, the goal and the
// stored path of one user.
type state struct {
	graph    *skill.Graph
	holdings []plan.Holding
	goal     plan.Goal
	steps    []plan.Step
}

func (s *Service) load(ctx context.Context, userID int64) (state, error) {
	var (
		st  state
		err error
	)
	if st.graph, err = s.Graph(ctx); err != nil {
		return state{}, err
	}
	if st.holdings, err = s.store.Holdings(ctx, userID); err != nil {
		return state{}, err
	}
	if st.goal, _, err = s.store.Goal(ctx, userID); err != nil {
		return state{}, err
	}
	if st.steps, err = s.store.Steps(ctx, userID); err != nil {
		return state{}, err
	}
	return st, nil
}

// changeEvents turns path changes into history entries.
func changeEvents(changes []plan.Change, at time.Time) []store.Event {
	events := make([]store.Event, len(changes))
	for i, c := range changes {
		events[i] = store.Event{At: at, Kind: string(c.Kind), Skill: c.Skill, Detail: c.Detail}
	}
	return events
}

// reconcile recomputes the gap and brings the stored path in line with it,
// recording every change in the user's history, and drops advice given for
// the old profile or goal. It is idempotent: if it does not run after a
// profile or goal change, the next change repairs the path.
func (s *Service) reconcile(ctx context.Context, userID int64) error {
	st, err := s.load(ctx, userID)
	if err != nil {
		return err
	}
	gap := plan.Analyze(st.graph, plan.Levels(st.holdings), st.goal)
	steps, changes := plan.Reconcile(st.steps, gap)
	if err := s.store.SavePath(ctx, userID, steps, changeEvents(changes, s.now())); err != nil {
		return err
	}
	// The advisor reasoned from the profile and goal as they were. After an
	// edit its reasons may name skills the user no longer holds, so the
	// report goes; the user can ask again.
	return s.store.ClearAdvice(ctx, userID)
}

// CompleteStep marks a step as done and raises the skill in the profile to
// the level the step was aiming for. The new profile level, the reconciled
// path and the history are stored together. It returns the finished step.
func (s *Service) CompleteStep(ctx context.Context, userID int64, skillID int) (plan.Step, error) {
	if _, err := s.store.User(ctx, userID); err != nil {
		return plan.Step{}, err
	}
	st, err := s.load(ctx, userID)
	if err != nil {
		return plan.Step{}, err
	}
	now := s.now()
	steps, done, err := plan.Complete(st.steps, skillID, now)
	if err != nil {
		return plan.Step{}, invalidf("%v", err)
	}

	levels := plan.Levels(st.holdings)
	levels[skillID] = max(levels[skillID], done.To)
	steps, changes := plan.Reconcile(steps, plan.Analyze(st.graph, levels, st.goal))

	events := append(
		[]store.Event{{At: now, Kind: "completed", Skill: done.Name, Detail: "reached " + done.To.String()}},
		changeEvents(changes, now)...,
	)
	if err := s.store.CompleteStep(ctx, userID, skillID, done.To, steps, events); err != nil {
		return plan.Step{}, err
	}
	return done, nil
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
