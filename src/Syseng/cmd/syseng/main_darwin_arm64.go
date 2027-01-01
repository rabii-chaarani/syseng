//go:build darwin && arm64

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
)

func init() {
	if len(os.Args) > 1 && os.Args[1] == engineerCli.StandaloneReviewerChildMode {
		runtime.LockOSThread()
	}
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: syseng host -config <absolute JSON>")
	}
	if entry := installedEntry(args[0]); entry != nil {
		return entry(args[1:])
	}
	switch args[0] {
	case "workspace":
		return runWorkspace(args[1:])
	case "review-standalone":
		return reviewStandalone(args[1:])
	case "host":
		return runHostCommand(args[1:])
	case "broker":
		return runBrokerChild(args[1:])
	case "provision-draft-rules":
		return runDraftRuleProvisionCommand(args[1:])
	case "adapter":
		return runAdapterChild(args[1:])
	case engineerCli.StandaloneReviewerChildMode:
		if len(args) != 1 {
			return errors.New("standalone reviewer child does not accept command-line data")
		}
		return engineerCli.RunStandaloneReviewerChild()
	default:
		return errors.New("unknown syseng command")
	}
}

func signalContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}
