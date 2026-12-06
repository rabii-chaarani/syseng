package main

import (
	"testing"

	"github.com/rabii-chaarani/syseng/planning/internal/nativequalification"
)

// assertReceiptScope prevents a verification receipt from creating implementation work.
func assertReceiptScope(t *testing.T, run nativePlanRun) {
	t.Helper()
	if _, exists := run.plan.Tasks[run.target.Receipt+".red"]; exists {
		t.Fatal("receipt must not create Red or Green work")
	}
	if _, exists := run.plan.Tasks[nativequalification.Targets[1].Receipt]; exists {
		t.Fatal("single-platform fixture created an unrelated receipt")
	}
}
