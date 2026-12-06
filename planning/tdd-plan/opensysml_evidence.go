// Capture an evidence bundle only when the verification evidence directory
// is configured. Store the exact fixture hash, executable and command,
// exit status, and raw output streams. A failed native evaluation still
// provides useful evidence for reproduction. That record is produced
// before the command's presentation filters the diagnostic.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
)

// captureOpenSysMLEvidence retains the raw fixture and streams for qualification review.
func captureOpenSysMLEvidence(result opensysmlRun, source string) error {
	directory := os.Getenv("SYSENG_VERIFICATION_EVIDENCE_DIR")
	if directory == "" {
		return nil
	}
	if err := os.MkdirAll(directory, 0755); err != nil {
		return err
	}
	hash := sha256.Sum256([]byte(source))
	data := map[string]any{
		"command": result.command, "executable": absoluteExecutable(result.executable),
		"fixture": source, "fixture_sha256": hex.EncodeToString(hash[:]),
		"exit": result.exit, "stdout": result.stdout, "stderr": result.stderr,
	}
	return writeOpenSysMLEvidence(directory, data)
}

// absoluteExecutable matches the resolved path recorded by the Python evidence runner.
func absoluteExecutable(path string) string {
	if path == "" {
		return ""
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return absolute
}
