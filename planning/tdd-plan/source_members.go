// Render architecture task descriptions as data for the native calculation.
// Quote task IDs, dependency IDs, and outcome text with the SysML-compatible
// JSON string encoding so the plan preserves user punctuation and line breaks.
// Stable member order makes otherwise independent tasks reproducible.
// The native tool, rather than the renderer, calculates prerequisite
// order and readiness waves. Reject a malformed task before emitting any
// calculation source so the resulting schedule cannot omit its work.
// The caller retains the exact generated input with OpenSysML evidence.
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// nativePlanMembers encodes each task's prerequisites and observable outcome.
func nativePlanMembers(tasks map[string]*taskRecord) ([]string, error) {
	members := make([]string, 0, len(tasks))
	for _, key := range sortedTaskKeys(tasks) {
		task := tasks[key]
		prerequisites, err := taskStrings(task, "prerequisites")
		if err != nil {
			return nil, fmt.Errorf("task %s: %w", key, err)
		}
		outcome, err := taskText(task, "outcome")
		if err != nil {
			return nil, fmt.Errorf("task %s: %w", key, err)
		}
		quoted := make([]string, len(prerequisites))
		for index, value := range prerequisites {
			quoted[index] = sysmlString(value)
		}
		members = append(members, "new ImplementationTask(sourceElement = "+sysmlString(key)+
			", prerequisites = ("+strings.Join(quoted, ", ")+"), observableOutcome = "+sysmlString(outcome)+")")
	}
	return members, nil
}

// sysmlString uses the JSON string grammar accepted by SysML string literals.
func sysmlString(value string) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return `""`
	}
	return string(encoded)
}
