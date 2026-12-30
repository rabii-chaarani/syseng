//go:build syseng_codebasegraph && cgo && !syseng_pilot

package main

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
)

type n1JobOps struct {
	pending bool
	inspect func(context.Context) (bool, error)
	unload  func(context.Context) error
	stopped func(context.Context) bool
}

func n1InspectJob(ctx context.Context) (bool, error) {
	const target = "system/" + pr.N1JobLabel
	cmd := exec.CommandContext(ctx, "/bin/launchctl", "print", target)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C"}
	output, err := cmd.CombinedOutput()
	text := string(output)
	if err != nil {
		if ctx.Err() == nil && strings.Contains(text, "Could not find service \""+pr.N1JobLabel+"\" in domain for system") {
			return false, nil
		}
		return false, first.ErrUnverified
	}
	if !strings.HasPrefix(text, target+" = {\n") || !strings.Contains(text, "\n\tpath = "+n1Root+"/job.plist\n") || !strings.Contains(text, "\n\tprogram = "+n1Root+"/bootstrap\n") {
		return false, first.ErrUnverified
	}
	return true, nil
}

func n1ChildrenStopped(ctx context.Context) bool {
	cmd := exec.CommandContext(ctx, "/bin/ps", "-axo", "comm=")
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C"}
	data, err := cmd.Output()
	if err != nil || len(data) == 0 {
		return false
	}
	for line := range strings.SplitSeq(string(data), "\n") {
		switch strings.TrimSpace(line) {
		case n1Root + "/controller", n1Root + "/bootstrap", n1Root + "/broker", n1Root + "/adapter", n1Root + "/host":
			return false
		}
	}
	return true
}

func n1ManagedJob() n1JobOps {
	return n1JobOps{inspect: n1InspectJob, stopped: n1ChildrenStopped, unload: func(ctx context.Context) error {
		return n1LaunchControl(ctx, "bootout", n1Root+"/job.plist")
	}}
}

// A timeout while submitting the job is an unknown result. Check the
// exact system label and pinned file before unloading, then verify absence.
func (ops n1JobOps) retire(parent context.Context, bound time.Duration) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), bound)
	defer cancel()
	tick := time.NewTicker(25 * time.Millisecond)
	defer tick.Stop()
	var unloadErr error
	unloaded := false
	for {
		active, e := ops.inspect(ctx)
		if e != nil {
			return errors.Join(unloadErr, e)
		}
		if active && !unloaded {
			unloadErr = ops.unload(ctx)
			unloaded = true
			continue
		}
		if !active && (!ops.pending || unloaded) && ops.stopped(ctx) {
			// Recheck after observing the processes, including a late submission.
			active, e = ops.inspect(ctx)
			if e != nil {
				return errors.Join(unloadErr, e)
			}
			if !active {
				return unloadErr
			}
			if !unloaded {
				continue
			}
		}
		select {
		case <-ctx.Done():
			return errors.Join(unloadErr, ctx.Err())
		case <-tick.C:
		}
	}
}

func n1StopAllowed(role string, uid, gid int, args []string) bool {
	return role == "installer" && uid == 0 && gid == 0 && len(args) == 1 && args[0] == "--stop"
}

// The administrator can stop the exact job without removing any Records,
// enrollment or authority file. This path cannot issue a launch grant.
func n1Stop(ctx context.Context) error {
	bound, err := time.ParseDuration(n1InvocationDuration)
	if err != nil || bound <= 0 || pr.CheckN1JobImage(n1JobDigest) != nil {
		return first.ErrUnverified
	}
	return n1ManagedJob().retire(ctx, bound)
}
