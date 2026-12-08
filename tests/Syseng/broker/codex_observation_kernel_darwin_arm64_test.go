//go:build darwin && arm64

package broker_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"golang.org/x/sys/unix"
)

const codexObservationFixtureSocket = "SYSENG_CODEX_OBSERVATION_FIXTURE_SOCKET"

func TestCodexObservationKernelCredentialControl(t *testing.T) {
	var calls atomic.Int32
	fixture := startCodexObservationSocket(t, broker.UnixHandlers{
		HostObservation: func(_ context.Context, caller contracts.AuthenticatedCaller, _ json.RawMessage) (json.RawMessage, error) {
			if caller != fixtureObservedCaller() {
				return nil, errors.New("test fixture received an identity from outside its native binding")
			}
			calls.Add(1)
			return json.RawMessage(`{"credentialControl":true}`), nil
		},
	})
	payload := json.RawMessage(`{"attemptId":"credential-control","profileId":"fixture-codex","operation":"verify","actualRoute":"native"}`)
	denied := fixture.startPeer(t, false, payload)
	reply := denied.reply(t)
	if reply.Error == "" || len(reply.Payload) > 0 || calls.Load() != 0 {
		t.Fatalf("same-UID non-observer reached the handler: %+v, calls=%d", reply, calls.Load())
	}
	allowed := fixture.startPeer(t, true, payload)
	reply = allowed.reply(t)
	if reply.Error != "" || !bytes.Equal(reply.Payload, []byte(`{"credentialControl":true}`)) || calls.Load() != 1 {
		t.Fatalf("kernel-verified observer did not reach the controlled handler: %+v, calls=%d", reply, calls.Load())
	}
	t.Log("the protected listener admitted one registered process and refused a different process with the same UID")
}

type codexObservationSocket struct {
	path    string
	ctx     context.Context
	allowed sync.Map
}

func startCodexObservationSocket(t *testing.T, handlers broker.UnixHandlers) *codexObservationSocket {
	t.Helper()
	dir, err := os.MkdirTemp("/private/tmp", "sxco-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	fixture := &codexObservationSocket{path: filepath.Join(dir, "s"), ctx: ctx}
	done := make(chan error, 1)
	go func() { done <- broker.ServeUnix(ctx, fixture.path, fixture.resolveKernelPeer, handlers) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil && !errors.Is(err, context.Canceled) {
				t.Errorf("protected fixture listener stopped: %v", err)
			}
		case <-time.After(time.Second):
			t.Error("protected fixture listener did not stop")
		}
	})
	waitForSocket(t, ctx, fixture.path)
	checkSocketProtection(t, dir, fixture.path)
	return fixture
}

func (s *codexObservationSocket) resolveKernelPeer(_ context.Context, conn *net.UnixConn) (contracts.AuthenticatedCaller, error) {
	peer, err := conn.SyscallConn()
	if err != nil {
		return contracts.AuthenticatedCaller{}, err
	}
	var cred *unix.Xucred
	var pid int
	var socketErr error
	if err := peer.Control(func(fd uintptr) {
		cred, socketErr = unix.GetsockoptXucred(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
		if socketErr == nil {
			pid, socketErr = unix.GetsockoptInt(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERPID)
		}
	}); err != nil {
		return contracts.AuthenticatedCaller{}, err
	}
	if socketErr != nil || cred == nil || cred.Uid != uint32(os.Geteuid()) || pid <= 0 {
		return contracts.AuthenticatedCaller{}, errors.New("native peer credentials unavailable")
	}
	if caller, ok := s.allowed.Load(pid); ok {
		return caller.(contracts.AuthenticatedCaller), nil
	}
	return contracts.AuthenticatedCaller{}, fmt.Errorf("native PID %d is not a registered fixture observer", pid)
}

func fixtureObservedCaller() contracts.AuthenticatedCaller {
	return contracts.AuthenticatedCaller{PrincipalId: "associated-native-agent", ProjectId: "native-observation-project", Role: contracts.CallerRoleAgent}
}

type codexObservationPeer struct {
	cmd    *exec.Cmd
	stdout bytes.Buffer
}

func (s *codexObservationSocket) startPeer(t *testing.T, allowed bool, payload json.RawMessage) *codexObservationPeer {
	t.Helper()
	peer := &codexObservationPeer{cmd: exec.CommandContext(s.ctx, os.Args[0], "-test.run=^TestCodexObservationFixtureChild$")}
	peer.cmd.Env = append(os.Environ(), codexObservationFixtureSocket+"="+s.path)
	peer.cmd.Stdout, peer.cmd.Stderr = &peer.stdout, &peer.stdout
	input, err := peer.cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := peer.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := peer.cmd.Process.Pid
	t.Cleanup(func() { s.allowed.Delete(pid) })
	if allowed {
		s.allowed.Store(pid, fixtureObservedCaller())
	}
	if err := json.NewEncoder(input).Encode(ipcRequest{Channel: ipcHostObservation, Payload: payload}); err != nil {
		t.Fatal(err)
	}
	if err := input.Close(); err != nil {
		t.Fatal(err)
	}
	return peer
}

func (p *codexObservationPeer) reply(t *testing.T) ipcReply {
	t.Helper()
	if err := p.cmd.Wait(); err != nil {
		t.Fatalf("fixture peer failed: %v\n%s", err, p.stdout.String())
	}
	var result ipcReply
	if err := json.NewDecoder(&p.stdout).Decode(&result); err != nil {
		t.Fatalf("decode fixture peer's result: %v\n%s", err, p.stdout.String())
	}
	return result
}

func TestCodexObservationFixtureChild(t *testing.T) {
	path := os.Getenv(codexObservationFixtureSocket)
	if path == "" {
		return
	}
	var request ipcRequest
	if err := json.NewDecoder(bufio.NewReader(os.Stdin)).Decode(&request); err != nil {
		t.Fatal(err)
	}
	conn, err := net.DialTimeout("unix", path, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(12 * time.Second))
	writeErr := json.NewEncoder(conn).Encode(request)
	var reply ipcReply
	if err := json.NewDecoder(conn).Decode(&reply); err != nil {
		t.Fatalf("read protected peer reply: %v (send error: %v)", err, writeErr)
	}
	if writeErr != nil && reply.Error == "" {
		t.Fatalf("request write failed without a protected rejection: %v", writeErr)
	}
	if err := json.NewEncoder(os.Stdout).Encode(reply); err != nil {
		t.Fatal(err)
	}
}
