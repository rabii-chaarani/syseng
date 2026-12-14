package main

import "testing"

func assertModelRevisionComponentOrder(t *testing.T) {
	t.Helper()
	root := t.TempDir()
	// These names collide by component: one is a directory, the other a sibling file.
	writeModelSource(t, root, "model/phase/a.sysml", "nested fixture\n")
	writeModelSource(t, root, "model/phase.sysml", "sibling fixture\n")
	// Python path ordering places the nested file before the suffix sibling.
	// The digest is fixed independently of the helper's file enumeration.
	const want = "19903b19d52645bcad2009f0732eff395f9781c099daeea5eb5c19b99b13eda4"
	if got := modelRevision(t, root); got != want {
		t.Fatalf("model revision = %s, want component-wise path order %s", got, want)
	}
}
