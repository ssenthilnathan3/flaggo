package main

import "testing"

func TestBuildEnvironment(t *testing.T) {
	value := buildEnvironment("scale-01", "production", 250)
	if value.Project != "scale-01" || value.Environment != "production" {
		t.Fatalf("unexpected scope: %+v", value)
	}
	if value.Version != 1 || len(value.Flags) != 250 {
		t.Fatalf("version=%d flags=%d", value.Version, len(value.Flags))
	}
	if _, exists := value.Flags["feature-0250"]; !exists {
		t.Fatal("last generated flag is missing")
	}
}

func TestEnvironmentName(t *testing.T) {
	if value := environmentName(3); value != "production" {
		t.Fatalf("environmentName(3) = %q", value)
	}
	if value := environmentName(5); value != "environment-05" {
		t.Fatalf("environmentName(5) = %q", value)
	}
}
