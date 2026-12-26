package broker

import (
	"context"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (routes nativeGoSourceRoutes) runDesignInvocation(ctx context.Context, call contracts.AgentDispatch,
	observed contracts.AgentAttempt, invocationID string, writer *nativeSourceWriter) (contracts.AttemptReport, error) {
	admitted, report, err := routes.attempts.owner.AdmitDesignPublication(ctx, observed, call, invocationID)
	if err != nil {
		return report, err
	}
	if admitted == nil {
		return report, sourceRefusal(report.Decision)
	}
	if observationwire.StandaloneDesignEnabled() {
		return routes.runStandalone(ctx, admitted, call, report, writer)
	}
	if request := call.Request.(contracts.DesignCall); request.Draft != nil {
		return routes.runNativeDraft(ctx, admitted, request, report, writer)
	}
	dispatch := brokercontracts.WorkflowDispatch{InvocationId: invocationID, Caller: call.Attempt.Caller,
		Attempt: &call.Attempt, Request: call.Request.(contracts.DesignCall)}
	staged, _, err := runManagedInterview(ctx, dispatch, admitted, routes.managed)
	if err != nil {
		return report, err
	}
	if writer.attested == nil {
		return publishNativeDesign(ctx, admitted, report, staged, routes.policy, writer)
	}
	// The draft path already holds the same guard through SubmitInitialNeeds.
	err = writer.attested.controller.WithActive(ctx, func() error {
		var e error
		report, e = publishNativeDesign(ctx, admitted, report, staged, routes.policy, writer)
		return e
	})
	return report, err
}

func publishNativeDesign(ctx context.Context, admitted *gateway.SourcePublication, report contracts.AttemptReport,
	staged *brokercontracts.StagedWorkflowResult, policy gateway.CurrentSourcePolicy, writer *nativeSourceWriter) (contracts.AttemptReport, error) {
	outcome, err := admitted.PublishNative(ctx, staged, policy, func(ctx context.Context, payload []byte) (gateway.SourceWriteDisposition, error) {
		if staged == nil || len(staged.Effects) != 1 {
			return gateway.SourceWriteDisposition{}, errNeedsUnavailable
		}
		if writer.checkStandalone != nil {
			if e := writer.checkStandalone(ctx); e != nil {
				return gateway.SourceWriteDisposition{}, e
			}
		}
		err := writer.writeDesign(ctx, staged.Effects[0].EffectId, payload)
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

func (w *nativeSourceWriter) writeDesign(ctx context.Context, effect string, payload []byte) error {
	if w.deliverDesign == nil {
		return w.write(ctx, payload)
	}
	if w.attempted || w.invocationID == "" || effect != sourcepublication.ReplyEffectID(w.invocationID) || w.beforeWrite(ctx) != nil {
		return errNeedsUnavailable
	}
	w.attempted = true
	err := w.deliverDesign(ctx, effect, payload)
	w.confirmed = err == nil
	return err
}
