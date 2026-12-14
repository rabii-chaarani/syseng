// Augment the read-only show view. Claim and completion responses continue
// to use taskDetail, so the operator's existing workflow retains its reply.
package main

import (
	"database/sql"

	"github.com/rabii-chaarani/syseng/planning/internal/tasksubtasks"
)

type taskDetailWithSubtasksView struct {
	taskView
	Subtasks []tasksubtasks.Step `json:"subtasks,omitempty"`
}

func taskDetailWithSubtasks(tx *sql.Tx, id string) (taskDetailWithSubtasksView, error) {
	task, err := taskDetail(tx, id)
	if err != nil {
		return taskDetailWithSubtasksView{}, err
	}
	steps, err := taskSubtaskSteps(tx, id)
	return taskDetailWithSubtasksView{taskView: task, Subtasks: steps}, err
}
