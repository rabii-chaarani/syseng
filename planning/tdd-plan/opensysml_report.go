// Decode the native report before interpreting task data. Empty stdout and
// unparseable JSON indicate a broken or failing compiler invocation rather
// than an empty plan. Keep failure diagnostics separate from validation
// of the two returned schedule calculations.
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type opensysmlReport struct {
	Checks      []opensysmlCheck `json:"checks"`
	Diagnostics []struct {
		Message string `json:"message"`
	} `json:"diagnostics"`
	Errors json.RawMessage `json:"errors"`
}

// decodeOpenSysMLReport distinguishes an empty launch from malformed compiler JSON.
func decodeOpenSysMLReport(result opensysmlRun) (opensysmlReport, error) {
	var report opensysmlReport
	if strings.TrimSpace(result.stdout) == "" {
		return report, fmt.Errorf("OpenSysML returned empty JSON output: %s", strings.TrimSpace(result.stderr))
	}
	if err := json.Unmarshal([]byte(result.stdout), &report); err != nil {
		return report, fmt.Errorf("OpenSysML returned invalid JSON: %w", err)
	}
	return report, nil
}

// hasOpenSysMLFailures treats diagnostics and non-holding checks as fatal.
func hasOpenSysMLFailures(report opensysmlReport) bool {
	if len(report.Diagnostics) > 0 {
		return true
	}
	for _, check := range report.Checks {
		if check.Status != "holds" {
			return true
		}
	}
	return false
}
