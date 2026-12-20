package main

import (
	"testing"

	"github.com/rabii-chaarani/syseng/planning/internal/nativequalification"
)

// fixture pins plan inputs to the current model and reviewed native case set.
func fixture(t *testing.T, root string, target nativequalification.Target, missingCase string) (map[string]any, map[string]any) {
	t.Helper()
	if len(nativequalification.Targets) == 0 || len(nativequalification.CaseIDs) == 0 {
		t.Fatal("native qualification fixtures must include platforms and approved cases")
	}
	revision := modelRevision(t, root)
	cases, ownedCases := verificationFixtures(missingCase)
	return architectureFixture(revision, target, ownedCases), scaffoldFixture(revision, cases)
}

func scaffoldFixture(revision string, cases []map[string]any) map[string]any {
	// Sharing the revision catches stale plan and scaffold snapshots.
	return map[string]any{"modelRevision": revision, "verificationTests": cases}
}
