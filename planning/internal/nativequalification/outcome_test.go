package nativequalification

import (
	"strings"
	"testing"
)

// TestFullOutcomePreservesAcceptance verifies read-time gating leaves the
// original build, route, denial, provider, and worker criteria unchanged.
func TestFullOutcomePreservesAcceptance(t *testing.T) {
	original := "Assemble and fingerprint this native build, then observe routes, denied calls, provider output and worker cleanup."
	full := FullOutcome(original)
	for _, criterion := range []string{"observe routes", "denied calls", "provider output", "worker cleanup"} {
		if !strings.Contains(full, criterion) {
			t.Fatalf("full outcome lost acceptance criterion %q: %q", criterion, full)
		}
	}
	if strings.Contains(full, "Assemble and fingerprint this native build") || FullOutcome(full) != full {
		t.Fatalf("full outcome did not reuse the receipt build idempotently: %q", full)
	}
}
