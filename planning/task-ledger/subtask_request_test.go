package main

import "testing"

// Execute through the command transaction so a retry includes the prior commit.
func subtaskRequest(t *testing.T, r request) any {
	t.Helper()
	value, err := transact(r)
	requireSubtaskSuccess(t, err)
	return value
}

func installFixtureSubtasks(t *testing.T, database string) taskSubtasksResult {
	t.Helper()
	return subtaskRequest(t, request{database: database, command: "add-task-subtasks"}).(taskSubtasksResult)
}
