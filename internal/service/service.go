package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/ssenthilnathan3/flaggo/internal/domain"
	"github.com/ssenthilnathan3/flaggo/internal/kvgo"
)

var ErrFlagNotFound = errors.New("flag not found")

type Service struct {
	mu    sync.Mutex
	store kvgo.Store
	cache map[string]domain.Environment
	now   func() time.Time
}

func New(store kvgo.Store) *Service {
	return &Service{store: store, cache: make(map[string]domain.Environment), now: time.Now}
}

func (s *Service) GetEnvironment(ctx context.Context, project, environment string) (domain.Environment, error) {
	if err := validateScope(project, environment); err != nil {
		return domain.Environment{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	value, err := s.loadLocked(ctx, project, environment)
	if err != nil {
		return domain.Environment{}, err
	}
	return cloneEnvironment(value), nil
}

func (s *Service) UpsertFlag(ctx context.Context, project, environment string, input domain.Flag) (domain.Environment, error) {
	if err := validateScope(project, environment); err != nil {
		return domain.Environment{}, err
	}
	if err := input.Validate(); err != nil {
		return domain.Environment{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	current, err := s.loadLocked(ctx, project, environment)
	if err != nil {
		return domain.Environment{}, err
	}
	current = cloneEnvironment(current)
	now := s.now().UTC()
	if existing, ok := current.Flags[input.Key]; ok {
		input.CreatedAt = existing.CreatedAt
	} else {
		input.CreatedAt = now
	}
	input.UpdatedAt = now
	current.Flags[input.Key] = input
	current.Version++
	current.UpdatedAt = now
	if err := s.saveLocked(ctx, current); err != nil {
		return domain.Environment{}, err
	}
	return cloneEnvironment(current), nil
}

func (s *Service) DeleteFlag(ctx context.Context, project, environment, flagKey string) (domain.Environment, error) {
	if err := validateScope(project, environment); err != nil {
		return domain.Environment{}, err
	}
	if err := domain.ValidateIdentifier("flag key", flagKey); err != nil {
		return domain.Environment{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	current, err := s.loadLocked(ctx, project, environment)
	if err != nil {
		return domain.Environment{}, err
	}
	current = cloneEnvironment(current)
	if _, exists := current.Flags[flagKey]; !exists {
		return domain.Environment{}, ErrFlagNotFound
	}
	delete(current.Flags, flagKey)
	current.Version++
	current.UpdatedAt = s.now().UTC()
	if err := s.saveLocked(ctx, current); err != nil {
		return domain.Environment{}, err
	}
	return cloneEnvironment(current), nil
}

func (s *Service) Evaluate(ctx context.Context, project, environment, flagKey, subject string) (domain.Evaluation, error) {
	current, err := s.GetEnvironment(ctx, project, environment)
	if err != nil {
		return domain.Evaluation{}, err
	}
	flag, exists := current.Flags[flagKey]
	if !exists {
		return domain.Evaluation{}, ErrFlagNotFound
	}
	return domain.Evaluate(current, flag, subject), nil
}

func (s *Service) loadLocked(ctx context.Context, project, environment string) (domain.Environment, error) {
	key := storageKey(project, environment)
	if cached, ok := s.cache[key]; ok {
		return cached, nil
	}
	encoded, err := s.store.Get(ctx, key)
	if errors.Is(err, kvgo.ErrNotFound) {
		value := domain.NewEnvironment(project, environment)
		s.cache[key] = value
		return value, nil
	}
	if err != nil {
		return domain.Environment{}, err
	}
	var value domain.Environment
	if err := json.Unmarshal([]byte(encoded), &value); err != nil {
		return domain.Environment{}, fmt.Errorf("decode stored environment: %w", err)
	}
	if value.Flags == nil {
		value.Flags = make(map[string]domain.Flag)
	}
	if value.Project != project || value.Environment != environment {
		return domain.Environment{}, fmt.Errorf("stored environment scope does not match its key")
	}
	s.cache[key] = value
	return value, nil
}

func (s *Service) saveLocked(ctx context.Context, value domain.Environment) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}
	key := storageKey(value.Project, value.Environment)
	if err := s.store.Put(ctx, key, string(encoded)); err != nil {
		return err
	}
	s.cache[key] = value
	return nil
}

func validateScope(project, environment string) error {
	if err := domain.ValidateIdentifier("project", project); err != nil {
		return err
	}
	return domain.ValidateIdentifier("environment", environment)
}

func storageKey(project, environment string) string {
	return "flaggo:" + project + ":" + environment
}

func cloneEnvironment(value domain.Environment) domain.Environment {
	cloned := value
	cloned.Flags = make(map[string]domain.Flag, len(value.Flags))
	for key, flag := range value.Flags {
		cloned.Flags[key] = flag
	}
	return cloned
}
