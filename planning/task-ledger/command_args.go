// Task commands conventionally put the ID first, followed by owner and
// evidence flags. Provide FlagSet with only the options so these commands
// also accept options that appear before the task ID. A free-form evidence
// string remains one value, including when it contains punctuation.
//
// Define each command's options here so state filters and task evidence are
// only accepted where they are meaningful. The ownership checks themselves
// run after the database transaction begins. Help and syntax failures
// return before opening the ledger, which also allows inspecting usage
// from a worktree that has no local SQLite file.
//
// A blank task argument and surplus positional arguments are usage errors.
// Clearing or replacing an existing claim always goes through a named
// mutation command with an explicit owner. Each option has the same spelling
// for the direct Go executable and the compatibility launcher.
package main

import (
	"flag"
	"fmt"
)

func (r *request) parseCommand(args []string) error {
	set := flags(r.command)
	switch r.command {
	case "audit", "reconcile":
		set.StringVar(&r.approvedRoot, "approved-root", "", "checkout matching the original approved model digest")
		set.StringVar(&r.root, "root", "", "authoritative checkout")
		if r.command == "reconcile" {
			set.StringVar(&r.expect, "expect", "", "audit revision")
		}
	case "delivery":
		if len(args) == 0 {
			return fmt.Errorf("supply draft, merge or release")
		}
		r.stage, args = args[0], args[1:]
		set.StringVar(&r.task, "task", "", "scope")
		set.StringVar(&r.head, "head", "", "candidate commit")
		set.StringVar(&r.base, "base", "", "base commit")
		set.StringVar(&r.evidence, "evidence", "", "JSON receipt")
	case "session", "ready", "status", receiptAmendment, taskSubtasksAmendment:
	case "list":
		set.StringVar(&r.state, "state", "", "task state")
	default:
		if !r.writes() && r.command != "show" {
			return fmt.Errorf("unknown command %q", r.command)
		}
		var err error
		r.task, args, err = takeTask(r.command, args)
		if err != nil {
			return err
		}
		r.taskFlags(set)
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
