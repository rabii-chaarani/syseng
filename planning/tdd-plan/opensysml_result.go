// A native invocation can fail before launching, exceed its deadline,
// or exit without a usable report. Distinguish those causes before
// turning a valid report into task calculations. The caller has already
// captured the raw invocation evidence. A successful result requires
// both ordering values, since the plan publishes a serial and a batch view.
package main

import (
	"context"
	"fmt"
)

// planChecks converts a captured native result into two validated calculations.
func planChecks(sysml string, started bool, contextError, runErr error, result opensysmlRun) ([]opensysmlCheck, error) {
	if contextError == context.DeadlineExceeded {
		return nil, fmt.Errorf("OpenSysML timed out after %s: %s", opensysmlTimeout, sysml)
	}
	if !started {
		return nil, fmt.Errorf("start OpenSysML: %w", runErr)
	}
	report, err := decodeOpenSysMLReport(result)
	if err != nil {
		return nil, err
	}
	if runErr != nil || result.exit != 0 || hasOpenSysMLFailures(report) {
		return nil, fmt.Errorf("%s", openSysMLError(report, result))
	}
	if len(report.Checks) != 2 || len(report.Checks[0].Values) == 0 || len(report.Checks[1].Values) == 0 {
		return nil, fmt.Errorf("OpenSysML did not return both task calculations")
	}
	return report.Checks, nil
}
