package main

import "testing"

// modelRevision hashes the same ordered source snapshot as the plan generator.
func modelRevision(t *testing.T, root string) string {
	t.Helper()
	return revisionForModelFiles(t, root, modelSourceFiles(t, root))
}
