//go:build unix

package verification_test

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestCatalogEndpoint(t *testing.T) {
	for _, profile := range []string{"codex-cli", "claude-code", "codex-desktop"} {
		for _, denyAt := range []int{0, 1, 2} {
			allowed := denyAt != 1
			t.Run(fmt.Sprintf("%s-deny-%d", profile, denyAt), func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
				defer cancel()
				op, fp, err := gateway.BindCatalogCall(draftRequest())
				if err != nil {
					t.Fatal(err)
				}
				a := agentAttempt("one", op)
				a.Operation = op
				a.RequestFingerprint = &fp
				a.ProfileId = profile
				p := storedPolicy(a, true)
				p.RequiredTool = op
				owner, host, reports, _ := ownerFor(t, a, &bc.ProjectRecordsResult{Policy: &p}, true)
				ran := make(chan bool, 1)
				checks := 0
				fence := scopedFence(func(c context.Context, _ api.AgentAttempt, use func(context.Context, bc.StoredAttemptPolicy) error) (bool, error) {
					checks++
					if checks == denyAt {
						p.PolicyRevision = "changed"
						p.StepPermits = false
					}
					return true, use(c, p)
				})
				endpoint := broker.CatalogEndpoint{Enabled: true, Profile: profile, Records: owner.Records, Policy: fence,
					ToolAvailable: func(context.Context, string) (bool, error) { return true, nil },
					Plan: func(d api.AgentDispatch) ([]gateway.ProtectedEffect, func() api.WorkflowReply) {
						return []gateway.ProtectedEffect{{Attempt: d.Attempt, Permit: func(context.Context) bool { return true }, Apply: func(context.Context) error { ran <- true; return nil }}}, func() api.WorkflowReply { return api.DraftValidationReply{} }
					}}
				dispatch, err := endpoint.Dispatcher()
				if err != nil {
					t.Fatal(err)
				}
				cs := catalogProcess(t, ctx, profile, func(req api.ValidateDrafts, out *json.Encoder) {
					_ = dispatch(ctx, host, api.AgentDispatch{Attempt: a, Request: req}, func(_ context.Context, r api.WorkflowReply) error { return out.Encode(r) })
				})
				res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: op, Arguments: draftRequest()})
				if err != nil || res.IsError != (denyAt != 0) || (len(ran) == 1) != allowed {
					t.Fatalf("allowed=%v reply=%+v err=%v ran=%d", allowed, res, err, len(ran))
				}
				select {
				case r := <-reports:
					if allowed && (len(r.EffectOutcomes) != 2 || (r.EffectOutcomes[1] == "effect produced") != (denyAt == 0)) {
						t.Fatalf("missing publication result %+v", r)
					}
					if r.AttemptId != "one" || len(r.EffectOutcomes) == 0 || (r.EffectOutcomes[0] == "effect produced") != allowed {
						t.Fatal(r)
					}
				case <-ctx.Done():
					t.Fatal("no report")
				}
			})
		}
	}
}

// The launcher gives the adapter a private dispatch pair separate from MCP stdio.
func catalogProcess(t *testing.T, ctx context.Context, profile string, serve func(api.ValidateDrafts, *json.Encoder)) *mcp.ClientSession {
	t.Helper()
	in, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	r, out, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestCatalogAdapterChild$")
	cmd.Env = append(os.Environ(), "SYSENG_TEST_PROFILE="+profile)
	cmd.ExtraFiles = []*os.File{w, r}
	cmd.Stderr = os.Stderr
	reader, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	writer, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	w.Close()
	r.Close()
	t.Cleanup(func() { writer.Close(); cmd.Wait() })
	go func() {
		defer in.Close()
		defer out.Close()
		var req api.ValidateDrafts
		if json.NewDecoder(in).Decode(&req) == nil {
			serve(req, json.NewEncoder(out))
		}
	}()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: profile, Version: "1"}, nil).Connect(ctx, &mcp.IOTransport{Reader: reader, Writer: writer}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

func TestCatalogAdapterChild(t *testing.T) {
	profile := os.Getenv("SYSENG_TEST_PROFILE")
	if profile == "" {
		return
	}
	out, in := os.NewFile(3, "dispatch"), os.NewFile(4, "reply")
	err := codexAdapter.ServeCatalogMCP(t.Context(), true, profile, func(ctx context.Context, id any, op string) (api.AgentAttempt, api.AgentDispatchPortPeer, error) {
		a := agentAttempt("one", op)
		a.Operation = op
		a.ProfileId = profile
		calls := make(chan api.AgentDispatch, 1)
		replies := make(chan api.WorkflowReply, 1)
		go func() {
			defer close(replies)
			select {
			case <-ctx.Done():
				return
			case d := <-calls:
				if json.NewEncoder(out).Encode(d.Request) != nil {
					return
				}
				var reply api.DraftValidationReply
				if json.NewDecoder(in).Decode(&reply) == nil {
					replies <- reply
				}
			}
		}()
		return a, api.AgentDispatchPortPeer{Dispatch: calls, Reply: replies}, nil
	})
	if err != nil {
		os.Exit(1)
	}
	os.Exit(0)
}
