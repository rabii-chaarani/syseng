// The selected receipt cases must be linked on the owning Planning Red.
// That link is a separate record from the scaffold descriptor, so validate
// both inputs. Only the approved receipt IDs enter the new task records.
// Extra use-case cases stay attached to their original owner. A duplicate
// required link leaves more than one candidate for the same approved
// case and is rejected before any new rows can be inserted.
// Keep the approved case sequence when encoding the model references.
package nativequalification

import (
	"encoding/json"
	"fmt"
)

// requiredCaseIDs checks the pinned case list independently from its test
// descriptors so an omitted model link cannot be hidden by a complete fixture.
func requiredCaseIDs(raw string) ([]string, error) {
	var ids []string
	if err := json.Unmarshal([]byte(raw), &ids); err != nil {
		return nil, fmt.Errorf("native qualification conflict: invalid pinned UC02 verification cases: %w", err)
	}
	required := make(map[string]bool, len(CaseIDs))
	seen := make(map[string]bool, len(CaseIDs))
	for _, id := range CaseIDs {
		required[id] = true
	}
	for _, id := range ids {
		if !required[id] {
			continue
		}
		if seen[id] {
			return nil, fmt.Errorf("native qualification conflict: duplicate pinned verification case %s", id)
		}
		seen[id] = true
	}
	for _, id := range CaseIDs {
		if !seen[id] {
			return nil, fmt.Errorf("native qualification conflict: missing pinned verification case %s", id)
		}
	}
	return append([]string(nil), CaseIDs...), nil
}
