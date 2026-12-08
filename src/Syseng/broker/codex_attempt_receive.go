package broker

import (
	"context"
	"errors"
	"time"
)

func receiveCodexAttempt[T any](ctx context.Context, input <-chan T) (T, error) {
	var zero T
	select {
	case <-ctx.Done():
		return zero, ctx.Err()
	case value, open := <-input:
		if !open {
			return zero, errors.New("the protected Codex attempt port closed")
		}
		return value, nil
	}
}

func (slot *codexAttemptSlot) waitForProtectedDispatch(parent context.Context, bound time.Duration) error {
	if bound <= 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(parent, bound)
	defer cancel()
	select {
	case <-slot.paired:
		return nil
	case <-slot.ctx.Done():
		return slot.ctx.Err()
	case <-ctx.Done():
		return ctx.Err()
	}
}
