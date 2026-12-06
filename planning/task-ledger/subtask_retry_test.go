package main

import "testing"

// Reopen the transaction on retry to test the persisted amendment marker.
func TestSubtaskAmendmentRetry(t *testing.T) {
	database := subtaskFixture(t)
	added := installFixtureSubtasks(t, database)
	retry := installFixtureSubtasks(t, database)
	if retry.AddedParents != 0 || retry.AddedSubtasks != 0 || retry.AmendmentSHA256 != added.AmendmentSHA256 {
		t.Fatalf("unexpected retry: %+v", retry)
	}
}
