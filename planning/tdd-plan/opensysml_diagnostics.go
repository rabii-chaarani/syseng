// Include reported compiler diagnostics and the recent trace lines for
// a failed calculation. The trace tail gives the operator the concrete
// rule failure without flooding the error with every evaluation step.
// Prefer stderr where the compiler produced it and retain structured
// errors when it did not. The evidence capture holds the full streams,
// so the diagnostic here can focus on actionable output. If the tool
// returned no useful text, report its exit status.
package main

import (
	"fmt"
	"strings"
)

// openSysMLError retains diagnostics and the tail of failed check output.
func openSysMLError(report opensysmlReport, result opensysmlRun) string {
	var messages []string
	for _, diagnostic := range report.Diagnostics {
		messages = append(messages, diagnostic.Message)
	}
	for _, check := range report.Checks {
		if check.Status == "holds" {
			continue
		}
		start := max(0, len(check.Lines)-7)
		messages = append(messages, check.Subject+"\n"+strings.Join(check.Lines[start:], "\n"))
	}
	if result.stderr != "" {
		messages = append(messages, strings.TrimSpace(result.stderr))
	} else if len(report.Errors) > 0 && string(report.Errors) != "null" {
		messages = append(messages, string(report.Errors))
	}
	if len(messages) == 0 {
		messages = append(messages, fmt.Sprintf("OpenSysML failed with exit %d", result.exit))
	}
	return strings.Join(messages, "\n")
}
