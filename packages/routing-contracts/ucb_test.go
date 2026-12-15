package routingcontracts

import (
	"math"
	"testing"
)

// Mirrors test_linucb_policy_initial_selection: with nothing tried, a
// selection is always made.
func TestUCBPolicyInitialSelection(t *testing.T) {
	policy := NewUCBPolicy(1.0)

	selected, ok := policy.Select([]string{"model-a", "model-b"})
	if !ok {
		t.Fatal("expected a selection from untried candidates")
	}
	// Deterministic tie-break: earliest untried candidate wins.
	if selected != "model-a" {
		t.Fatalf("expected model-a, got %s", selected)
	}
}

func TestUCBPolicySelectEmpty(t *testing.T) {
	policy := NewUCBPolicy(1.0)

	if _, ok := policy.Select(nil); ok {
		t.Fatal("expected no selection from empty candidates")
	}
}

// Mirrors test_linucb_policy_update.
func TestUCBPolicyUpdate(t *testing.T) {
	policy := NewUCBPolicy(1.0)

	policy.Update("model-a", 0.8)
	if got := policy.counts["model-a"]; got != 1 {
		t.Fatalf("expected count 1, got %d", got)
	}
	if got := policy.meanRewards["model-a"]; got != 0.8 {
		t.Fatalf("expected mean reward 0.8, got %v", got)
	}

	// Running mean across updates.
	policy.Update("model-a", 0.4)
	if got := policy.meanRewards["model-a"]; math.Abs(got-0.6) > 1e-9 {
		t.Fatalf("expected mean reward 0.6, got %v", got)
	}
}

// Mirrors test_linucb_policy_exploration: untried models are explored
// before tried ones, however good the tried model looks.
func TestUCBPolicyExploration(t *testing.T) {
	policy := NewUCBPolicy(1.0)
	policy.Update("model-a", 1.0)

	selected, ok := policy.Select([]string{"model-a", "model-b"})
	if !ok || selected != "model-b" {
		t.Fatalf("expected untried model-b, got %s (ok=%v)", selected, ok)
	}
	if score := policy.Score("model-b"); !math.IsInf(score, 1) {
		t.Fatalf("expected +Inf score for untried model, got %v", score)
	}
}

func TestUCBPolicyExploitationAndBonus(t *testing.T) {
	policy := NewUCBPolicy(1.0)
	for i := 0; i < 10; i++ {
		policy.Update("model-a", 0.9)
		policy.Update("model-b", 0.1)
	}

	selected, ok := policy.Select([]string{"model-a", "model-b"})
	if !ok || selected != "model-a" {
		t.Fatalf("expected model-a, got %s (ok=%v)", selected, ok)
	}

	// Equal counts: score gap equals the mean-reward gap.
	gap := policy.Score("model-a") - policy.Score("model-b")
	if math.Abs(gap-0.8) > 1e-9 {
		t.Fatalf("expected score gap 0.8, got %v", gap)
	}

	// The less-tried model carries the larger exploration bonus.
	policy.Update("model-a", 0.9)
	bonusB := policy.Score("model-b") - policy.meanRewards["model-b"]
	bonusA := policy.Score("model-a") - policy.meanRewards["model-a"]
	if bonusB <= bonusA {
		t.Fatalf("expected larger bonus for less-tried model-b: %v vs %v", bonusB, bonusA)
	}
}
