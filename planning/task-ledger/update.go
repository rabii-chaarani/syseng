// Load task state and decide the requested transition after SQLite grants
// the write lock. Evidence validation happens before any state, owner, or
// timestamp changes. A stale client or mismatched qualification artifact
// therefore leaves the stored task as it was.
//
// An empty transition represents an idempotent retry. Native completion
// still checks its evidence and receipt dependency on this path, so the
// same request cannot turn an old unchecked completion into a reviewed
// one. A real transition records the UTC timestamp and returns the same
// task view an implementer would obtain from show. The command runner
// commits before exposing that view to the caller.
package main

import (
	"database/sql"
	"time"

	"github.com/rabii-chaarani/syseng/planning/internal/nativequalification"
)

func (r request) update(tx *sql.Tx) (taskView, error) {
	task, err := taskDetail(tx, r.task)
	if err != nil {
		return task, err
	}
	change, err := r.transition(task)
	if err != nil {
		return task, err
	}
	if r.command == "complete" {
		if err := nativequalification.ValidateCompletion(tx, r.task, r.evidence); err != nil {
			return task, err
		}
	}
	if change.state == "" {
		return task, nil
	}
	return commitChange(tx, r.task, change)
}

type taskChange struct {
	state  string
	agent  *string
	detail *string
}

func commitChange(tx *sql.Tx, id string, change taskChange) (taskView, error) {
	stamp := time.Now().UTC().Format("2006-01-02T15:04:05-07:00")
	if _, err := tx.Exec("UPDATE tasks SET state=?,agent=?,detail=?,updated_at=? WHERE id=?",
		change.state, change.agent, change.detail, stamp, id); err != nil {
		return taskView{}, err
	}
	return taskDetail(tx, id)
}
