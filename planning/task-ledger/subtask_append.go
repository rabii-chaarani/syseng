package main

import "database/sql"

const taskSubtasksKey = "amendment.PlanGenerator.taskSubtasks"

// appendTaskSubtasks writes only after the snapshot has passed digest and
// scope checks; the outer transaction keeps rows and marker atomic.
func appendTaskSubtasks(tx *sql.Tx, state taskSubtaskState, plan taskSubtaskAppendPlan) (string, error) {
	if state.Marked && len(plan.Added) == 0 {
		// Exact retry is read-only because integrity planning already verified every stored byte.
		return state.StoredDigest, nil
	}
	if err := insertTaskSubtaskGroups(tx, plan.Added); err != nil {
		return "", err
	}
	return publishTaskSubtasksDigest(tx, state, plan.Added)
}
