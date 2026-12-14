package main

import "github.com/rabii-chaarani/syseng/planning/internal/nativequalification"

// Match the live detail view so native subtasks use the receipt-qualified
// build and profile inventory. SQLite retains the original parent outcome.
func subtaskOutcome(id, outcome string) string {
	for _, target := range nativequalification.Targets {
		if id == target.Full {
			return nativequalification.FullOutcome(outcome)
		}
	}
	return outcome
}
