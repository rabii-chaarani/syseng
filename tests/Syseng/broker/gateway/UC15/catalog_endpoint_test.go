package verification_test

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"testing"
	"time"
)

func TestCatalogEndpoint(t *testing.T) {
	for _, profile := range []string{"codex-cli", "claude-code", "codex-desktop"} {
		for _, allowed := range []bool{true, false} {
			t.Run(profile, func(t *testing.T) {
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
				fence := scopedFence(func(c context.Context, _ api.AgentAttempt, use func(context.Context, bc.StoredAttemptPolicy) error) (bool, error) {
					if !allowed {
						p.PolicyRevision = "changed"
						p.StepPermits = false
					}
					return true, use(c, p)
				})
				endpoint := broker.CatalogEndpoint{Enabled: true, Profile: profile, Records: owner.Records, Policy: fence,
					ToolAvailable: func(context.Context, string) (bool, error) { return true, nil },
					Resolve: func(context.Context, any, string) (api.AgentAttempt, api.HostObservationPort, error) {
						return a, host, nil
					},
					Plan: func(d api.AgentDispatch) ([]gateway.ProtectedEffect, func() api.WorkflowReply) {
						return []gateway.ProtectedEffect{{Attempt: d.Attempt, Permit: func(context.Context) bool { return true }, Apply: func(context.Context) error { ran <- true; return nil }}}, func() api.WorkflowReply { return api.DraftValidationReply{} }
					}}
				server, err := endpoint.Server()
				if err != nil {
					t.Fatal(err)
				}
				ct, st := mcp.NewInMemoryTransports()
				ss, err := server.Connect(ctx, st, nil)
				if err != nil {
					t.Fatal(err)
				}
				defer ss.Close()
				cs, err := mcp.NewClient(&mcp.Implementation{Name: profile, Version: "1"}, nil).Connect(ctx, ct, nil)
				if err != nil {
					t.Fatal(err)
				}
				defer cs.Close()
				res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: op, Arguments: draftRequest()})
				if err != nil || res.IsError == allowed || (len(ran) == 1) != allowed {
					t.Fatalf("allowed=%v reply=%+v err=%v ran=%d", allowed, res, err, len(ran))
				}
				select {
				case r := <-reports:
					if r.AttemptId != "one" || len(r.EffectOutcomes) != 1 || (r.EffectOutcomes[0] == "effect produced") != allowed {
						t.Fatal(r)
					}
				case <-ctx.Done():
					t.Fatal("no report")
				}
			})
		}
	}
}
