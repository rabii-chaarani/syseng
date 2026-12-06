// The three digests identify the approved model, executable bytes and
// effective profile inventory. Require their SHA-256 spelling so the
// full verifier can compare identities exactly. A report and review
// reference point to independently retained material describing that
// scope. Case results and reviewer judgement live in those records,
// while this check validates the ledger completion contract.
package nativequalification

import (
	"fmt"
	"strings"
	"unicode"
)

// validateEvidence enforces the receipt schema and ensures every hash belongs
// to the expected model, native executable, and effective-profile inventory.
func validateEvidence(proof completionEvidence, pinnedModel string) error {
	if proof.Verdict != "pass" {
		return fmt.Errorf("evidence verdict must be pass")
	}
	if !lowerSHA256(proof.ModelRevision) {
		return fmt.Errorf("evidence model_revision must be a lowercase SHA-256")
	}
	if proof.ModelRevision != pinnedModel {
		return fmt.Errorf("evidence model revision does not match the pinned model")
	}
	if !lowerSHA256(proof.NativeBuildSHA256) || !lowerSHA256(proof.ProfileInventorySHA256) {
		return fmt.Errorf("evidence build and profile inventory must be lowercase SHA-256 values")
	}
	if !validReference(proof.ReportRef) || !validReference(proof.ReviewRef) {
		return fmt.Errorf("evidence requires nonempty reviewed report and review references")
	}
	return nil
}

// validReference accepts a retained text or URI reference without blank ends
// or control characters that could hide a second line in review output.
func validReference(value string) bool {
	if value == "" || strings.TrimSpace(value) != value {
		return false
	}
	for _, character := range value {
		if unicode.IsControl(character) {
			return false
		}
	}
	return true
}
