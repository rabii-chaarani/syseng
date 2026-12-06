// Add the receipt dependency after building the new verification row.
// This preserves the full task's original prerequisite positions and
// acceptance scope. Present the shared build-reuse instruction, so the
// task operator knows which already qualified artifact to verify.
package main

import "github.com/rabii-chaarani/syseng/planning/internal/nativequalification"

// gateFullTask makes a native full verification wait for its receipt exactly once.
func gateFullTask(full *taskRecord, receipt string) error {
	prerequisites, err := full.strings("prerequisites")
	if err != nil {
		return err
	}
	if !containsString(prerequisites, receipt) {
		prerequisites = append(prerequisites, receipt)
	}
	if err := full.set("prerequisites", prerequisites); err != nil {
		return err
	}
	outcome, err := full.string("outcome")
	if err != nil {
		return err
	}
	return full.set("outcome", nativequalification.FullOutcome(outcome))
}
