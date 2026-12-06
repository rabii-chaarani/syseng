// Project task phases in a deterministic order after validating the input
// graph. Every original row contributes a known set of prerequisites.
// The exported plan can include verification work such as component checks,
// wiring checks and integrated evidence. Those checks keep their existing
// IDs and receive their approved scaffold records. They are already
// verification tasks and need no additional Red or Green phase.
//
// An implementation task provides the observable outcome for its new Red.
// Use the original model references and prerequisites when creating that
// Red, then put implementation on the corresponding Green. The procedure
// preserves task IDs that other components already reference. Separate
// phase logic from case ownership so a verification record can cite a
// case without claiming it as a new implementation test.
//
// Track references from each row, including those for verification.
// A case can belong to only one Red owner within a projection. Match
// the owning implementation task by its use-case suffix and the scaffold's
// use-case field. Report an error when a reference lacks the necessary
// descriptor or the same case has two owners. The caller reconciles the
// two sets before adding the platform-specific receipt verification.
//
// Create records in a new result map. A validation failure can discard
// the partial projection without modifying the caller's architecture plan.
// Keep descriptor objects intact so model paths and verification links
// remain available after the plan is serialized.
package main

import "fmt"

// projectTaskPhases keeps verification steps intact and creates one Red owner per case.
func projectTaskPhases(original map[string]*taskRecord, cases map[string]caseRecord) (map[string]*taskRecord, map[string]bool, map[string]bool, error) {
	tasks := make(map[string]*taskRecord, len(original)*2)
	referenced, assigned := map[string]bool{}, map[string]bool{}
	for _, key := range sortedTaskKeys(original) {
		base := original[key]
		prerequisites, err := taskStrings(base, "prerequisites")
		if err != nil {
			return nil, nil, nil, fmt.Errorf("task %s: %w", key, err)
		}
		if err := validatePrerequisites(key, prerequisites, original); err != nil {
			return nil, nil, nil, err
		}
		caseIDs, err := referencedCases(key, base, cases, referenced)
		if err != nil {
			return nil, nil, nil, err
		}
		step := taskStep(key)
		if verificationSteps[step] {
			verification, err := verificationRecord(base, caseIDs, cases)
			if err != nil {
				return nil, nil, nil, err
			}
			tasks[key] = verification
			continue
		}
		owned, err := ownedCases(caseIDs, step, cases, assigned)
		if err != nil {
			return nil, nil, nil, err
		}
		for _, id := range owned {
			assigned[id] = true
		}
		if err := addRedAndGreen(tasks, key, base, prerequisites, owned, cases); err != nil {
			return nil, nil, nil, err
		}
	}
	return tasks, referenced, assigned, nil
}
