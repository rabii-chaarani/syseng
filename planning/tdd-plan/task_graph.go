// Task map iteration is unordered. Sort its keys when producing SysML and
// diagnostics so a stable model and scaffold give reproducible work items.
// Clone each task before rewriting its endpoints or phases. Dependency
// lists and raw ownership data on the input therefore remain available
// for another generation using different opt-in options.
//
// A dangling prerequisite would leave the native order incomplete. Detect
// it against the current projection, including generated child tasks, before
// the native tool runs. Compare full task and port contract identifiers to
// avoid treating similar qualified names as interchangeable. Endpoint names
// are split at their final qualification boundary so nested definitions can
// own a port without changing how the component subtask gets its local name.
package main

import (
	"fmt"
	"sort"
	"strings"
)

// validatePrerequisites rejects dangling task edges before schedule generation.
func validatePrerequisites(name string, prerequisites []string, tasks map[string]*taskRecord) error {
	for _, prerequisite := range prerequisites {
		if _, exists := tasks[prerequisite]; !exists {
			return fmt.Errorf("unresolved prerequisite for %s", name)
		}
	}
	return nil
}

// cloneTasks isolates transformations from the source architecture plan.
func cloneTasks(tasks map[string]*taskRecord) map[string]*taskRecord {
	copy := make(map[string]*taskRecord, len(tasks))
	for name, task := range tasks {
		copy[name] = cloneTask(task)
	}
	return copy
}

// sortedTaskKeys fixes diagnostics and generated model order across map iterations.
func sortedTaskKeys(tasks map[string]*taskRecord) []string {
	keys := make([]string, 0, len(tasks))
	for key := range tasks {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// containsString compares exact task identities instead of key substrings.
func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

// endpointParts returns the owning qualified type and final port name.
func endpointParts(value string) (string, string) {
	index := strings.LastIndex(value, "::")
	if index < 0 {
		return "", value
	}
	return value[:index], value[index+2:]
}

// sameSet compares task and contract identities without depending on map order.
func sameSet(first, second map[string]bool) bool {
	if len(first) != len(second) {
		return false
	}
	for value := range first {
		if !second[value] {
			return false
		}
	}
	return true
}
