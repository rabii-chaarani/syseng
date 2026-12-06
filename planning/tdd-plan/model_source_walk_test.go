package main

import (
	"os"
	"path/filepath"
	"testing"
)

// walkModelSourceFiles preserves component-wise traversal order for the digest.
func walkModelSourceFiles(t *testing.T, modelRoot string) []string {
	t.Helper()
	var files []string
	// WalkDir order matches Python sorted(Path) even when a sibling has a suffix.
	err := filepath.WalkDir(modelRoot, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// Only SysML definitions contribute to the model snapshot.
		if !entry.IsDir() && filepath.Ext(path) == ".sysml" {
			files = append(files, path)
		}
		return nil
	})
	// Keep traversal order; slash-string sorting misorders component/suffix paths.
	if err != nil {
		t.Fatal(err)
	}
	return files
}
