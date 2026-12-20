package codexAdapter_test

import (
	"context"
	"errors"
	"testing"
	"time"

	syseng "github.com/rabii-chaarani/syseng/src/Syseng"
	artifact "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestClientPort(t *testing.T) {
	c := syseng.NewConnections()
	for _, tc := range []struct {
		name string
		port contracts.McpToolPort
		peer contracts.McpToolPortPeer
	}{
		{"Codex", c.SysengCodexAdapterClient, c.SysengCodexProfileMcp},
		{"ClaudeCode", c.SysengClaudeCodeAdapterClient, c.SysengClaudeCodeProfileMcp},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			request := contracts.GenerateComponentStructure{Model: contracts.ModelSelection{SnapshotKey: tc.name, ModelEntry: "model/system_model.sysml"}, IntendedUse: artifact.StructureUseSetup}
			want := contracts.ComponentStructureReply{Failure: &artifact.GenerationFailure{Reason: tc.name + " unavailable"}}
			client := codexAdapter.Client{Enabled: true, Handle: func(_ context.Context, got contracts.AgentCall) (contracts.WorkflowReply, error) {
				if got != request {
					t.Errorf("received %v, want %v", got, request)
				}
				return want, nil
			}}
			done := make(chan error, 1)
			go func() { done <- client.ServeOne(ctx, tc.port) }()
			select {
			case tc.peer.Request <- request:
			case err := <-done:
				t.Fatalf("stopped before request: %v", err)
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			select {
			case got := <-tc.peer.Reply:
				if got != want {
					t.Fatalf("reply %v, want %v", got, want)
				}
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			select {
			case err := <-done:
				if err != nil {
					t.Fatal(err)
				}
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
		})
	}
}

func TestClientPortStops(t *testing.T) {
	for _, name := range []string{"disabled", "cancelled", "closed request", "nil request", "typed nil request", "handler error", "nil reply", "typed nil reply", "closed reply", "cancel before reply"} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			requests := make(chan contracts.AgentCall, 1)
			replies := make(chan contracts.WorkflowReply, 1)
			port := contracts.McpToolPort{Request: requests, Reply: replies}
			var request contracts.AgentCall = contracts.GenerateComponentStructure{}
			switch name {
			case "nil request":
				request = nil
			case "typed nil request":
				request = (*contracts.GenerateComponentStructure)(nil)
			case "closed reply":
				close(replies)
			case "cancelled":
				cancel()
			}
			if name == "closed request" {
				close(requests)
			} else {
				requests <- request
			}
			failure := errors.New("dispatch failed")
			calls := 0
			client := codexAdapter.Client{Handle: func(context.Context, contracts.AgentCall) (contracts.WorkflowReply, error) {
				calls++
				switch name {
				case "handler error":
					return nil, failure
				case "nil reply":
					return nil, nil
				case "typed nil reply":
					return (*contracts.ComponentStructureReply)(nil), nil
				case "cancel before reply":
					cancel()
				}
				return contracts.ComponentStructureReply{}, nil
			}}
			if name != "disabled" {
				client.Enabled = true
			}
			err := client.ServeOne(ctx, port)
			if err == nil || errors.Is(err, context.DeadlineExceeded) || len(replies) != 0 {
				t.Fatalf("err=%v replies=%d", err, len(replies))
			}
			switch name {
			case "disabled", "cancelled":
				if len(requests) != 1 || calls != 0 {
					t.Fatal("consumed request")
				}
			case "nil request", "typed nil request", "closed request":
				if calls != 0 {
					t.Fatal("invalid request was dispatched")
				}
			case "handler error":
				if !errors.Is(err, failure) {
					t.Fatal(err)
				}
			default:
				if calls != 1 {
					t.Fatalf("calls=%d", calls)
				}
			}
			if (name == "cancelled" || name == "cancel before reply") && !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
		})
	}
}
