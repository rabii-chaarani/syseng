package main

import (
	"path/filepath"
	"runtime"
	"testing"
)

// repositoryRoot keeps fixtures independent of the directory that ran go test.
func repositoryRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate test source")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "../.."))
}
