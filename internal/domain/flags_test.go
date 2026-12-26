package domain

import "testing"

func TestEvaluateDisabledAndFullRollout(t *testing.T) {
	environment := NewEnvironment("shop", "production")

	disabled := Evaluate(environment, Flag{Key: "checkout", Enabled: false, Rollout: 100}, "user-1")
	if disabled.Enabled || disabled.Reason != "flag_disabled" {
		t.Fatalf("unexpected disabled result: %+v", disabled)
	}

	enabled := Evaluate(environment, Flag{Key: "checkout", Enabled: true, Rollout: 100}, "")
	if !enabled.Enabled || enabled.Reason != "fully_enabled" {
		t.Fatalf("unexpected enabled result: %+v", enabled)
	}
}

func TestEvaluateRolloutIsDeterministic(t *testing.T) {
	environment := NewEnvironment("shop", "production")
	flag := Flag{Key: "checkout", Enabled: true, Rollout: 50}
	first := Evaluate(environment, flag, "user-42")
	for range 20 {
		if next := Evaluate(environment, flag, "user-42"); next.Enabled != first.Enabled {
			t.Fatal("evaluation changed for the same subject")
		}
	}
}

func TestFlagValidation(t *testing.T) {
	if err := (Flag{Key: "new-checkout", Rollout: 50}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (Flag{Key: "bad key", Rollout: 50}).Validate(); err == nil {
		t.Fatal("expected invalid key error")
	}
	if err := (Flag{Key: "flag", Rollout: 101}).Validate(); err == nil {
		t.Fatal("expected invalid rollout error")
	}
}
