package broker

import (
	"context"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (slot *codexAttemptSlot) reportObservation(ctx context.Context, replies chan<- contracts.AttemptReport, written *codexObservationWrite) error {
	var report contracts.AttemptReport
	select {
	case <-slot.ctx.Done():
		return slot.ctx.Err()
	case <-ctx.Done():
		return ctx.Err()
	case report = <-slot.report:
	}
	if err := errors.Join(ctx.Err(), slot.ctx.Err(), slot.reportDispatchError()); err != nil {
		return err
	}
	written.active = slot.active
	select {
	case <-slot.ctx.Done():
		return slot.ctx.Err()
	case <-ctx.Done():
		return ctx.Err()
	case replies <- report:
		return nil
	}
}
