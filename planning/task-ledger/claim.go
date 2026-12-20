// Recheck the prerequisite states inside the write transaction. The ready
// list is a snapshot and can have been read before a different agent took
// the same task. Repeating a successful claim with the same owner retains
// its original timestamp. A waiting error names all the unmet prerequisites
// in their recorded order so the coordinator can resolve the dependencies.
package main

import (
	"fmt"
	"strings"
)

func (r request) claim(task taskView, owner string) (taskChange, error) {
	if task.State == "claimed" && owner == r.agent {
		return taskChange{}, nil
	}
	if task.State != "pending" {
		return taskChange{}, fmt.Errorf("%s is %s by %s", task.ID, task.State, owner)
	}
	if waiting := waitingFor(task.Prerequisites); waiting != "" {
		return taskChange{}, fmt.Errorf("Waiting for %s", waiting)
	}
	return taskChange{state: "claimed", agent: &r.agent}, nil
}

func waitingFor(prerequisites []prerequisite) string {
	var waiting []string
	for _, dep := range prerequisites {
		if dep.State != "completed" {
			waiting = append(waiting, dep.ID)
		}
	}
	return strings.Join(waiting, ", ")
}
