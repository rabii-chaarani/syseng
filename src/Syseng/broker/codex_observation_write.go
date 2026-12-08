package broker

type codexObservationWriteKey struct{}

type codexObservationWrite struct {
	result chan error
	active func() bool
}

func (slot *codexAttemptSlot) active() bool {
	return slot.ctx.Err() == nil && slot.dispatchCtx.Err() == nil
}
