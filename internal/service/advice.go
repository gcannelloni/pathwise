package service

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/gcannelloni/pathwise/internal/advisor"
	"github.com/gcannelloni/pathwise/internal/plan"
	"github.com/gcannelloni/pathwise/internal/store"
)

// Advise asks the advisor which open steps can be skipped or shortened and
// stores its report. Nothing on the path changes until a suggestion is
// applied.
//
// Requests for the same user that arrive while the advisor is working share
// its one answer.
func (s *Service) Advise(ctx context.Context, userID int64) (advisor.Report, error) {
	return s.advising.do(ctx, userID, func(ctx context.Context) (advisor.Report, error) {
		return s.askAdvisor(ctx, userID)
	})
}

func (s *Service) askAdvisor(ctx context.Context, userID int64) (advisor.Report, error) {
	o, err := s.Overview(ctx, userID)
	if err != nil {
		return advisor.Report{}, err
	}
	req := advisor.Request{Graph: o.Graph}
	if o.Goal != nil {
		req.Goal = *o.Goal
	}
	for _, h := range o.Holdings {
		req.Held = append(req.Held, advisor.Held{SkillID: h.Skill.ID, Name: h.Skill.Name, Level: h.Level, Years: h.Years})
	}
	for _, st := range o.Steps {
		if st.Status == plan.Todo {
			req.Steps = append(req.Steps, st)
		}
	}
	if len(req.Steps) == 0 {
		return advisor.Report{}, invalidf("there are no open steps to review")
	}

	report, err := s.advisor.Advise(ctx, req)
	if err != nil {
		return advisor.Report{}, fmt.Errorf("advise: %w", err)
	}
	return report, s.saveAdvice(ctx, userID, report)
}

func (s *Service) saveAdvice(ctx context.Context, userID int64, report advisor.Report) error {
	data, err := json.Marshal(report)
	if err != nil {
		return fmt.Errorf("encode advice: %w", err)
	}
	return s.store.SaveAdvice(ctx, userID, data)
}

// advice loads the stored report, keeping only suggestions that still match
// an open step: the path may have moved on since the advisor looked at it.
func (s *Service) advice(ctx context.Context, userID int64, steps []plan.Step) (*advisor.Report, error) {
	data, err := s.store.Advice(ctx, userID)
	if err != nil || data == nil {
		return nil, err
	}
	var report advisor.Report
	if err := json.Unmarshal(data, &report); err != nil {
		return nil, fmt.Errorf("decode advice: %w", err)
	}
	report.Suggestions = slices.DeleteFunc(report.Suggestions, func(sg advisor.Suggestion) bool {
		return !slices.ContainsFunc(steps, func(st plan.Step) bool {
			return st.SkillID == sg.SkillID && st.Status == plan.Todo
		})
	})
	return &report, nil
}

// ApplySuggestion carries out the advisor's suggestion for one step: skip it
// or shorten it. The advisor's reason becomes the step's note.
func (s *Service) ApplySuggestion(ctx context.Context, userID int64, skillID int) error {
	steps, err := s.steps(ctx, userID)
	if err != nil {
		return err
	}
	report, err := s.advice(ctx, userID, steps)
	if err != nil {
		return err
	}
	if report == nil {
		return invalidf("ask the advisor first")
	}
	i := slices.IndexFunc(report.Suggestions, func(sg advisor.Suggestion) bool { return sg.SkillID == skillID })
	if i < 0 {
		return invalidf("there is no suggestion for that step")
	}
	sg := report.Suggestions[i]

	event := store.Event{At: s.now(), Kind: "skipped", Detail: "on the advice of " + report.Source}
	switch sg.Verdict {
	case advisor.Skip:
		steps, err = plan.Skip(steps, skillID, sg.Reason)
	case advisor.Shorten:
		event.Kind = "shortened"
		event.Detail = fmt.Sprintf("to %d h on the advice of %s", sg.Hours, report.Source)
		note := sg.Reason
		if sg.Focus != "" {
			note += " Focus: " + sg.Focus
		}
		steps, err = plan.Shorten(steps, skillID, sg.Hours, note)
	default:
		return invalidf("that suggestion changes nothing")
	}
	if err != nil {
		return invalidf("%v", err)
	}
	if name, ok := stepName(steps, skillID); ok {
		event.Skill = name
	}
	if err := s.store.SavePath(ctx, userID, steps, []store.Event{event}); err != nil {
		return err
	}
	report.Suggestions = slices.Delete(report.Suggestions, i, i+1)
	return s.saveAdvice(ctx, userID, *report)
}

// stepName finds the name of the step for skillID.
func stepName(steps []plan.Step, skillID int) (string, bool) {
	i := slices.IndexFunc(steps, func(st plan.Step) bool { return st.SkillID == skillID })
	if i < 0 {
		return "", false
	}
	return steps[i].Name, true
}
