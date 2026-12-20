// Build the Red/Green graph from the approved architecture and scaffold.
// First validate ownership of existing case links. If endpoint splitting
// was requested, check aggregate acceptance after wiring dependencies
// have been assigned. Then append native receipt verification tasks using
// the same scaffold. Adding those verification nodes after projection
// preserves the original owners of the UC02 Red tests.
// Both the Go command and the compatibility entry point use this sequence.
package main

import (
	"fmt"
	"os"
	"strings"
)

var verificationSteps = map[string]bool{
	"check": true, "verify": true, "verify-wiring": true, "integrated-evidence": true,
}

// projectTasks validates Red ownership before adding native receipts or OpenSysML work.
func projectTasks(plan planInput, scaffold scaffoldInput, componentSubtasks bool) (map[string]*taskRecord, error) {
	original, subtasks, err := prepareTasks(plan, componentSubtasks)
	if err != nil {
		return nil, err
	}
	tasks, referenced, assigned, err := projectTaskPhases(original, scaffold.cases)
	if err != nil {
		return nil, err
	}
	if missing := missingCases(referenced, assigned); len(missing) > 0 {
		return nil, fmt.Errorf("no owning Red task for %s", strings.Join(missing, ", "))
	}
	if componentSubtasks {
		if err := attachSubtasks(tasks, subtasks); err != nil {
			return nil, err
		}
	}
	if err := addNativeReceipts(tasks, plan.tasks, scaffold); err != nil {
		return nil, err
	}
	if os.Getenv("SYSENG_ACCEPTANCE") == "1" {
		if plan.revision != scaffold.revision {
			return nil, fmt.Errorf("acceptance requires matching architecture and scaffold revisions")
		}
		if err := addAcceptance(tasks, plan.revision); err != nil {
			return nil, err
		}
	}
	return tasks, nil
}
