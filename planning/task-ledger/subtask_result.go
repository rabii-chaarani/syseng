// Report coverage from the same snapshot that produced the amendment.
// Totals describe all parents and added counts describe this transaction.
package main

type taskSubtasksResult struct {
	Parents         int    `json:"parents"`
	Subtasks        int    `json:"subtasks"`
	AddedParents    int    `json:"added_parents"`
	AddedSubtasks   int    `json:"added_subtasks"`
	AmendmentSHA256 string `json:"amendment_sha256"`
}

func subtaskInstallResult(state taskSubtaskState, plan taskSubtaskAppendPlan, digest string) taskSubtasksResult {
	return taskSubtasksResult{
		Parents:         len(state.Definitions),
		Subtasks:        state.TotalSubtasks,
		AddedParents:    len(plan.Added),
		AddedSubtasks:   plan.AddedSubtasks,
		AmendmentSHA256: digest,
	}
}
