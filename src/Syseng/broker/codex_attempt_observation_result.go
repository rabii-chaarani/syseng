package broker

import (
	"context"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (routes *CodexAttemptRoutes) completeObservedAttempt(ctx context.Context, host contracts.HostObservationPort, attempt contracts.AgentAttempt, slot *codexAttemptSlot, written *codexObservationWrite) error {
	detach := context.AfterFunc(ctx, slot.cancel)
	defer detach()
	if err := slot.waitForProtectedDispatch(ctx, routes.observationPairTimeout); err != nil {
		if !errors.Is(err, context.DeadlineExceeded) {
			routes.retireAttempt(attempt.AttemptId, slot)
			return err
		}
		if routes.retireUnpairedAttempt(attempt.AttemptId, slot) {
			return routes.reportUnpairedObservation(ctx, host, attempt, written)
		}
	}
	if err := slot.reportObservation(ctx, host.Report, written); err != nil {
		routes.retireAttempt(attempt.AttemptId, slot)
		return err
	}
	return nil
}
