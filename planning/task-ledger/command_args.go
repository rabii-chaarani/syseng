package main

import (
	"fmt"
)

func (r *request) parseCommand(args []string) error {
	set := flags(r.command)
	args, err := r.configureCommand(set, args)
	if err != nil {
		return err
	}
	if err := set.Parse(args); err != nil {
		return err
	}
	// A supplied state filter must name a state, even if its value is empty.
	if r.command == "list" && r.state == "" && set.NFlag() != 0 {
		return fmt.Errorf("unknown task state %q", r.state)
	}
	return r.checkFlags(set.Args())
}
