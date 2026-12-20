package broker

import (
	"context"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Observe receives one independently observed attempt from its protected port.
func (routes *CodexAttemptRoutes) Observe(ctx context.Context, host contracts.HostObservationPort) error {
	written, _ := ctx.Value(codexObservationWriteKey{}).(*codexObservationWrite)
	if written == nil {
		return errors.New("Codex observation requires a protected native report path")
	}
	attempt, err := receiveCodexAttempt(ctx, host.Observed)
	if err != nil {
		return err
	}
	if !routes.scope.matches(attempt) {
		return errors.New("Codex observation is outside its enrolled session")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	slot, err := routes.registerObservation(codexObservedAttempt{attempt: attempt, ctx: ctx, written: written})
	if err != nil {
		return err
	}
	return routes.completeObservedAttempt(ctx, host, attempt, slot, written)
}
