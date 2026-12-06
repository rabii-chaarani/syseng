// Check the model pin at the time of completion, rather than using a
// digest computed from the process's checkout. The pinned ledger may
// refer to an earlier approved model snapshot. Use the same validation
// when interpreting a previously stored receipt record.
package nativequalification

import (
	"database/sql"
	"fmt"
)

// reviewedProof validates the pass record against the ledger's pinned model.
func reviewedProof(tx *sql.Tx, evidence string) (completionEvidence, error) {
	proof, err := parseCompletionEvidence(evidence)
	if err != nil {
		return completionEvidence{}, err
	}
	model, err := metadataValue(tx, "model_revision")
	if err != nil {
		return completionEvidence{}, fmt.Errorf("model pin: %w", err)
	}
	if !lowerSHA256(model) {
		return completionEvidence{}, fmt.Errorf("model pin is not a SHA-256 revision")
	}
	if err := validateEvidence(proof, model); err != nil {
		return completionEvidence{}, err
	}
	return proof, nil
}
