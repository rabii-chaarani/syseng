package main

import "fmt"

// OpenSysML ordering is accepted only when every task and prerequisite is represented once.
// This check is separate from ready-batch validation because linear order and parallelism are distinct claims.
// validateOpenSysMLOrder verifies task coverage and that prerequisites always precede dependents.
// Duplicate keys reduce map cardinality and therefore fail the exact-coverage check.
// Prerequisite checks run in sorted task order so the first diagnostic is repeatable.
// Positions are one-based so a missing task cannot look like a prerequisite at position zero.
// The batch verifier separately confirms concurrent readiness and graph completion.
func validateOpenSysMLOrder(tasks map[string]*taskRecord, linear, tokens []string) ([][]string, error) {
	position := make(map[string]int, len(linear))
	for index, key := range linear {
		if _, exists := position[key]; exists {
			return nil, fmt.Errorf("OpenSysML did not return each task exactly once")
		}
		position[key] = index + 1
	}
	if len(position) != len(tasks) {
		return nil, fmt.Errorf("OpenSysML did not return each task exactly once")
	}
	for _, key := range sortedTaskKeys(tasks) {
		prerequisites, err := taskStrings(tasks[key], "prerequisites")
		if err != nil {
			return nil, err
		}
		for _, prerequisite := range prerequisites {
			if position[prerequisite] >= position[key] {
				return nil, fmt.Errorf("OpenSysML placed %s before a prerequisite", key)
			}
		}
	}
	return validateBatches(tasks, tokens)
}
