package main

import (
	"fmt"
)

func (r request) ownerFlags() error {
	switch {
	case r.task != "" && r.writes() && r.agent == "":
		return fmt.Errorf("%s requires a nonempty --agent", r.command)
	case r.command == "block" && r.reason == "":
		return fmt.Errorf("block requires a nonempty --reason")
	case r.command == "complete" && r.evidence == "":
		return fmt.Errorf("complete requires nonempty --evidence")
	}
	return nil
}
