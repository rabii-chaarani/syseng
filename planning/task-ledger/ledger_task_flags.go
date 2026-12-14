package main

import "flag"

func (r *request) taskFlags(set *flag.FlagSet) {
	if r.writes() {
		set.StringVar(&r.agent, "agent", "", "task owner")
	}
	if r.command == "block" {
		set.StringVar(&r.reason, "reason", "", "blocker explanation")
	}
	if r.command == "complete" {
		set.StringVar(&r.evidence, "evidence", "", "completion evidence")
		set.StringVar(&r.redEvidence, "red-evidence", "", "structured replay of historical Red")
	}
}
