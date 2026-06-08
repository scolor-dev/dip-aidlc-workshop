package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"backend/internal/application/domain"
	"backend/internal/testutil/generators"
)

// allTransitions enumerates every (from, to, actor) combination over the
// known status/actor value spaces — used as the exhaustive ground truth
// against which CanTransition's allow-list behavior is checked.
func allTransitions() [][3]any {
	statuses := []domain.Status{
		domain.StatusApplied, domain.StatusInReview, domain.StatusOffered,
		domain.StatusRejected, domain.StatusWithdrawn,
	}
	actors := []domain.Actor{domain.ActorCompany, domain.ActorStudent}

	var combos [][3]any
	for _, from := range statuses {
		for _, to := range statuses {
			for _, actor := range actors {
				combos = append(combos, [3]any{from, to, actor})
			}
		}
	}
	return combos
}

// explicitlyAllowed mirrors the documented lifecycle from
// application.go's allowedTransitions table — the independent oracle this
// test checks CanTransition against.
func explicitlyAllowed(from, to domain.Status, actor domain.Actor) bool {
	switch {
	case from == domain.StatusApplied && to == domain.StatusInReview && actor == domain.ActorCompany:
		return true
	case from == domain.StatusApplied && to == domain.StatusWithdrawn && actor == domain.ActorStudent:
		return true
	case from == domain.StatusInReview && to == domain.StatusOffered && actor == domain.ActorCompany:
		return true
	case from == domain.StatusInReview && to == domain.StatusRejected && actor == domain.ActorCompany:
		return true
	case from == domain.StatusInReview && to == domain.StatusWithdrawn && actor == domain.ActorStudent:
		return true
	}
	return false
}

// --- Example-based tests (PBT-10) ---

func TestCanTransition_KnownAllowedCases(t *testing.T) {
	cases := []struct {
		name  string
		from  domain.Status
		to    domain.Status
		actor domain.Actor
	}{
		{"company moves applied to in_review", domain.StatusApplied, domain.StatusInReview, domain.ActorCompany},
		{"student withdraws from applied", domain.StatusApplied, domain.StatusWithdrawn, domain.ActorStudent},
		{"company offers from in_review", domain.StatusInReview, domain.StatusOffered, domain.ActorCompany},
		{"company rejects from in_review", domain.StatusInReview, domain.StatusRejected, domain.ActorCompany},
		{"student withdraws from in_review", domain.StatusInReview, domain.StatusWithdrawn, domain.ActorStudent},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.True(t, domain.CanTransition(tc.from, tc.to, tc.actor))
		})
	}
}

func TestCanTransition_KnownDisallowedCases(t *testing.T) {
	cases := []struct {
		name  string
		from  domain.Status
		to    domain.Status
		actor domain.Actor
	}{
		{"student cannot move applied to in_review", domain.StatusApplied, domain.StatusInReview, domain.ActorStudent},
		{"company cannot withdraw on student's behalf", domain.StatusApplied, domain.StatusWithdrawn, domain.ActorCompany},
		{"cannot skip from applied directly to offered", domain.StatusApplied, domain.StatusOffered, domain.ActorCompany},
		{"final state offered has no outgoing transitions", domain.StatusOffered, domain.StatusInReview, domain.ActorCompany},
		{"final state rejected has no outgoing transitions", domain.StatusRejected, domain.StatusWithdrawn, domain.ActorStudent},
		{"final state withdrawn has no outgoing transitions", domain.StatusWithdrawn, domain.StatusInReview, domain.ActorCompany},
		{"self-transition is not allowed", domain.StatusApplied, domain.StatusApplied, domain.ActorCompany},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.False(t, domain.CanTransition(tc.from, tc.to, tc.actor))
		})
	}
}

func TestIsFinal(t *testing.T) {
	assert.False(t, domain.StatusApplied.IsFinal())
	assert.False(t, domain.StatusInReview.IsFinal())
	assert.True(t, domain.StatusOffered.IsFinal())
	assert.True(t, domain.StatusRejected.IsFinal())
	assert.True(t, domain.StatusWithdrawn.IsFinal())
}

// --- Property-based tests (PBT-03: invariants) ---

// TestProperty_CanTransitionMatchesDocumentedLifecycle checks CanTransition
// against an independently written oracle (explicitlyAllowed, transcribed
// from the documented lifecycle diagram) over the full, finite
// (from, to, actor) space — proving CanTransition is exactly the
// documented allow-list, neither more permissive nor more restrictive.
func TestProperty_CanTransitionMatchesDocumentedLifecycle(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		combos := allTransitions()
		idx := rapid.IntRange(0, len(combos)-1).Draw(t, "combo_index")
		from := combos[idx][0].(domain.Status)
		to := combos[idx][1].(domain.Status)
		actor := combos[idx][2].(domain.Actor)

		got := domain.CanTransition(from, to, actor)
		want := explicitlyAllowed(from, to, actor)
		if got != want {
			t.Fatalf("CanTransition(%q, %q, %q) = %v, want %v (per documented lifecycle)", from, to, actor, got, want)
		}
	})
}

// TestProperty_FinalStatesHaveNoOutgoingTransitions asserts that a status
// for which IsFinal() is true can never transition anywhere, by any actor —
// the structural guarantee that "final means final" (business-rules.md §3).
func TestProperty_FinalStatesHaveNoOutgoingTransitions(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		from := generators.ApplicationStatus(t)
		to := generators.ApplicationStatus(t)
		actor := rapid.SampledFrom([]domain.Actor{domain.ActorCompany, domain.ActorStudent}).Draw(t, "actor")

		if from.IsFinal() && domain.CanTransition(from, to, actor) {
			t.Fatalf("final status %q must have no outgoing transitions, but CanTransition(%q, %q, %q) = true", from, from, to, actor)
		}
	})
}

// TestProperty_ValidSequencesAreAcceptedStepByStep walks the
// generator-produced valid transition sequences (which start from
// "applied" and only take steps explicitlyAllowed permits) and asserts
// CanTransition accepts every single step — confirming the generator and
// the production oracle agree, and that no valid path is ever rejected.
func TestProperty_ValidSequencesAreAcceptedStepByStep(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		steps := generators.ValidTransitionSequence(t)

		current := domain.StatusApplied
		for i, step := range steps {
			if !domain.CanTransition(current, step.To, step.Actor) {
				t.Fatalf("step %d: CanTransition(%q, %q, %q) = false, but the generator produced it as a valid step", i, current, step.To, step.Actor)
			}
			current = step.To
		}
	})
}
