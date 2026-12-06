// The scaffold links verification cases to their owning use cases and
// retains complete descriptor records for evidence lookup. The generator
// uses the model revision here to reject mixed inputs before invoking
// the native ordering calculation. Empty case arrays are valid for plans
// that contain no case-linked work. Missing or malformed arrays prevent
// the projector from relying on incomplete acceptance input.
package main

import (
	"encoding/json"
	"fmt"
)

type scaffoldInput struct {
	revision string
	records  []json.RawMessage
	cases    map[string]caseRecord
}

type caseRecord struct {
	useCase string
	raw     json.RawMessage
}

// decodeScaffold indexes unique cases while retaining their exact JSON records.
func decodeScaffold(data []byte) (scaffoldInput, error) {
	fields, err := jsonObject(data)
	if err != nil {
		return scaffoldInput{}, fmt.Errorf("invalid verification scaffold JSON: %w", err)
	}
	revision, err := optionalJSONString(fields, "modelRevision")
	if err != nil {
		return scaffoldInput{}, err
	}
	var records []json.RawMessage
	if err := json.Unmarshal(fields["verificationTests"], &records); err != nil || records == nil {
		return scaffoldInput{}, fmt.Errorf("verification scaffold tests must be an array")
	}
	cases, err := indexCases(records)
	if err != nil {
		return scaffoldInput{}, err
	}
	return scaffoldInput{revision: revision, records: records, cases: cases}, nil
}
