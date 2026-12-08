//go:build darwin && arm64

package broker

import (
	"context"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (routes nativeGoSourceRoutes) runInvocation(ctx context.Context, call contracts.AgentDispatch, observed contracts.AgentAttempt, invocationID string, writer *nativeSourceWriter) (contracts.AttemptReport, error) {
	admitted, report, err := routes.attempts.owner.AdmitSourcePublication(ctx, observed, call, invocationID)
	if err != nil {
		return report, err
	}
	if admitted == nil {
		return report, sourceRefusal(report.Decision)
	}
	staged, err := routes.providers.stage(ctx, invocationID, call)
	if err != nil {
		return report, err
	}
	outcome, err := admitted.PublishNative(ctx, staged, routes.policy, func(ctx context.Context, payload []byte) (gateway.SourceWriteDisposition, error) {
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
