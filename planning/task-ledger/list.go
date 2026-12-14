// Build the schedule before applying the state filter. A task keeps the
// same execution rank in a filtered report and the full report, which
// lets implementers follow a dependency across different states.
//
// For dispatch, read the existing ready view in the same snapshot as the
// schedule. Its prerequisite and state predicate determines eligibility.
// Presentation then moves already-eligible Greens ahead of new Reds.
// That priority never changes which tasks are allowed to be claimed.
package main

import (
	"database/sql"
)

func taskList(tx *sql.Tx, r request) ([]taskSummary, error) {
	tasks, err := summaries(tx)
	if err != nil {
		return nil, err
	}
	rank, err := schedule(tx)
	if err != nil {
		return nil, err
	}
	if r.command == "ready" {
		ids, err := stringsByRow(tx, "SELECT id FROM ready_tasks")
		if err != nil {
			return nil, err
		}
		return readyList(tasks, ids, rank), nil
	}
	return orderedList(tasks, rank, func(t taskSummary) bool {
		return r.state == "" || r.state == t.State
	}), nil
}
