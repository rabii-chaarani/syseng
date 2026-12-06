package main

import (
	"crypto/sha256"
	"hash"
	"os"
	"path/filepath"
	"testing"
)

func addModelFileToRevision(t *testing.T, root string, hash hash.Hash, path string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// Relative paths keep identical content in different model locations distinct.
	relative, err := filepath.Rel(root, path)
	if err != nil {
		t.Fatal(err)
	}
	// Slash paths keep fingerprints stable across host operating systems.
	hash.Write([]byte(filepath.ToSlash(relative)))
	// Delimit the path from the following file digest to avoid ambiguous inputs.
	hash.Write([]byte{0})
	fileHash := sha256.Sum256(data)
	// Content rather than metadata makes model revisions reproducible on checkout.
	hash.Write(fileHash[:])
}
