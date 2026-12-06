// The native evidence format carries identity and review references.
// A legacy text report still works on ordinary tasks. This receipt test
// exercises the additional contract for native verification, including
// an attempted completion before a gate exists.
//
// A scoped report can be recorded with a blocker, then handed off without
// releasing the full verifier. Only the successful proof keeps its
// candidate eligible for platform sign-off. Reports from another model
// cannot satisfy the ledger's approved pin.
// The build and profile digests name the exact candidate and effective
// inventory recorded in the reviewed report.

package ledger_test

import (
	"encoding/json"
	"strings"
)

const macReceipt = "MacOSAppleSilicon.UC02SaveReceipts.verify"
const windowsReceipt = "WindowsX64.UC02SaveReceipts.verify"

func proof(model, build, inventory string) string {
	data, _ := json.Marshal(map[string]string{
		"verdict": "pass", "model_revision": model, "native_build_sha256": build,
		"profile_inventory_sha256": inventory, "report_ref": "reviewed-report", "review_ref": "review-record",
	})
	return string(data)
}

func completionArgs(task, evidence string) []string {
	return []string{"complete", task, "--agent", "one", "--evidence", evidence}
}

func checkQualification(f *fixture) {
	build, profile := strings.Repeat("2", 64), strings.Repeat("3", 64)
	good := proof(modelPin, build, profile)
	checkReceipt(f, build, profile, good)
	checkFullVerification(f, build, profile, good)
}

func checkReceipt(f *fixture, build, profile, good string) {
	runFixture(f, "claim", "MacOSAppleSilicon.verify", "--agent", "one")
	rejectFixture(f, "receipt prerequisite", completionArgs("MacOSAppleSilicon.verify", good)...)
	runFixture(f, "release", "MacOSAppleSilicon.verify", "--agent", "one")
	runFixture(f, "add-native-receipt-checks")
	checkRecordedOutcome(f)
	rejectFixture(f, macReceipt, "claim", "MacOSAppleSilicon.verify", "--agent", "one")
	runFixture(f, "claim", macReceipt, "--agent", "one")
	rejectFixture(f, "evidence", completionArgs(macReceipt, "scoped report only")...)
	rejectFixture(f, "model", completionArgs(macReceipt, proof(build, build, profile))...)
	runFixture(f, "block", macReceipt, "--agent", "one", "--reason", "Scoped report retained; reply loss pending")
	rejectFixture(f, macReceipt, "claim", "MacOSAppleSilicon.verify", "--agent", "one")
	runFixture(f, "release", macReceipt, "--agent", "one")
	runFixture(f, "claim", macReceipt, "--agent", "one")
	runFixture(f, completionArgs(macReceipt, good)...)
}
