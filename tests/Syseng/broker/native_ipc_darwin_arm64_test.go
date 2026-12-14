//go:build darwin && arm64

package broker_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const (
	ipcAgentDispatch    = "agent.dispatch"
	ipcHostObservation  = "host.observation"
	ipcEngineerWorkflow = "engineer.workflow"
	ipcEngineerReview   = "engineer.review"
)

type ipcRequest struct {
	Channel string          `json:"channel"`
	Payload json.RawMessage `json:"payload"`
}

type ipcReply struct {
	Payload json.RawMessage `json:"payload,omitempty"`
	Error   string          `json:"error,omitempty"`
}

type identityResult struct {
	caller contracts.AuthenticatedCaller
	err    error
}

func TestDarwinUnixIPCSeparatesHostAndEngineerChannels(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	dir, err := os.MkdirTemp("/tmp", "sx-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	socketPath := filepath.Join(dir, "b.sock")
	if len(socketPath) >= 100 {
		t.Fatalf("temporary socket path is too long for Darwin: %q", socketPath)
	}

	identities := make(chan identityResult, 1)
	resolve := func(ctx context.Context, _ *net.UnixConn) (contracts.AuthenticatedCaller, error) {
		select {
		case result := <-identities:
			return result.caller, result.err
		case <-ctx.Done():
			return contracts.AuthenticatedCaller{}, ctx.Err()
		}
	}

	var agentDispatch, hostObservation, engineerWorkflow, engineerReview atomic.Int32
	handlers := broker.UnixHandlers{
		AgentDispatch: func(_ context.Context, caller contracts.AuthenticatedCaller, payload json.RawMessage) (json.RawMessage, error) {
			agentDispatch.Add(1)
			return checkedIdentityReply(caller, payload, contracts.CallerRoleAgent, "host-agent", `{"route":"agent"}`)
		},
		HostObservation: func(_ context.Context, caller contracts.AuthenticatedCaller, payload json.RawMessage) (json.RawMessage, error) {
			hostObservation.Add(1)
			return checkedIdentityReply(caller, payload, contracts.CallerRoleAgent, "host-agent", `{"route":"host"}`)
		},
		EngineerWorkflow: func(_ context.Context, caller contracts.AuthenticatedCaller, payload json.RawMessage) (json.RawMessage, error) {
			engineerWorkflow.Add(1)
			return checkedIdentityReply(caller, payload, contracts.CallerRoleEngineer, "engineer", `{"route":"workflow"}`)
		},
		EngineerReview: func(_ context.Context, caller contracts.AuthenticatedCaller, payload json.RawMessage) (json.RawMessage, error) {
			engineerReview.Add(1)
			return checkedIdentityReply(caller, payload, contracts.CallerRoleEngineer, "engineer", `{"route":"review"}`)
		},
	}

	serverCtx, stopServer := context.WithCancel(ctx)
	serverDone := make(chan error, 1)
	go func() {
		serverDone <- broker.ServeUnix(serverCtx, socketPath, resolve, handlers)
	}()
	defer func() {
		stopServer()
		select {
		case err := <-serverDone:
			if err != nil && !errors.Is(err, context.Canceled) {
				t.Errorf("Unix broker stopped with error: %v", err)
			}
		case <-time.After(time.Second):
			t.Error("Unix broker did not stop after cancellation")
		}
	}()

	waitForSocket(t, ctx, socketPath)
	checkSocketProtection(t, dir, socketPath)

	host := contracts.AuthenticatedCaller{PrincipalId: "host-agent", ProjectId: "project-a", Role: contracts.CallerRoleAgent}
	engineer := contracts.AuthenticatedCaller{PrincipalId: "engineer", ProjectId: "project-a", Role: contracts.CallerRoleEngineer}
	spoofedEngineer := json.RawMessage(`{"caller":{"principalId":"forged","role":"engineer"}}`)
	spoofedAgent := json.RawMessage(`{"caller":{"principalId":"forged","role":"agent"}}`)

	for _, tc := range []struct {
		name    string
		caller  contracts.AuthenticatedCaller
		channel string
		payload json.RawMessage
		want    string
	}{
		{name: "agent dispatch", caller: host, channel: ipcAgentDispatch, payload: spoofedEngineer, want: `{"route":"agent"}`},
		{name: "host observation", caller: host, channel: ipcHostObservation, payload: spoofedEngineer, want: `{"route":"host"}`},
		{name: "engineer workflow", caller: engineer, channel: ipcEngineerWorkflow, payload: spoofedAgent, want: `{"route":"workflow"}`},
		{name: "engineer review", caller: engineer, channel: ipcEngineerReview, payload: spoofedAgent, want: `{"route":"review"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			identities <- identityResult{caller: tc.caller}
			reply := exchangeIPC(t, ctx, socketPath, tc.channel, tc.payload)
			if reply.Error != "" {
				t.Fatalf("authorized %s call was refused: %s", tc.name, reply.Error)
			}
			if string(reply.Payload) != tc.want {
				t.Errorf("%s reply = %s, want %s", tc.name, reply.Payload, tc.want)
			}
		})
	}

	for _, tc := range []struct {
		name    string
		caller  contracts.AuthenticatedCaller
		channel string
	}{
		{name: "engineer cannot use agent dispatch", caller: engineer, channel: ipcAgentDispatch},
		{name: "engineer cannot use host observation", caller: engineer, channel: ipcHostObservation},
		{name: "agent cannot use engineer workflow", caller: host, channel: ipcEngineerWorkflow},
		{name: "agent cannot use engineer review", caller: host, channel: ipcEngineerReview},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := handlerCounts(&agentDispatch, &hostObservation, &engineerWorkflow, &engineerReview)
			identities <- identityResult{caller: tc.caller}
			reply := exchangeIPC(t, ctx, socketPath, tc.channel, spoofedEngineer)
			if reply.Error == "" {
				t.Fatalf("wrong-role %s request was not refused", tc.channel)
			}
			if after := handlerCounts(&agentDispatch, &hostObservation, &engineerWorkflow, &engineerReview); after != before {
				t.Errorf("wrong-role request dispatched a handler: before %v, after %v", before, after)
			}
		})
	}

	t.Run("unknown identity is refused before dispatch", func(t *testing.T) {
		before := handlerCounts(&agentDispatch, &hostObservation, &engineerWorkflow, &engineerReview)
		identities <- identityResult{err: errors.New("unrecognized peer identity")}
		reply := exchangeIPC(t, ctx, socketPath, ipcEngineerReview, spoofedEngineer)
		if reply.Error == "" {
			t.Fatal("unknown identity was not refused")
		}
		if after := handlerCounts(&agentDispatch, &hostObservation, &engineerWorkflow, &engineerReview); after != before {
			t.Errorf("unknown identity dispatched a handler: before %v, after %v", before, after)
		}
	})
}

func checkedIdentityReply(caller contracts.AuthenticatedCaller, payload json.RawMessage, role contracts.CallerRole, principal, reply string) (json.RawMessage, error) {
	if caller.Role != role || caller.PrincipalId != principal {
		return nil, errors.New("handler received caller bytes instead of trusted peer identity")
	}
	if string(payload) != `{"caller":{"principalId":"forged","role":"`+string(oppositeRole(role))+`"}}` {
		return nil, errors.New("request payload changed unexpectedly")
	}
	return json.RawMessage(reply), nil
}

func oppositeRole(role contracts.CallerRole) contracts.CallerRole {
	if role == contracts.CallerRoleAgent {
		return contracts.CallerRoleEngineer
	}
	return contracts.CallerRoleAgent
}

func handlerCounts(agent, host, workflow, review *atomic.Int32) [4]int32 {
	return [4]int32{agent.Load(), host.Load(), workflow.Load(), review.Load()}
}

func waitForSocket(t *testing.T, ctx context.Context, path string) {
	t.Helper()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		info, err := os.Stat(path)
		if err == nil && info.Mode()&os.ModeSocket != 0 {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("Unix broker did not create its socket: %v", ctx.Err())
		case <-ticker.C:
		}
	}
}

func checkSocketProtection(t *testing.T, dir, socketPath string) {
	t.Helper()
	for path, want := range map[string]os.FileMode{dir: 0o700, socketPath: 0o600} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat %s: %v", path, err)
		}
		if got := info.Mode().Perm(); got != want {
			t.Errorf("%s mode = %04o, want %04o", path, got, want)
		}
	}
}

func exchangeIPC(t *testing.T, ctx context.Context, socketPath, channel string, payload json.RawMessage) ipcReply {
	t.Helper()
	conn, err := net.DialTimeout("unix", socketPath, time.Second)
	if err != nil {
		t.Fatalf("connect to protected broker socket: %v", err)
	}
	defer conn.Close()
	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			t.Fatal(err)
		}
	}
	if err := json.NewEncoder(conn).Encode(ipcRequest{Channel: channel, Payload: payload}); err != nil {
		t.Fatalf("write IPC request: %v", err)
	}
	var reply ipcReply
	if err := json.NewDecoder(conn).Decode(&reply); err != nil {
		t.Fatalf("read IPC reply: %v", err)
	}
	return reply
}
