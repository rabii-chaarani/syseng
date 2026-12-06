// Decide who can request a transition before updating the row. Claiming
// is the only transition that can assign a new owner. An already pending
// task can be released safely, which preserves retry behavior when an
// earlier release committed before the caller saw its result.
//
// All other operations need the recorded owner. Keep the ownership
// check separate from evidence validation so malformed inputs and wrong
// owners each receive the appropriate error. The database transaction
// covers both checks and the eventual storage update.
package main

import "fmt"

func (r request) transition(task taskView) (taskChange, error) {
	owner := "unassigned"
	if task.Agent != nil {
		owner = *task.Agent
	}
	if r.command == "claim" {
		return r.claim(task, owner)
	}
	if r.command == "release" && task.State == "pending" {
		return taskChange{}, nil
	}
	if owner != r.agent {
		return taskChange{}, fmt.Errorf("%s is %s. Current owner is %s", task.ID, task.State, owner)
	}
	return r.ownedTransition(task)
}

func (r request) ownedTransition(task taskView) (taskChange, error) {
	switch r.command {
	case "release":
		if task.State != "claimed" && task.State != "blocked" {
			return taskChange{}, fmt.Errorf("release requires a claimed or blocked task")
		}
		return taskChange{state: "pending"}, nil
	case "block":
		return r.block(task)
	default:
		return r.complete(task)
	}
}
