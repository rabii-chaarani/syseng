package broker

import "time"

type codexObservationWriteKey struct{}

type codexObservationWrite struct {
	result   chan error
	active   func() bool
	deadline time.Time
}

func (slot *codexAttemptSlot) active() bool {
	return slot.ctx.Err() == nil && slot.reportDispatchError() == nil
}

func (slot *codexAttemptSlot) reportDispatchError() error {
	if slot.terminalNativeWrite.Load() {
		return nil
	}
	return slot.dispatchCtx.Err()
}
