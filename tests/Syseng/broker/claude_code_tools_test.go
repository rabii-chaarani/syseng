package broker_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	artifact "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestDispatchClaudeCodeTools(t *testing.T) {
	request := contracts.AgentDispatch{
		Attempt: contracts.AgentAttempt{
			Caller: contracts.AuthenticatedCaller{
				PrincipalId: "adapter", ProjectId: "project-1", Role: contracts.CallerRoleAgent,
			},
			ProfileId: "claude-code", AttemptId: "attempt-1", Operation: "syseng_component_structure", ActualRoute: "mcp",
		},
		Request: contracts.GenerateComponentStructure{
			Model:       contracts.ModelSelection{ModelEntry: "model/system_model.sysml", SnapshotKey: "revision-1"},
			IntendedUse: artifact.StructureUseSetup,
		},
	}
	success := contracts.ComponentStructureReply{Structure: &artifact.ComponentStructure{IntendedUse: artifact.StructureUseSetup}}
	blocker := contracts.ComponentStructureReply{Failure: &artifact.GenerationFailure{Reason: "model cannot be read"}}
	gatewayError := errors.New("gateway unavailable")

	for _, scenario := range []struct {
		name        string
		enabled     bool
		gateway     contracts.WorkflowReply
		gatewayErr  error
		cancel      bool
		closedInput bool
		closedReply bool
		wantCalls   int
		wantReply   contracts.WorkflowReply
		wantErr     error
	}{
		{name: "disabled by default"},
		{name: "success", enabled: true, gateway: success, wantCalls: 1, wantReply: success},
		{name: "typed blocker", enabled: true, gateway: blocker, wantCalls: 1, wantReply: blocker},
		{name: "gateway failure", enabled: true, gatewayErr: gatewayError, wantCalls: 1, wantErr: gatewayError},
		{name: "cancellation during gateway call", enabled: true, gateway: success, cancel: true, wantCalls: 1, wantErr: context.Canceled},
		{name: "closed input", enabled: true, closedInput: true},
		{name: "closed reply", enabled: true, gateway: success, closedReply: true, wantCalls: 1},
		{name: "nil gateway reply", enabled: true, wantCalls: 1},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			in := make(chan contracts.AgentDispatch, 1)
			out := make(chan contracts.WorkflowReply, 1)
			if scenario.closedInput {
				close(in)
			} else {
				in <- request
			}
			if scenario.closedReply {
				close(out)
			}

			calls := 0
			port := contracts.AgentDispatchPort{Dispatch: in, Reply: out}
			err := broker.DispatchClaudeCodeTools(ctx, port, scenario.enabled,
				func(receivedCtx context.Context, dispatch contracts.AgentDispatch) (contracts.WorkflowReply, error) {
					calls++
					if receivedCtx != ctx || dispatch != request {
						t.Errorf("gateway received a different context or invocation: %+v", dispatch)
					}
					if scenario.cancel {
						cancel()
					}
					return scenario.gateway, scenario.gatewayErr
				})
			if scenario.wantReply != nil && err != nil || scenario.wantReply == nil && err == nil {
				t.Fatalf("dispatch error = %v, want reply %v", err, scenario.wantReply)
			}
			if scenario.wantErr != nil && !errors.Is(err, scenario.wantErr) {
				t.Errorf("dispatch error = %v, want %v", err, scenario.wantErr)
			}
			if calls != scenario.wantCalls || (!scenario.enabled && len(in) != 1) {
				t.Errorf("gateway calls = %d, want %d, queued requests = %d", calls, scenario.wantCalls, len(in))
			}
			select {
			case reply, open := <-out:
				if reply != scenario.wantReply || (open && scenario.wantReply == nil) || (!open && !scenario.closedReply) {
					t.Errorf("reply = %v (open: %t), want %v", reply, open, scenario.wantReply)
				}
			default:
				if scenario.wantReply != nil {
					t.Errorf("no reply, want %v", scenario.wantReply)
				}
			}
		})
	}
}
