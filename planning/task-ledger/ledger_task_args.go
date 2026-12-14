package main

import (
	"flag"
	"fmt"
)

func (r *request) configureTask(set *flag.FlagSet, args []string) ([]string, error) {
	switch r.command {
	case "session", "ready", "status", receiptAmendment, taskSubtasksAmendment:
	case "list":
		set.StringVar(&r.state, "state", "", "task state")
	default:
		if !r.writes() && r.command != "show" {
			return nil, fmt.Errorf("unknown command %q", r.command)
		}
		var err error
		r.task, args, err = takeTask(r.command, args)
		if err != nil {
			return nil, err
		}
		r.taskFlags(set)
	}
	return args, nil
}
