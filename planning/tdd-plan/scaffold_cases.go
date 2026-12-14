// Indexing makes ownership and lookup independent of scaffold ordering.
// Retain each raw descriptor so a generated task carries the same
// verification contract as the original record. Reject duplicate IDs
// even if both copies name the same use case; ownership needs one source
// of truth for the descriptor. Caller-selected order still controls the
// sequence of case records attached to a task.
package main

import (
	"encoding/json"
	"fmt"
)

// indexCases identifies the owning use case and preserves exact test descriptors.
func indexCases(records []json.RawMessage) (map[string]caseRecord, error) {
	cases := make(map[string]caseRecord, len(records))
	for _, raw := range records {
		entry, err := jsonObject(raw)
		if err != nil {
			return nil, fmt.Errorf("verification case must be an object")
		}
		id, err := jsonString(entry["id"], "verification case id")
		if err != nil {
			return nil, err
		}
		useCase, err := jsonString(entry["useCase"], "verification case useCase")
		if err != nil {
			return nil, err
		}
		if _, exists := cases[id]; exists {
			return nil, fmt.Errorf("the scaffold has duplicate verification case IDs")
		}
		cases[id] = caseRecord{useCase: useCase, raw: raw}
	}
	return cases, nil
}
