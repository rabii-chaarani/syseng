package broker

import (
	"context"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (routes nativeGoSourceRoutes) runNativeInvocation(ctx context.Context, call contracts.AgentDispatch,
	observed contracts.AgentAttempt, invocationID string, writer *nativeSourceWriter) (contracts.AttemptReport, error) {
	if _, ok := call.Request.(contracts.DesignCall); ok {
		return routes.runDesignInvocation(ctx, call, observed, invocationID, writer)
	}
	return routes.runInvocation(ctx, call, observed, invocationID, writer)
}

func (routes nativeGoSourceRoutes) runDesignInvocation(ctx context.Context, call contracts.AgentDispatch,
	observed contracts.AgentAttempt, invocationID string, writer *nativeSourceWriter) (contracts.AttemptReport, error) {
	admitted, report, err := routes.attempts.owner.AdmitDesignPublication(ctx, observed, call, invocationID)
	if err != nil {
		return report, err
	}
	if admitted == nil {
		return report, sourceRefusal(report.Decision)
	}
	dispatch := brokercontracts.WorkflowDispatch{InvocationId: invocationID, Caller: call.Attempt.Caller,
		Attempt: &call.Attempt, Request: call.Request.(contracts.DesignCall)}
	staged, _, err := runManagedInterview(ctx, dispatch, admitted, routes.managed)
	if err != nil {
		return report, err
	}
	return publishNativeDesign(ctx, admitted, report, staged, routes.policy, writer)
}

func publishNativeDesign(ctx context.Context, admitted *gateway.SourcePublication, report contracts.AttemptReport,
	staged *brokercontracts.StagedWorkflowResult, policy gateway.CurrentSourcePolicy, writer *nativeSourceWriter) (contracts.AttemptReport, error) {
	outcome, err := admitted.PublishNative(ctx, staged, policy, func(ctx context.Context, payload []byte) (gateway.SourceWriteDisposition, error) {
		err := writer.write(ctx, payload)
		return gateway.SourceWriteDisposition{Attempted: writer.attempted, Confirmed: writer.confirmed}, err
	})
	writer.publication = admitted.Evidence()
	if outcome != "" {
		report.EffectOutcomes = append(report.EffectOutcomes, outcome)
	}
	if err != nil {
		return report, err
	}
	if outcome != "effect produced" {
		return report, sourceRefusal(outcome)
	}
	return report, nil
}
