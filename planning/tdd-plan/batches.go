package main

import (
	"encoding/json"
	"fmt"
)

// ParallelKeys emits a delimiter after every batch and a blocked token on cycles.
// Validate batches as sets later, after preserving the model's marker sequence here.
// The final delimiter is required; accepting a partial token stream could hide ready work.
// Empty batches and duplicate task names are rejected by the ready-set comparison.
// A blocked marker means OpenSysML found no ready work while tasks remain.
// Treat that marker as a cycle or invalid dependency result instead of guessing an order.
// batchesFromTokens removes the model's trailing delimiter and rejects blocked graphs.
func batchesFromTokens(tokens []string) ([][]string, error) {
	var batches [][]string
	current := []string{}
	for _, token := range tokens {
		if token == "#blocked" {
			return nil, fmt.Errorf("OpenSysML did not return complete parallel batches")
		}
		if token == "#batch" {
			batches = append(batches, current)
			current = []string{}
			continue
		}
		current = append(current, token)
	}
	if len(current) > 0 {
		return nil, fmt.Errorf("OpenSysML did not return complete parallel batches")
	}
	return batches, nil
}

// decodeCalculation reads the first JSON value from one calculation pin.
// The OpenSysML result is JSON nested inside a JSON string, so decode both layers explicitly.
// The first calculation value matches the established OpenSysML report contract.
func decodeCalculation(check opensysmlCheck, name string) ([]string, error) {
	if len(check.Values) == 0 {
		return nil, fmt.Errorf("OpenSysML omitted calculation %s", name)
	}
	var values []string
	if err := json.Unmarshal([]byte(check.Values[0].Value), &values); err != nil {
		return nil, fmt.Errorf("OpenSysML returned invalid %s: %w", name, err)
	}
	return values, nil
}

// stringSet converts ordered task names to membership for ready-batch comparison.
func stringSet(values []string) map[string]bool {
	set := make(map[string]bool, len(values))
	for _, value := range values {
		set[value] = true
	}
	return set
}
