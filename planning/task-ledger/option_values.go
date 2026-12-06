// Validate values before taking a database lock. Trimming owner and evidence
// strings preserves the legacy distinction between a supplied value and
// a whitespace-only argument. The state filter accepts the ledger's known
// states, and a mutation's syntax never carries task state or ownership.
package main

import (
	"fmt"
	"slices"
	"strings"
)

func (r *request) checkFlags(extra []string) error {
	r.agent, r.reason, r.evidence = strings.TrimSpace(r.agent), strings.TrimSpace(r.reason), strings.TrimSpace(r.evidence)
	switch {
	case len(extra) != 0:
		return fmt.Errorf("unexpected arguments %v", extra)
	case r.state != "" && !slices.Contains(states, r.state):
		return fmt.Errorf("unknown task state %q", r.state)
	case r.task != "" && r.writes() && r.agent == "":
		return fmt.Errorf("%s requires a nonempty --agent", r.command)
	case r.command == "block" && r.reason == "":
		return fmt.Errorf("block requires a nonempty --reason")
	case r.command == "complete" && r.evidence == "":
		return fmt.Errorf("complete requires nonempty --evidence")
	}
	return nil
}
