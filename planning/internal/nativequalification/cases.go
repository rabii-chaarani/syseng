// Select receipt cases from the verification scaffold tied to the approved
// model. Keep the original case objects, including their source references
// and verification links, so a generated task can point to the same approved
// criteria as the implementation owner. Selection adds a verification task
// and does not create another Red owner.
//
// Return cases in their approved order regardless of the scaffold's export
// order. An unrelated case cannot substitute for a missing receipt case.
// Reject repeated required IDs because different descriptors for one ID
// would make the proof ambiguous. The live amendment uses the same
// selection function on the Planning Red's stored scaffold, so both the
// generated plan and the shared ledger attach equivalent case definitions.
package nativequalification

import (
	"encoding/json"
	"fmt"
)

// SelectCases returns the required UC02 cases exactly once and keeps each raw
// descriptor intact so fields beyond the identity remain available to callers.
func SelectCases(records []json.RawMessage) ([]json.RawMessage, error) {
	required := make(map[string]bool, len(CaseIDs))
	for _, id := range CaseIDs {
		required[id] = true
	}
	selected := make([]json.RawMessage, 0, len(CaseIDs))
	seen := make(map[string]bool, len(CaseIDs))
	for _, record := range records {
		id, useCase, err := descriptorIdentity(record)
		if err != nil {
			return nil, err
		}
		if !required[id] {
			continue
		}
		if seen[id] {
			return nil, fmt.Errorf("duplicate verification case %s", id)
		}
		if useCase != "UC02" {
			return nil, fmt.Errorf("verification case %s must belong to UC02", id)
		}
		seen[id] = true
		selected = append(selected, record)
	}
	for _, id := range CaseIDs {
		if !seen[id] {
			return nil, fmt.Errorf("missing UC02 verification case %s", id)
		}
	}
	return selected, nil
}
