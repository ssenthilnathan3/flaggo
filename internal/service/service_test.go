package service

import (
	"context"
	"testing"
	"time"

	"github.com/ssenthilnathan3/flaggo/internal/domain"
	"github.com/ssenthilnathan3/flaggo/internal/kvgo"
)

type memoryStore struct {
	values map[string]string
}

func (m *memoryStore) Get(_ context.Context, key string) (string, error) {
	value, exists := m.values[key]
	if !exists {
		return "", kvgo.ErrNotFound
	}
	return value, nil
}

func (m *memoryStore) Put(_ context.Context, key, value string) error {
	m.values[key] = value
	return nil
}

func TestUpsertEvaluateAndDeleteFlag(t *testing.T) {
	store := &memoryStore{values: make(map[string]string)}
	service := New(store)
	service.now = func() time.Time { return time.Unix(100, 0) }

	environment, err := service.UpsertFlag(context.Background(), "shop", "production", domain.Flag{
		Key: "checkout", Description: "New checkout", Enabled: true, Rollout: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if environment.Version != 1 || len(environment.Flags) != 1 {
		t.Fatalf("unexpected environment: %+v", environment)
	}

	evaluation, err := service.Evaluate(context.Background(), "shop", "production", "checkout", "user-1")
	if err != nil {
		t.Fatal(err)
	}
	if !evaluation.Enabled {
		t.Fatalf("unexpected evaluation: %+v", evaluation)
	}

	environment, err = service.DeleteFlag(context.Background(), "shop", "production", "checkout")
	if err != nil {
		t.Fatal(err)
	}
	if environment.Version != 2 || len(environment.Flags) != 0 {
		t.Fatalf("unexpected environment after delete: %+v", environment)
	}
}

func TestFailedWriteDoesNotUpdateCache(t *testing.T) {
	store := &failingStore{memoryStore: memoryStore{values: make(map[string]string)}}
	service := New(store)
	_, err := service.UpsertFlag(context.Background(), "shop", "production", domain.Flag{Key: "checkout", Rollout: 100})
	if err == nil {
		t.Fatal("expected write failure")
	}
	if cached := service.cache[storageKey("shop", "production")]; len(cached.Flags) != 0 {
		t.Fatalf("failed write changed cache: %+v", cached)
	}
}

type failingStore struct {
	memoryStore
}

func (f *failingStore) Put(context.Context, string, string) error {
	return kvgo.ErrUnavailable
}
