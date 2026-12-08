//go:build darwin && arm64

package broker

import (
	"bytes"
	"encoding/json"
)

func validScenarioDecisionShape(payload json.RawMessage) bool {
	fields, err := decodeEngineerReviewObject(payload, "agreed", "reviewedTerms")
	if err != nil {
		return false
	}
	switch string(bytes.TrimSpace(fields["agreed"])) {
	case "true", "false":
		return validScenarioTermsShape(fields["reviewedTerms"])
	default:
		return false
	}
}

func validScenarioTermsShape(payload json.RawMessage) bool {
	text := []string{"baseSnapshotId", "modelEntry", "overlaySnapshotId", "closureFingerprint", "boundInputs", "expectedBehaviour"}
	fields, err := decodeEngineerReviewObject(payload, append([]string{"revision", "scenario"}, text...)...)
	return err == nil && engineerReviewStringFields(fields, text) &&
		validEngineerReviewTextObject(fields["revision"], "stageName", "revisionKey", "fingerprint") &&
		validEngineerReviewTextObject(fields["scenario"], "scenarioName")
}
