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

func (f *fixture) complete(task, evidence string) []string {
	return []string{"complete", task, "--agent", "one", "--evidence", evidence}
}

func checkQualification(f *fixture) {
	build, profile := strings.Repeat("2", 64), strings.Repeat("3", 64)
	good := proof(modelPin, build, profile)
	checkReceipt(f, build, profile, good)
	checkFullVerification(f, build, profile, good)
}

func checkReceipt(f *fixture, build, profile, good string) {
	f.run("claim", "MacOSAppleSilicon.verify", "--agent", "one")
	f.reject("receipt prerequisite", f.complete("MacOSAppleSilicon.verify", good)...)
	f.run("release", "MacOSAppleSilicon.verify", "--agent", "one")
	f.run("add-native-receipt-checks")
	checkRecordedOutcome(f)
	f.reject(macReceipt, "claim", "MacOSAppleSilicon.verify", "--agent", "one")
	f.run("claim", macReceipt, "--agent", "one")
	f.reject("evidence", f.complete(macReceipt, "scoped report only")...)
	f.reject("model", f.complete(macReceipt, proof(build, build, profile))...)
	f.run("block", macReceipt, "--agent", "one", "--reason", "Scoped report retained; reply loss pending")
	f.reject(macReceipt, "claim", "MacOSAppleSilicon.verify", "--agent", "one")
	f.run("release", macReceipt, "--agent", "one")
	f.run("claim", macReceipt, "--agent", "one")
	f.run(f.complete(macReceipt, good)...)
}
