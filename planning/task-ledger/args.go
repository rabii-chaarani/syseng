// Accept one command after optional database selection. The default path assumes
// the command is launched from the checkout that owns the ledger. A linked
// worktree can use its own executable with the shared absolute database path.
//
// Keep the mutation set in one place. It selects both the flag contract and
// the database access mode, so a new write command cannot accidentally open
// the database through a read transaction. The Python launcher selects the
// database before forwarding the original arguments to this parser.
package main

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"slices"
)

const usage = `Usage: ledger [--db PATH] COMMAND

  audit --root PATH               Preview reconciliation and print revision
  reconcile --root PATH --expect REV  Apply exactly the previewed revision
  session                         Reconcile the installed plan before dispatch
  resume TASK --agent ID          Check whether the current owner can continue
  delivery STAGE --task ID --head SHA --base SHA --evidence JSON
  status                          Show plan pins and task counts
  list [--state STATE]            Show current prerequisite order
  ready                           Show tasks eligible for claim
  show TASK                       Show prerequisites and evidence
  claim TASK --agent ID
  block TASK --agent ID --reason TEXT
  release TASK --agent ID
  complete TASK --agent ID --evidence TEXT [--red-evidence JSON]
  add-native-receipt-checks        Install the native qualification amendment
  add-task-subtasks                Install generated subtasks for recorded tasks`

const receiptAmendment = "add-native-receipt-checks"
const taskSubtasksAmendment = "add-task-subtasks"

var states = []string{"pending", "claimed", "blocked", "completed"}

type request struct {
	database, command, task, state, agent, reason, evidence    string
	approvedRoot, root, expect, stage, head, base, redEvidence string
}

func (r request) writes() bool {
	return slices.Contains([]string{"audit", "reconcile", "session", "resume", "delivery", "claim", "block", "release", "complete", receiptAmendment, taskSubtasksAmendment}, r.command)
}

func flags(name string) *flag.FlagSet {
	set := flag.NewFlagSet(name, flag.ContinueOnError)
	set.SetOutput(io.Discard)
	return set
}

func parseArgs(args []string) (r request, err error) {
	global := flags("ledger")
	global.StringVar(&r.database, "db", filepath.Join("planning", "task-ledger", "syseng-tasks.sqlite3"), "ledger path")
	if err := global.Parse(args); err != nil {
		return r, err
	}
	args = global.Args()
	if len(args) == 0 {
		return r, fmt.Errorf("supply a command. Use --help for usage")
	}
	r.command, args = args[0], args[1:]
	err = r.parseCommand(args)
	return r, err
}
