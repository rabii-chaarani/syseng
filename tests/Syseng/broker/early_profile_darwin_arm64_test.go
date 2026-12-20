package broker_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	ports "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	cli "github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
	"golang.org/x/sys/unix"
)

var earlyEngineer = api.AuthenticatedCaller{PrincipalId: "engineer-317", ProjectId: "project-317", Role: api.CallerRoleEngineer}

// A separate process runs the real CLI adapter. The supervisor enrolls its
// identity independently before releasing the start barrier.
func TestEarlyProfileClient(t *testing.T) {
	socket := os.Getenv("SYSENG_TEST_EARLY_PEER")
	if socket == "" {
		return
	}
	if _, err := io.ReadFull(os.Stdin, make([]byte, 1)); err != nil {
		t.Fatal(err)
	}
	req := uc01IngressRequest
	args := []string{"simulate-early", "--stage", req.Revision.StageName, "--revision", req.Revision.RevisionKey, "--fingerprint", req.Revision.Fingerprint, "--scenario", req.ScenarioId}
	var out bytes.Buffer
	if err := cli.RunUnixEarlySimulation(t.Context(), args, socket, &out); err != nil {
		if os.Getenv("SYSENG_TEST_EXPECT_REFUSAL") != "yes" || out.Len() != 0 {
			t.Fatal(err)
		}
		return
	}
	if os.Getenv("SYSENG_TEST_EXPECT_REFUSAL") == "yes" {
		t.Fatal("unexpected access")
	}
	if _, err := os.Stdout.Write(out.Bytes()); err != nil {
		t.Fatal(err)
	}
}

type earlyProfile struct {
	pid     int
	revoked atomic.Bool
	checks  atomic.Int32
}

func (p *earlyProfile) resolve(ctx context.Context, conn *net.UnixConn) (api.AuthenticatedCaller, error) {
	raw, err := conn.SyscallConn()
	if err != nil {
		return api.AuthenticatedCaller{}, err
	}
	var pid int
	var cred *unix.Xucred
	var failure error
	err = raw.Control(func(fd uintptr) {
		pid, failure = unix.GetsockoptInt(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERPID)
		if failure == nil {
			cred, failure = unix.GetsockoptXucred(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
		}
	})
	p.checks.Add(1)
	if err != nil || failure != nil || pid != p.pid || cred == nil || cred.Uid != uint32(os.Geteuid()) || p.revoked.Load() || ctx.Err() != nil {
		return api.AuthenticatedCaller{}, errors.New("outside protected engineer profile")
	}
	return earlyEngineer, nil
}

func runEarlyProfile(t *testing.T, ctx context.Context, h broker.UnixHandlers, profile *earlyProfile, control string) api.EarlySimulationReply {
	t.Helper()
	dir, err := os.MkdirTemp("/private/tmp", "early-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	socket := filepath.Join(dir, "s")
	child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestEarlyProfileClient$")
	child.Env = append(os.Environ(), "SYSENG_TEST_EARLY_PEER="+socket)
	if control != "" {
		child.Env = append(child.Env, "SYSENG_TEST_EXPECT_REFUSAL=yes")
	}
	var stdout bytes.Buffer
	child.Stdout, child.Stderr = &stdout, &stdout
	start, err := child.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = child.Start(); err != nil {
		t.Fatal(err)
	}
	profile.pid = child.Process.Pid
	if control == "wrong-peer" {
		profile.pid++
	}
	serve, stop := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- broker.ServeUnix(serve, socket, profile.resolve, h) }()
	defer func() {
		stop()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Errorf("socket shutdown: %v", err)
		}
		if child.ProcessState == nil {
			_ = child.Process.Kill()
			_ = child.Wait()
		}
	}()
	waitForSocket(t, ctx, socket)
	if _, err = start.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}
	_ = start.Close()
	if err = child.Wait(); err != nil {
		t.Fatalf("CLI: %v %s", err, stdout.Bytes())
	}
	if profile.checks.Load() == 0 {
		t.Fatal("missing peer observation")
	}
	t.Logf("peer pid=%d uid=%d enrolled=%d checks=%d control=%q", child.Process.Pid, os.Geteuid(), profile.pid, profile.checks.Load(), control)
	var reply api.EarlySimulationReply
	if control == "" {
		if err = json.NewDecoder(&stdout).Decode(&reply); err != nil {
			t.Fatal(err)
		}
	}
	return reply
}

func TestEarlyProfileReadiness(t *testing.T) {
	for _, control := range []string{"disabled", "wrong-peer", ""} {
		t.Run(control+"-profile", func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			lanes := broker.NewConnections()
			var h broker.UnixHandlers
			if control != "disabled" {
				if err := h.EnableEarlySimulation(earlyEngineer.ProjectId, lanes.SysengBrokerGatewayDesign); err != nil {
					t.Fatal(err)
				}
			}
			seen := make(chan ports.WorkflowDispatch, 1)
			go earlyReadinessPeer(ctx, lanes.SysengBrokerDesignControlWork, seen)
			reply := runEarlyProfile(t, ctx, h, &earlyProfile{}, control)
			if control != "" {
				if len(seen) != 0 {
					t.Fatal("refusal dispatched")
				}
				return
			}
			d := <-seen
			req := uc01IngressRequest
			want := ports.UC01EarlyTarget{AttemptId: d.InvocationId, Revision: req.Revision, ScenarioId: req.ScenarioId}
			if d.Caller != earlyEngineer || d.Request != req || d.InvocationId == "" || reply.Target != want || reply.Outcome != api.UC01OutcomeUnavailable || reply.Started != nil || reply.EarlyEvidence != nil {
				t.Fatal(d, reply)
			}
			t.Logf("admitted operation=simulate-early caller=%+v target=%+v", d.Caller, want)
		})
	}
}

func earlyReadinessPeer(ctx context.Context, p ports.WorkflowDispatchPort, seen chan<- ports.WorkflowDispatch) {
	select {
	case <-ctx.Done():
		return
	case d := <-p.Dispatch:
		seen <- d
		req := uc01IngressRequest
		reply := api.EarlySimulationReply{Target: ports.UC01EarlyTarget{AttemptId: d.InvocationId, Revision: req.Revision, ScenarioId: req.ScenarioId}, Outcome: api.UC01OutcomeUnavailable, Reason: "readiness only"}
		select {
		case <-ctx.Done():
		case p.Staged <- &ports.StagedWorkflowResult{Reply: reply}:
		}
	}
}
