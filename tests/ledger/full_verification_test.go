// Each platform verifier consumes its own reviewed receipt evidence.
// Completing the macOS receipt unlocks macOS alone and leaves the
// integrated task waiting on Windows. Test each of the independently
// variable identities, then complete macOS using the same artifact.
//
// An exact amendment replay after the verified task has advanced must
// keep task counts and the original generation pin. The proof controls
// full sign-off while the coordinator continues to record scoped runs
// outside the completion fields.

package ledger_test

import (
	"slices"
)

func checkFullVerification(f *fixture, build, profile, good string) {
	ready := ids(decode[[]row](f.t, runFixture(f, "ready")))
	if !slices.Contains(ready, "MacOSAppleSilicon.verify") || !slices.Contains(ready, windowsReceipt) || slices.Contains(ready, "WindowsX64.verify") {
		f.t.Fatalf("unexpected platform readiness: %v", ready)
	}
	runFixture(f, "claim", "MacOSAppleSilicon.verify", "--agent", "one")
	rejectFixture(f, "match", completionArgs("MacOSAppleSilicon.verify", proof(modelPin, profile, profile))...)
	rejectFixture(f, "match", completionArgs("MacOSAppleSilicon.verify", proof(modelPin, build, build))...)
	runFixture(f, completionArgs("MacOSAppleSilicon.verify", good)...)
	runFixture(f, "add-native-receipt-checks")
	counts := decode[map[string]any](f.t, runFixture(f, "status"))
	if counts["total"] != float64(15) || counts["plan_sha256"] != "original-plan" {
		f.t.Fatalf("unexpected replay or provenance: %v", counts)
	}
	rejectFixture(f, "WindowsX64.verify", "claim", "Syseng.integrated-evidence", "--agent", "one")
}
