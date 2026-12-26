package kvgo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPutRetriesFollowersUntilLeader(t *testing.T) {
	follower := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "not leader", http.StatusConflict)
	}))
	defer follower.Close()

	leaderCalls := 0
	leader := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		leaderCalls++
		if request.Header.Get("Authorization") != "Bearer token" {
			t.Error("missing authorization header")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"message":"success"}`))
	}))
	defer leader.Close()

	client := NewClient([]string{follower.URL, leader.URL}, &http.Client{Timeout: time.Second}, "token")
	if err := client.Put(context.Background(), "flaggo:shop:prod", `{}`); err != nil {
		t.Fatal(err)
	}
	if leaderCalls != 1 {
		t.Fatalf("leader calls = %d, want 1", leaderCalls)
	}
}

func TestGetDecodesValue(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"message":"{\"version\":1}"}`))
	}))
	defer server.Close()

	client := NewClient([]string{server.URL}, server.Client(), "")
	value, err := client.Get(context.Background(), "flaggo:shop:prod")
	if err != nil {
		t.Fatal(err)
	}
	if value != `{"version":1}` {
		t.Fatalf("value = %q", value)
	}
}

func TestGetMissing(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	client := NewClient([]string{server.URL}, server.Client(), "")
	if _, err := client.Get(context.Background(), "missing"); err != ErrNotFound {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
}
