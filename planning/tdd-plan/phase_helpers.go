// Keep scaffold case descriptors intact through the legacy and current
// projection commands. Case ownership is determined by the task suffix
// and the scaffold's use-case field. Sort diagnostics for reproducible
// comparisons between generated plans.
package main

import (
	"encoding/json"
	"sort"
	"strings"
)

// caseRecords reuses original descriptors so tool-specific fields survive projection.
func caseRecords(ids []string, cases map[string]caseRecord) []json.RawMessage {
	records := make([]json.RawMessage, 0, len(ids))
	for _, id := range ids {
		records = append(records, cases[id].raw)
	}
	return records
}

// optionalStrings permits legacy task rows that omitted verificationCases.
func optionalStrings(task *taskRecord, name string) ([]string, error) {
	if _, exists := task.fields[name]; !exists {
		return []string{}, nil
	}
	return taskStrings(task, name)
}

// taskStep extracts the phase-like suffix used to assign cases to a Red owner.
func taskStep(key string) string {
	if index := strings.LastIndex(key, "."); index >= 0 {
		return key[index+1:]
	}
	return key
}

// missingCases sorts unowned IDs so validation errors do not depend on map order.
func missingCases(referenced, assigned map[string]bool) []string {
	var missing []string
	for id := range referenced {
		if !assigned[id] {
			missing = append(missing, id)
		}
	}
	sort.Strings(missing)
	return missing
}
