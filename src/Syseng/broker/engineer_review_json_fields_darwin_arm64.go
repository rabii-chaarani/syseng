//go:build darwin && arm64

package broker

import (
	"bytes"
	"encoding/json"
)

func hasRequiredEngineerReviewFields(fields map[string]json.RawMessage, keys []string) bool {
	for _, key := range keys {
		if _, present := fields[key]; !present {
			return false
		}
	}
	return true
}

func validEngineerReviewTextObject(payload json.RawMessage, names ...string) bool {
	fields, err := decodeExactUnixObject(payload, names...)
	return err == nil && engineerReviewStringFields(fields, names)
}

func engineerReviewStringFields(fields map[string]json.RawMessage, names []string) bool {
	for _, key := range names {
		if !bytes.HasPrefix(bytes.TrimSpace(fields[key]), []byte{'"'}) {
			return false
		}
	}
	return true
}

func validEngineerReviewFinalConfirmationShape(payload json.RawMessage) bool {
	names := []string{"architectureReviewed", "expectedBehaviourConfirmed", "simplicityConfirmed"}
	fields, err := decodeExactUnixObject(payload, names...)
	if err != nil {
		return false
	}
	for _, name := range names {
		value := string(bytes.TrimSpace(fields[name]))
		if value != "true" && value != "false" {
			return false
		}
	}
	return true
}
