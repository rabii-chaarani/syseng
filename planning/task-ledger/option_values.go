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
	case r.command == "reconcile" && len(r.expect) != 64:
		return fmt.Errorf("reconcile requires --expect from audit")
	case r.command == "delivery":
		return r.deliveryFlags()
	}
	return r.ownerFlags()
}
