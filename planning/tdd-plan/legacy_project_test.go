package main

import (
	"testing"
)

// TestProjectWithoutPlatformVerifierKeepsLegacyTasks ensures old project
// payloads still produce their established work without native receipts.
func TestProjectWithoutPlatformVerifierKeepsLegacyTasks(t *testing.T) {
	assertLegacyProjectTasks(t, runLegacyProject(t))
}
