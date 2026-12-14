// Run the two OpenSysML calculations against the copied model and a
// generated fixture from the projected task graph. Preserve the original
// compiler flags, including warnings as errors and disabled record caching,
// so reused compiler state cannot hide a problem in this exact input.
//
// Pass an argument vector to the executable and the SysML source on stdin.
// Track both output streams and the executable chosen by the caller.
// Qualification evidence includes the raw streams and exact command for
// inspection even if native validation fails. Capture that evidence before
// decoding the result or interpreting launch and timeout failures.
//
// Bound the subprocess by the same timeout as the prior generator.
// Launch failures have no process state and receive a distinct diagnostic.
// The output validator checks that a successful run supplied the two
// expected calculations before the plan writer receives any schedule.
package main

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
	"time"
)

const opensysmlTimeout = 60 * time.Second

type opensysmlCheck struct {
	Subject string   `json:"subject"`
	Status  string   `json:"status"`
	Lines   []string `json:"lines"`
	Values  []struct {
		Value string `json:"value"`
	} `json:"values"`
}

type opensysmlRun struct {
	stdout, stderr string
	exit           int
	command        []string
	executable     string
}

// evaluatePlan uses the existing strict calculations and records every process result.
func evaluatePlan(sysml string, files []string, source string) ([]opensysmlCheck, error) {
	args := []string{"-no-record-cache", "-warnings-as-errors", "-format", "json",
		"-calc", "SysengTDDPlan::OrderedKeys()", "-calc", "SysengTDDPlan::ParallelKeys()"}
	args = append(args, files...)
	args = append(args, "-")
	command := append([]string{sysml}, args...)
	executable, _ := exec.LookPath(sysml)
	ctx, cancel := context.WithTimeout(context.Background(), opensysmlTimeout)
	defer cancel()
	process := exec.CommandContext(ctx, sysml, args...)
	process.Stdin = strings.NewReader(source)
	var stdout, stderr bytes.Buffer
	process.Stdout, process.Stderr = &stdout, &stderr
	runErr := process.Run()
	result := opensysmlRun{stdout.String(), stderr.String(), processExit(process), command, executable}
	if err := captureOpenSysMLEvidence(result, source); err != nil {
		return nil, err
	}
	return planChecks(sysml, process.ProcessState != nil, ctx.Err(), runErr, result)
}

// processExit records -1 when the command could not create a process.
func processExit(command *exec.Cmd) int {
	if command.ProcessState == nil {
		return -1
	}
	return command.ProcessState.ExitCode()
}
