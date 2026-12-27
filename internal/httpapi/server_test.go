package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ssenthilnathan3/flaggo/internal/kvgo"
	"github.com/ssenthilnathan3/flaggo/internal/service"
)

type memoryStore struct {
	values map[string]string
}

func (m *memoryStore) Get(_ context.Context, key string) (string, error) {
	value, ok := m.values[key]
	if !ok {
		return "", kvgo.ErrNotFound
	}
	return value, nil
}

func (m *memoryStore) Put(_ context.Context, key, value string) error {
	m.values[key] = value
	return nil
}

func TestAdminAPIAndEvaluation(t *testing.T) {
	server := New(service.New(&memoryStore{values: make(map[string]string)}), "admin-token")
	handler := server.Handler()

	unauthorized := httptest.NewRecorder()
	handler.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/api/v1/projects/shop/environments/prod", nil))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", unauthorized.Code)
	}

	body, _ := json.Marshal(map[string]any{
		"description": "New checkout", "enabled": true, "rollout": 100,
	})
	update := httptest.NewRequest(http.MethodPut, "/api/v1/projects/shop/environments/prod/flags/checkout", bytes.NewReader(body))
	update.Header.Set("Authorization", "Bearer admin-token")
	updateResponse := httptest.NewRecorder()
	handler.ServeHTTP(updateResponse, update)
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("update returned %d: %s", updateResponse.Code, updateResponse.Body.String())
	}

	evaluate := httptest.NewRequest(http.MethodGet, "/api/v1/evaluate/shop/prod/checkout?subject=user-1", nil)
	evaluateResponse := httptest.NewRecorder()
	handler.ServeHTTP(evaluateResponse, evaluate)
	if evaluateResponse.Code != http.StatusOK {
		t.Fatalf("evaluate returned %d: %s", evaluateResponse.Code, evaluateResponse.Body.String())
	}
	var result struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.Unmarshal(evaluateResponse.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if !result.Enabled {
		t.Fatal("expected flag to be enabled")
	}
}
