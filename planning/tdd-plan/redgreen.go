// Write the proven observation as the Red's expected behavior, separately
// from the instruction to run it before implementation. Give the Red the
// source task's setup prerequisites and its owned verification descriptors.
// The existing task ID becomes Green, so downstream references still mean
// completion of implementation at that boundary.
//
// Green carries the same test descriptors and follows its Red. Preserve
// the other architecture data on that Green instead of recreating fields
// that belong to the caller. Starting from a copied record also lets
// component splitting aggregate endpoint acceptance without overwriting
// the frozen parent Red. Scope warnings and verification records are
// handled in the phase projection before these two rows are constructed.
package main

import "fmt"

// addRedAndGreen retains unknown Green fields and limits Red data to acceptance scope.
func addRedAndGreen(tasks map[string]*taskRecord, key string, base *taskRecord, prerequisites, owned []string, cases map[string]caseRecord) error {
	group, err := taskText(base, "group")
	if err != nil {
		return err
	}
	outcome, err := taskText(base, "outcome")
	if err != nil {
		return err
	}
	model, exists := base.fields["model"]
	if !exists {
		return fmt.Errorf("task %s has no model trace", key)
	}
	tests := caseRecords(owned, cases)
	redName := key + ".red"
	red, err := newTask(map[string]any{
		"group": group, "phase": "red", "label": "Red test for " + key,
		"implementationTask": key, "expectedBehavior": outcome,
		"outcome": "Write and run focused tests for the expected behavior. Record the intended failure before implementation.",
		"model":   model, "prerequisites": prerequisites,
		"verificationCases": owned, "verificationTests": tests,
	})
	if err != nil {
		return err
	}
	green, err := greenRecord(base, redName, outcome, tests)
	if err != nil {
		return err
	}
	tasks[redName], tasks[key] = red, green
	return nil
}
