package nativequalification

import (
	"encoding/json/v2"
	"fmt"
)

// parseCompletionEvidence uses the Go JSON decoder's duplicate-name rejection
// and rejects unrecognized fields so a reviewed pass has one unambiguous shape.
func parseCompletionEvidence(raw string) (completionEvidence, error) {
	var proof completionEvidence
	if err := json.Unmarshal([]byte(raw), &proof, json.RejectUnknownMembers(true)); err != nil {
		return completionEvidence{}, fmt.Errorf("evidence: %w", err)
	}
	return proof, nil
}
