package broker

import (
	"context"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (routes *CodexAttemptRoutes) checkCodexAttempt(dispatchCtx context.Context, slot *codexAttemptSlot, call contracts.AgentDispatch) error {
	select {
	case <-slot.ctx.Done():
		return slot.ctx.Err()
	case <-slot.observed:
	}
	observed := slot.observation
	if err := errors.Join(dispatchCtx.Err(), observed.ctx.Err(), slot.ctx.Err()); err != nil {
		return err
	}
	report, err := routes.readCodexAttemptReport(slot.ctx, observed.attempt, call)
	if err != nil {
		return err
	}
	if err := errors.Join(dispatchCtx.Err(), observed.ctx.Err(), slot.ctx.Err()); err != nil {
		return err
	}
	slot.report <- report
	writeError, waitError := receiveCodexAttempt(slot.ctx, observed.written.result)
	if err := errors.Join(writeError, waitError); err != nil {
		return err
	}
	if report.Decision != "passed" {
		return errors.New("Codex dispatch was refused by the operation gateway")
	}
	return nil
}

func (routes *CodexAttemptRoutes) readCodexAttemptReport(ctx context.Context, observed contracts.AgentAttempt, call contracts.AgentDispatch) (contracts.AttemptReport, error) {
	observations := make(chan contracts.AgentAttempt, 1)
	reports := make(chan contracts.AttemptReport, 1)
	observations <- observed
	close(observations)
	if err := routes.owner.HandleAttempt(ctx, contracts.HostObservationPort{Observed: observations, Report: reports}, call, nil); err != nil {
		return contracts.AttemptReport{}, err
	}
	return receiveCodexAttempt(ctx, reports)
}
