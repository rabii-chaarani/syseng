//go:build syseng_codebasegraph && cgo && !syseng_pilot

package main

import (
	"context"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	"github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
)

const n1Root = "/private/var/db/syseng-codebasegraph-install"

// Supplied by the reviewed build. Unconfigured binaries cannot activate.
var n1Role, n1SessionDuration string

func init() { runtime.LockOSThread() }

func main() {
	lifetime, err := time.ParseDuration(n1SessionDuration)
	if err != nil || lifetime <= 0 {
		os.Exit(77)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, lifetime)
	defer cancel()
	if n1Entry(ctx, n1Role, os.Args[1:]) != nil {
		os.Exit(77)
	}
}

func n1Entry(ctx context.Context, role string, args []string) error {
	stop := n1StopAllowed(role, os.Geteuid(), os.Getegid(), args)
	if (len(args) != 0 && !stop) || ctx == nil || ctx.Err() != nil || role == "" || role != n1Role {
		return first.ErrUnverified
	}
	if _, ok := ctx.Deadline(); !ok {
		return first.ErrUnverified
	}
	var limit syscall.Rlimit
	if syscall.Setrlimit(syscall.RLIMIT_CORE, &limit) != nil {
		return first.ErrUnverified
	}
	if err := broker.CheckN1Entry(role); err != nil {
		return err
	}
	switch role {
	case "bootstrap":
		return runN1Bootstrap(ctx)
	case "installer":
		if stop {
			return n1Stop(ctx)
		}
		return runN1Installer(ctx)
	case "engineer":
		if _, err := engineerCli.EnrollN1(ctx); err != nil {
			return err
		}
		_, err := engineerCli.ReviewN1(ctx)
		return err
	case "controller":
		restart, e := pr.N1RestartMode()
		if e != nil {
			return e
		}
		if restart {
			return pr.ServeN1Renewal(ctx)
		}
		listener, err := broker.ListenN1(false)
		if err != nil {
			return err
		}
		defer listener.Close()
		if err = broker.ServeN1Enrollment(ctx, listener); err != nil {
			return err
		}
		return nil
	case "bridge":
		return n1Bridge(ctx)
	case "host", "adapter", "broker":
		return n1Participant(ctx, role)
	}
	return first.ErrUnverified
}
