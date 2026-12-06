package main

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func revisionForModelFiles(t *testing.T, root string, files []string) string {
	t.Helper()
	hash := sha256.New()
	// Preserve traversal order because the path sequence is part of the fingerprint.
	for _, path := range files {
		addModelFileToRevision(t, root, hash, path)
	}
	return hex.EncodeToString(hash.Sum(nil))
}
