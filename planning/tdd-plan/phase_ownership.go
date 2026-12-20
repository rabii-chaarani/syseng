// A case reference and its Red owner establish different facts. Record
// every reference from the architecture while attaching the test only to
// the implementation task for the scaffold's use case. Verification tasks
// may cite the same case without creating another implementation owner.
// The projector compares both sets before adding native receipt tasks.
package main

import (
	"fmt"
)

// referencedCases checks all case references and records the source set.
func referencedCases(key string, base *taskRecord, cases map[string]caseRecord, referenced map[string]bool) ([]string, error) {
	caseIDs, err := optionalStrings(base, "verificationCases")
	if err != nil {
		return nil, fmt.Errorf("task %s: %w", key, err)
	}
	for _, id := range caseIDs {
		if _, exists := cases[id]; !exists {
			return nil, fmt.Errorf("missing verification scaffold entry for %s", key)
		}
		referenced[id] = true
	}
	return caseIDs, nil
}

// ownedCases selects this task's use case and rejects a second owner.
func ownedCases(ids []string, step string, cases map[string]caseRecord, assigned map[string]bool) ([]string, error) {
	owned := []string{}
	for _, id := range ids {
		if cases[id].useCase != step {
			continue
		}
		if assigned[id] {
			return nil, fmt.Errorf("multiple Red owners for %s", id)
		}
		owned = append(owned, id)
	}
	return owned, nil
}
