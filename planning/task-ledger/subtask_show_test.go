package main

import (
	"reflect"
	"testing"
)

// The worker is already complete in this fixture. A new breakdown exposes
// both reviewed responsibilities under the exact historical task and evidence.
// Comparing the parent view also covers the recorded model and plan pins.
func TestShowSubtasksPreservesRecordedParent(t *testing.T) {
	database := subtaskFixture(t)
	req := request{database: database, command: "show", task: "WindowsX64.worker"}
	before := subtaskRequest(t, req).(taskDetailWithSubtasksView)
	installFixtureSubtasks(t, database)
	after := subtaskRequest(t, req).(taskDetailWithSubtasksView)
	if len(before.Subtasks) != 0 || len(after.Subtasks) != 2 {
		t.Fatalf("unexpected subtask coverage: before=%+v after=%+v", before.Subtasks, after.Subtasks)
	}
	if !reflect.DeepEqual(before.taskView, after.taskView) {
		t.Fatal("the amendment changed the worker's recorded task")
	}
}
