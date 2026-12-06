// Package service ties the planning logic to storage. Every change to a
// profile or goal goes through here, so the stored path is always reconciled
// with the gap it came from.
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gcannelloni/pathwise/internal/advisor"
	"github.com/gcannelloni/pathwise/internal/skill"
	"github.com/gcannelloni/pathwise/internal/store"
)

// ErrInvalid marks errors caused by bad input rather than by a failure.
var ErrInvalid = errors.New("invalid input")

func invalidf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))
}

const (
	maxNameLen  = 80
	maxYears    = 60
	historySize = 12
)

// Service implements the use cases of the application.
type Service struct {
	store   *store.Store
	advisor advisor.Advisor
	now     func() time.Time
	// advising holds the advisor calls in progress, one per user at most.
	advising flights
}

// New returns a Service backed by st that takes its advice from adv.
func New(st *store.Store, adv advisor.Advisor) *Service {
	return &Service{store: st, advisor: adv, now: time.Now}
}

// Graph loads the current skill graph, custom skills included.
func (s *Service) Graph(ctx context.Context) (*skill.Graph, error) {
	skills, err := s.store.Skills(ctx)
	if err != nil {
		return nil, err
	}
	return skill.NewGraph(skills)
}

// Users lists all users.
func (s *Service) Users(ctx context.Context) ([]store.User, error) {
	return s.store.Users(ctx)
}

// CreateUser adds a user with an empty profile.
func (s *Service) CreateUser(ctx context.Context, name string) (store.User, error) {
	name, err := cleanName("name", name)
	if err != nil {
		return store.User{}, err
	}
	return s.store.CreateUser(ctx, name, s.now())
}

func cleanName(field, value string) (string, error) {
	value = strings.TrimSpace(value)
	switch {
	case value == "":
		return "", invalidf("%s is empty", field)
	case utf8.RuneCountInString(value) > maxNameLen:
		return "", invalidf("%s is longer than %d characters", field, maxNameLen)
	}
	return value, nil
}
