//go:build syseng_codebasegraph && cgo && !syseng_pilot

package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestN1RestartRetiresAfterResult(t *testing.T) {
	for _, result := range []error{nil, errors.New("missing confirmation")} {
		removed := false
		ops := n1JobOps{pending: true, inspect: func(context.Context) (bool, error) { return !removed, nil }, unload: func(context.Context) error { removed = true; return nil }, stopped: func(context.Context) bool { return removed }}
		err := ops.finish(t.Context(), time.Second, true, result)
		if !removed || !errors.Is(err, result) {
			t.Fatal("restart left job or lost original result", err)
		}
	}
}

func TestN1RetireJob(t *testing.T) {
	for _, mode := range []string{"absent", "other", "submitted", "bootout-failure", "unconfirmed", "process-remains"} {
		t.Run(mode, func(t *testing.T) {
			removed := false
			ops := n1JobOps{
				inspect: func(ctx context.Context) (bool, error) {
					if _, ok := ctx.Deadline(); !ok {
						t.Fatal("unbounded inspection")
					}
					if mode == "other" {
						return false, errors.New("foreign job")
					}
					return mode != "absent" && (!removed || mode == "unconfirmed"), nil
				},
				unload: func(ctx context.Context) error {
					if _, ok := ctx.Deadline(); !ok {
						t.Fatal("unbounded unload")
					}
					removed = true
					if mode == "bootout-failure" {
						return errors.New("failed")
					}
					return nil
				},
				stopped: func(context.Context) bool { return mode != "process-remains" },
			}
			cancelled, cancel := context.WithCancel(t.Context())
			cancel()
			err := ops.retire(cancelled, 50*time.Millisecond)
			if (err == nil) != (mode == "submitted" || mode == "absent") || removed != (mode != "absent" && mode != "other") {
				t.Fatal("incorrect retirement", removed, err)
			}
		})
	}
}

func TestN1StopRequiresPrivateInstaller(t *testing.T) {
	for _, role := range []string{"broker", "bridge", "engineer", "host", "adapter", "controller", "installer"} {
		if n1StopAllowed(role, 501, 20, []string{"--stop"}) {
			t.Fatal("desktop could stop the job", role)
		}
		if n1StopAllowed(role, 0, 0, []string{"--stop", "extra"}) {
			t.Fatal("extra arguments accepted", role)
		}
		if n1StopAllowed(role, 0, 0, []string{"--stop"}) != (role == "installer") {
			t.Fatal("wrong role", role)
		}
	}
}

func TestN1LateJobAfterAmbiguousSubmission(t *testing.T) {
	for _, delay := range []int{1, 2} {
		polls, unloads := 0, 0
		job := n1JobOps{pending: true,
			inspect: func(context.Context) (bool, error) {
				polls++
				return polls > delay && unloads == 0, nil
			},
			unload:  func(context.Context) error { unloads++; return nil },
			stopped: func(context.Context) bool { return true },
		}
		if err := job.retire(t.Context(), 300*time.Millisecond); err != nil || unloads != 1 || polls <= delay+1 {
			t.Fatalf("missing delayed job cleanup, delay=%d polls=%d unloads=%d error=%v", delay, polls, unloads, err)
		}
	}
}
