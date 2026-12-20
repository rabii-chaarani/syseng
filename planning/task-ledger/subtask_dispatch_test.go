package main

import (
	"reflect"
	"testing"
)

// Coverage includes completed, pending, and unpaired parents in the shared
// fixture. Compare complete queue entries to retain state and execution rank.
func TestSubtaskAmendmentPreservesDispatch(t *testing.T) {
	database := subtaskFixture(t)
	ready := request{database: database, command: "ready"}
	before := subtaskRequest(t, ready)
	added := installFixtureSubtasks(t, database)
	if added.Parents != 13 || added.Subtasks < 26 {
		t.Fatalf("incomplete breakdown: %+v", added)
	}
	if after := subtaskRequest(t, ready); !reflect.DeepEqual(before, after) {
		t.Fatalf("dispatch changed after installation: %+v", after)
	}
}
