//go:build syseng_codebasegraph && cgo

package main

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	"github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func TestN1CodexRelay(t *testing.T) {
	dir := os.Getenv("SYSENG_TEST_N1_DIR")
	if dir == "" {
		t.Skip("requires authorized N1 pilot files")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	t.Setenv("SYSENG_ENABLE_NATIVE_DESIGN", "1")
	t.Setenv("SYSENG_ENABLE_GOVERNED_DRAFT", "0")
	if _, err := codexAdapter.NewN1DesignServer(ctx, nil); err == nil {
		t.Fatal("missing adapter enabled")
	}
	t.Setenv("SYSENG_ENABLE_GOVERNED_DRAFT", "1")
	var spec first.InstallSpec
	spec.Profile = "syseng-codebasegraph"
	spec.Caller = api.AuthenticatedCaller{ProjectId: "codebaseGraph", PrincipalId: "codex", Role: api.CallerRoleAgent}
	client, bridge := net.Pipe()
	host, adapter := net.Pipe()
	defer client.Close()
	defer adapter.Close()
	observed := make(chan api.AgentAttempt, 2)
	checked := make(chan api.AgentDispatch, 2)
	requests := 0
	server, err := codexAdapter.NewN1DesignServer(ctx, func(ctx context.Context, id any, call api.AgentCall) (api.WorkflowReply, error) {
		d, err := n1Dispatch(spec, id, call)
		if err != nil {
			return nil, err
		}
		select {
		case a := <-observed:
			if !reflect.DeepEqual(d.Attempt, a) {
				return nil, first.ErrUnverified
			}
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		checked <- d
		return api.DesignReply{Outcome: api.UC01OutcomeQuestion, Reason: "fixture"}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 2)
	go func() { done <- server.Run(ctx, &mcp.IOTransport{Reader: adapter, Writer: adapter}) }()
	go func() {
		done <- relayN1(ctx, bridge, host, spec, func(ctx context.Context, a api.AgentAttempt) error {
			select {
			case observed <- a:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}()
	session, err := mcp.NewClient(&mcp.Implementation{Name: "codex-pilot-test", Version: "1"}, nil).Connect(ctx, &mcp.IOTransport{Reader: client, Writer: client}, &mcp.ClientSessionOptions{ProtocolVersion: "2025-11-25"})
	if err != nil {
		t.Fatal(err)
	}
	tools, err := session.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 1 || tools.Tools[0].Name != "syseng_design" {
		t.Fatal("expected only Design", err)
	}
	for _, name := range []string{"interview.json", "proposal.json"} {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "syseng_design", Arguments: json.RawMessage(raw)})
		if err != nil || result.IsError {
			t.Fatalf("call %s: %v %v", name, err, result)
		}
		select {
		case d := <-checked:
			design := d.Request.(api.DesignCall)
			if (design.Draft != nil) != (name == "proposal.json") || !observationwire.MatchesSession(first.Digest(spec.Bytes()), d.Attempt.AttemptId) {
				t.Fatal("wrong request")
			}
			requests++
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	if requests != 2 {
		t.Fatal("missing dispatch")
	}
	session.Close()
	cancel()
	for range 2 {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("relay did not close")
		}
	}
}
