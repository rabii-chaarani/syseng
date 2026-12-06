// Installing the gate adds rows and edges. The reviewed historical outcome
// remains available for evidence lookup even though the native verifier is
// now instructed to reuse the receipt-qualified build in its current view.
package ledger_test

import "strings"

func checkRecordedOutcome(f *fixture) {
	var original string
	const id = "MacOSAppleSilicon.verify"
	if err := f.db.QueryRow("SELECT outcome FROM tasks WHERE id=?", id).Scan(&original); err != nil {
		f.t.Fatal(err)
	}
	item := decode[map[string]any](f.t, runFixture(f, "show", id))
	current, _ := item["outcome"].(string)
	if original != "Assemble and fingerprint this native build, then observe approved routes" || item["recorded_outcome"] != original ||
		!strings.HasPrefix(current, "Reuse the receipt-qualified native build and verify its fingerprint, then observe approved routes") {
		f.t.Fatalf("expected original outcome plus effective instruction: %v", item)
	}
}
