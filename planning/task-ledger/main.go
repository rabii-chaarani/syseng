// Command task-ledger coordinates work in the shared Syseng ledger.
//
// Commands print JSON after SQLite commits so the output can be used as
// a receipt by a caller or coordinator. Usage errors and failed operations
// have different exit codes and report diagnostics on standard error.
// A successful help request works without opening or locating a database.
// The command implementation is the same for the direct executable and
// the existing launcher used by worktrees and agents.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
)

func main() {
	request, err := parseArgs(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stdout, usage)
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ledger:", err)
		os.Exit(2)
	}
	result, err := transact(request)
	if err == nil {
		output := json.NewEncoder(os.Stdout)
		output.SetIndent("", "  ")
		err = output.Encode(result)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ledger:", err)
		os.Exit(1)
	}
}
