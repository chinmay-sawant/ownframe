package motion

import (
	"math"
	"testing"
)

func TestEaseLinearStopsStepsCaseAndNonFinite(t *testing.T) {
	t.Parallel()

	// Explicit first stop must not be overwritten to 0%.
	if got := Ease("linear(0 25%, 1 75%)", 0.25); math.Abs(got-0) > 1e-9 {
		t.Fatalf("linear(0 25%%, 1 75%%) at 0.25 = %v, want 0", got)
	}
	if got := Ease("linear(0 25%, 1 75%)", 0.5); math.Abs(got-0.5) > 1e-9 {
		t.Fatalf("linear(0 25%%, 1 75%%) at 0.5 = %v, want 0.5", got)
	}
	if got := Ease("linear(0 25%, 1 75%)", 0.75); math.Abs(got-1) > 1e-9 {
		t.Fatalf("linear(0 25%%, 1 75%%) at 0.75 = %v, want 1", got)
	}

	// Case-insensitive step position.
	if got := Ease("steps(4, START)", 0); math.Abs(got-0.25) > 1e-9 {
		t.Fatalf("steps(4, START) at 0 = %v, want 0.25", got)
	}

	// Non-finite numbers fall back to identity.
	for _, expr := range []string{
		"cubic-bezier(NaN, 0, 1, 1)",
		"cubic-bezier(0, Inf, 1, 1)",
		"linear(NaN 0%, 1 100%)",
		"linear(0 NaN%, 1 100%)",
		"linear(0 0%, Inf 100%)",
		"linear(0 0%, 1 -Inf%)",
	} {
		if got := Ease(expr, 0.37); math.Abs(got-0.37) > 1e-9 {
			t.Fatalf("Ease(%q, 0.37) = %v, want identity 0.37", expr, got)
		}
	}
}

func TestMotionParsersRejectNonFinite(t *testing.T) {
	t.Parallel()

	for _, tok := range []string{"NaNpx", "Infpx", "-Infpx", "NaN", "Inf"} {
		if _, _, ok := splitLayoutNumber(tok); ok {
			t.Fatalf("splitLayoutNumber(%q) must reject non-finite", tok)
		}
	}
	for _, tok := range []string{"NaN%", "Inf%", "-Inf%"} {
		if _, ok := percent(tok); ok {
			t.Fatalf("percent(%q) must reject non-finite", tok)
		}
	}
}
