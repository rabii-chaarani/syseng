// The state machine records a report only under its owner's active claim.
// Updating a blocker's reason is legitimate and repeating an exact reason
// keeps the recorded timestamp. Completion is immutable and supports an
// identical retry from its recorded owner. Native evidence validation
// happens before the state change and uses the same write transaction.
package main

import "fmt"

func (r request) block(task taskView) (taskChange, error) {
	if task.State == "blocked" && task.Blocker != nil && *task.Blocker == r.reason {
		return taskChange{}, nil
	}
	if task.State != "claimed" && task.State != "blocked" {
		return taskChange{}, fmt.Errorf("record a blocker against your active claim")
	}
	return taskChange{state: "blocked", agent: &r.agent, detail: &r.reason}, nil
}

func (r request) complete(task taskView) (taskChange, error) {
	if task.State == "completed" && task.Evidence != nil && *task.Evidence == r.evidence {
		return taskChange{}, nil
	}
	if task.State != "claimed" {
		return taskChange{}, fmt.Errorf("completion requires your active claim")
	}
	return taskChange{state: "completed", agent: &r.agent, detail: &r.evidence}, nil
}
