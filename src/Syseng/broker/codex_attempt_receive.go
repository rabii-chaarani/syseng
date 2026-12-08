package broker

import (
	"context"
	"errors"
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
