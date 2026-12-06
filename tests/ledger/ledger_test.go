// Build a single executable and reuse it across independent scenarios.
// Keeping the build in the test's temporary directory lets the Red test
// detect an absent command and the Green assertions exercise its public
// argument and JSON contracts.

package ledger_test

import (
	"testing"
)

func TestLedger(t *testing.T) {
	binary := buildCLI(t)
	for name, test := range map[string]func(*fixture){
		"order": checkOrder, "ownership": checkOwnership, "qualification": checkQualification, "rollback": checkRollback,
		"concurrent claims": checkConcurrentClaims, "claim versus amendment": checkClaimVersusAmendment,
		"busy commit": checkBusyCommit,
	} {
		t.Run(name, func(t *testing.T) { test(newFixture(t, binary)) })
	}
}
