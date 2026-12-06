package broker_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"golang.org/x/sys/windows"
)

func TestWindowsNamedPipeSeparatesHostAndEngineerChannels(t *testing.T) {
	clientAccount := os.Getenv("SYSENG_IPC_FIXTURE_CLIENT")
	deniedAccount := os.Getenv("SYSENG_IPC_FIXTURE_DENIED")
	if clientAccount == "" || deniedAccount == "" {
		t.Skip("requires two disposable Windows client accounts")
	}
	clientSID, _, _, err := windows.LookupSID("", clientAccount)
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithTimeout(context.Background(), 40*time.Second)
	defer stop()
	name := fmt.Sprintf(`\\.\pipe\syseng-ipc-%d-%d`, os.Getpid(), time.Now().UnixNano())

	const claim = `{"caller":{"principalId":"forged","projectId":"foreign","role":"engineer"}}`
	const wrongRole = "channel is unavailable to this peer"
	const unknownPeer = "peer identity unavailable"
	const aclDenied = "windows:access-denied"

	type grant struct {
		pid     uint32
		created windows.Filetime
		handle  windows.Handle
		caller  contracts.AuthenticatedCaller
		life    context.Context
	}
	var active grant
	var grants sync.Mutex
	var resolves atomic.Int32
	resolve := func(_ context.Context, peer broker.WindowsPeer) (broker.WindowsGrant, error) {
		resolves.Add(1)
		grants.Lock()
		defer grants.Unlock()
		if active.handle == 0 || active.pid != peer.ProcessID || active.created != peer.CreationTime {
			return broker.WindowsGrant{}, errors.New("unregistered Windows peer")
		}
		if live, err := windows.WaitForSingleObject(active.handle, 0); err != nil || live != uint32(windows.WAIT_TIMEOUT) {
			return broker.WindowsGrant{}, errors.New("registered Windows peer is no longer live")
		}
		t.Logf("kernel peer PID %d maps to %s in project %s", peer.ProcessID, active.caller.Role, active.caller.ProjectId)
		return broker.WindowsGrant{Caller: active.caller, Context: active.life}, nil
	}

	agent := contracts.AuthenticatedCaller{Role: contracts.CallerRoleAgent, PrincipalId: "fixture-host", ProjectId: "fixture-project"}
	engineer := contracts.AuthenticatedCaller{Role: contracts.CallerRoleEngineer, PrincipalId: "fixture-engineer", ProjectId: "fixture-project"}
	var dispatches atomic.Int32
	handler := func(caller contracts.AuthenticatedCaller, route string) func(context.Context, contracts.AuthenticatedCaller, json.RawMessage) (json.RawMessage, error) {
		return func(_ context.Context, got contracts.AuthenticatedCaller, payload json.RawMessage) (json.RawMessage, error) {
			dispatches.Add(1)
			if got != caller || string(payload) != claim {
				t.Errorf("route %s forwarded caller=%+v payload=%s", route, got, payload)
				return nil, errors.New("wrong authenticated caller or payload")
			}
			return json.Marshal(route)
		}
	}
	handlers := broker.WindowsHandlers{
		AgentDispatch: handler(agent, "agent.dispatch"), HostObservation: handler(agent, "host.observation"),
		EngineerWorkflow: handler(engineer, "engineer.workflow"), EngineerReview: handler(engineer, "engineer.review"),
	}
	done := make(chan error, 1)
	go func() { done <- broker.ServeNamedPipe(ctx, name, clientSID, resolve, handlers) }()
	t.Cleanup(func() {
		stop()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Errorf("broker shutdown: %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Error("broker did not stop after cancellation")
		}
	})

	run := func(t *testing.T, account, channel, want, rights string, caller contracts.AuthenticatedCaller, revoked bool) {
		t.Helper()
		p := startWindowsIPCClient(t, account, name, channel, claim, want, rights)
		if caller.PrincipalId != "" {
			var created, exit, kernel, user windows.Filetime
			if err := windows.GetProcessTimes(p.Process, &created, &exit, &kernel, &user); err != nil {
				t.Fatal(err)
			}
			life, retire := context.WithCancel(ctx)
			defer retire()
			if revoked {
				retire()
			}
			grants.Lock()
			active = grant{pid: p.ProcessId, created: created, handle: p.Process, caller: caller, life: life}
			grants.Unlock()
			defer func() {
				grants.Lock()
				active = grant{}
				grants.Unlock()
			}()
		}
		finishWindowsIPCClient(t, p)
	}
	for _, pair := range []struct {
		channel      string
		right, wrong contracts.AuthenticatedCaller
	}{
		{"agent.dispatch", agent, engineer},
		{"host.observation", agent, engineer},
		{"engineer.workflow", engineer, agent},
		{"engineer.review", engineer, agent},
	} {
		t.Run(pair.channel, func(t *testing.T) {
			before := dispatches.Load()
			run(t, clientAccount, pair.channel, fmt.Sprintf("%q", pair.channel), "", pair.right, false)
			run(t, clientAccount, pair.channel, wrongRole, "", pair.wrong, false)
			if got := dispatches.Load(); got != before+1 {
				t.Errorf("wanted only the authorized dispatch, observed %d dispatches", got-before)
			}
		})
	}
	t.Run("identity controls", func(t *testing.T) {
		before := dispatches.Load()
		run(t, clientAccount, "engineer.review", unknownPeer, "", contracts.AuthenticatedCaller{}, false)
		run(t, clientAccount, "engineer.review", unknownPeer, "", engineer, true)
		beforeResolver := resolves.Load()
		run(t, deniedAccount, "engineer.review", aclDenied, "", contracts.AuthenticatedCaller{}, false)
		for _, rights := range []string{fmt.Sprint(windows.FILE_APPEND_DATA), fmt.Sprint(windows.WRITE_DAC), fmt.Sprint(windows.WRITE_OWNER)} {
			run(t, clientAccount, "engineer.review", aclDenied, rights, contracts.AuthenticatedCaller{}, false)
		}
		if dispatches.Load() != before || resolves.Load() != beforeResolver {
			t.Fatal("denied client reached a protected handler or bypassed the endpoint ACL")
		}
	})
}
