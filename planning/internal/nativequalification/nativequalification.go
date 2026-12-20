package nativequalification

import "strings"

// Target links a platform's full verification task to its receipt prerequisite.
type Target struct {
	Full    string
	Receipt string
	Name    string
}

// Targets is the approved native platform set used by the ledger and generator.
var Targets = []Target{
	{Full: "MacOSAppleSilicon.verify", Receipt: "MacOSAppleSilicon.UC02SaveReceipts.verify", Name: "macOS Apple Silicon"},
	{Full: "WindowsX64.verify", Receipt: "WindowsX64.UC02SaveReceipts.verify", Name: "Windows x64"},
}

// CaseIDs identifies the UC02 saved-request checks bound to native receipts.
var CaseIDs = []string{"VC-UC02-10", "VC-UC02-11", "VC-UC02-14"}

// ReceiptOutcome states the evidence required to complete a platform receipt task.
const (
	ReceiptOutcome = "Freeze the native build and effective profile inventory. Record approved receipt results for the exact pinned model, build and profiles, with durable report and review references."
	AmendmentKey   = "amendment.NativeQualification.uc02SaveReceipts"
	receiptGate    = "Complete after the matching UC02 save-receipt task records a reviewed pass for this exact model, native build and profile inventory."
)

// FullOutcome preserves the existing acceptance criteria and gates completion
// on the corresponding platform receipt task.
func FullOutcome(original string) string {
	// Assembly moves to the receipt task. Keep the remaining platform checks
	// while requiring the full verifier to use the build it already qualified.
	if checks, ok := strings.CutPrefix(original, "Assemble and fingerprint this native build, then "); ok {
		original = "Reuse the receipt-qualified native build and verify its fingerprint, then " + checks
	}
	if strings.HasSuffix(original, receiptGate) {
		return original
	}
	if original == "" {
		return receiptGate
	}
	return original + " " + receiptGate
}
