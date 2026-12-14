package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type nativeEvidence struct {
	Fixture string   `json:"fixture"`
	Exit    int      `json:"exit"`
	Command []string `json:"command"`
}

// readNativeEvidence requires one record for the current native invocation.
func readNativeEvidence(t *testing.T, directory string) nativeEvidence {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil || len(entries) != 1 {
		t.Fatalf("expected one OpenSysML evidence file, entries=%v err=%v", entries, err)
	}
	// A single record prevents stale runs from masking this invocation.
	var evidence nativeEvidence
	data, err := os.ReadFile(filepath.Join(directory, entries[0].Name()))
	// Decode before checking fixture identity and process success.
	// Invalid JSON must fail before any evidence fields satisfy the receipt.
	if err != nil || json.Unmarshal(data, &evidence) != nil {
		t.Fatalf("invalid OpenSysML evidence: %v", err)
	}
	return evidence
}
