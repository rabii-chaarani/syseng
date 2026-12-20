package main

import (
	"fmt"
)

type taskSubtaskAppendPlan struct {
	// Added stays in source order for stable insertion and result accounting.
	Added []taskSubtasksEntry
	// Reuse the count from generation instead of walking groups again after validation.
	AddedSubtasks int
}

// planTaskSubtaskAppend authenticates every old byte and rederived scope
// before producing a write plan for parent IDs that were absent before.
func planTaskSubtaskAppend(state taskSubtaskState) (taskSubtaskAppendPlan, error) {
	if state.Marked {
		// Metadata stores one digest, so pin changes and raw-byte edits share a conflict path.
		// New parent groups are not part of the prior digest until this append is accepted.
		// Comparing all rows here also detects removal of a group for any parent.
		if !validTaskSubtasksDigest(state.StoredDigest) {
			return taskSubtaskAppendPlan{}, fmt.Errorf("task subtasks conflict: digest marker is corrupt")
		}
		digest, err := taskSubtasksDigest(state.Pins, state.Entries)
		if err != nil {
			return taskSubtaskAppendPlan{}, err
		}
		if digest != state.StoredDigest {
			return taskSubtaskAppendPlan{}, fmt.Errorf("task subtasks conflict: stored digest diverged (groups or pins changed)")
		}
	}
	// Loading rejects table-without-marker states, so unmarked input has no prior groups to authenticate.
	// Byte authentication precedes scope comparison so equivalent-JSON edits also fail.
	if err := verifyTaskSubtaskScopes(state.Entries, state.Definitions); err != nil {
		return taskSubtaskAppendPlan{}, err
	}
	// Only a fully authenticated snapshot reaches the first write operation.
	// Progress fields are absent from regenerated definitions, so legitimate claims preserve the group.
	return newTaskSubtaskAppendPlan(state), nil
}

// verifyTaskSubtaskScopes rederives every persisted group from its parent row.
func verifyTaskSubtaskScopes(entries []taskSubtasksEntry, definitions map[string]string) error {
	for _, entry := range entries {
		expected, exists := definitions[entry.TaskID]
		if !exists {
			// A group cannot outlive the source task definition that originally owned it.
			return fmt.Errorf("task subtasks conflict: stored group references unknown parent %s", entry.TaskID)
		}
		// Canonical definitions match byte-for-byte, even if changed JSON decodes equivalently.
		// Checking both key and body prevents a valid group from being reassigned to another task.
		if entry.Definition != expected {
			return fmt.Errorf("task subtasks conflict: stored group for %s diverges from its recorded scope", entry.TaskID)
		}
	}
	return nil
}

// newTaskSubtaskAppendPlan adds only parents that were not authenticated above.
func newTaskSubtaskAppendPlan(state taskSubtaskState) taskSubtaskAppendPlan {
	// Unknown stored IDs were rejected above, so this set defines the append boundary.
	seen := make(map[string]struct{}, len(state.Entries))
	for _, entry := range state.Entries {
		seen[entry.TaskID] = struct{}{}
	}
	// The scope check established that every stored ID exists in the recorded source set.
	// The primary-key table makes this lookup set sufficient to detect all already-installed parents.
	plan := taskSubtaskAppendPlan{Added: make([]taskSubtasksEntry, 0)}
	for _, source := range state.Sources {
		if _, exists := seen[source.ID]; exists {
			// Existing groups retain their original definition when the parent later progresses.
			continue
		}
		// Keep task order for reproducible row insertion; the digest sorts IDs independently.
		plan.Added = append(plan.Added, taskSubtasksEntry{TaskID: source.ID, Definition: state.Definitions[source.ID]})
		plan.AddedSubtasks += len(state.Groups[source.ID])
	}
	return plan
}
