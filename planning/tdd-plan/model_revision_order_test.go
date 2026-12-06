package main

import "testing"

// TestModelRevisionUsesComponentPathOrder protects parity with Python's sorted Path traversal.
func TestModelRevisionUsesComponentPathOrder(t *testing.T) {
	assertModelRevisionComponentOrder(t)
}
