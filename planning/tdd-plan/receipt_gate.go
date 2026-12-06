// Add the receipt dependency after building the new verification row.
// This preserves the full task's original prerequisite positions and
// acceptance scope. Present the shared build-reuse instruction, so the
// task operator knows which already qualified artifact to verify.
package main

import "github.com/rabii-chaarani/syseng/planning/internal/nativequalification"

// gateFullTask makes a native full verification wait for its receipt exactly once.
func gateFullTask(full *taskRecord, receipt string) error {
	prerequisites, err := taskStrings(full, "prerequisites")
	if err != nil {
		return err
	}
	if !containsString(prerequisites, receipt) {
		prerequisites = append(prerequisites, receipt)
	}
	if err := setTaskField(full, "prerequisites", prerequisites); err != nil {
		return err
	}
	outcome, err := taskText(full, "outcome")
	if err != nil {
		return err
	}
	return setTaskField(full, "outcome", nativequalification.FullOutcome(outcome))
}
