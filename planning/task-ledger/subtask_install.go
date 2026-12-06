package main

import "database/sql"

// applyTaskSubtasks runs the read, verification, and append phases in one
// caller-owned transaction so failed conflicts cannot publish partial groups.
func applyTaskSubtasks(tx *sql.Tx) (taskSubtasksResult, error) {
	// The snapshot includes every current task plus all prior raw group bytes.
	state, err := readTaskSubtaskState(tx)
	if err != nil {
		return taskSubtasksResult{}, err
	}
	// Replay and scope checks complete before append performs DDL or DML.
	plan, err := planTaskSubtaskAppend(state)
	if err != nil {
		return taskSubtasksResult{}, err
	}
	digest, err := appendTaskSubtasks(tx, state, plan)
	if err != nil {
		return taskSubtasksResult{}, err
	}
	return subtaskInstallResult(state, plan, digest), nil
}
