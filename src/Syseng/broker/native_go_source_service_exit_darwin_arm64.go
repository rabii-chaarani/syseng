//go:build darwin && arm64

package broker

import (
	"context"
	"errors"
)

func settleNativeGoServices(cancel context.CancelFunc, socketsDone, recordsDone <-chan error) error {
	select {
	case err := <-socketsDone:
		cancel()
		return nativeSourceServiceError(err, <-recordsDone)
	case err := <-recordsDone:
		cancel()
		return nativeSourceServiceError(err, <-socketsDone)
	}
}

func nativeSourceServiceError(first, second error) error {
	if errors.Is(first, context.Canceled) && second != nil {
		return second
	}
	if errors.Is(second, context.Canceled) && first != nil {
		return first
	}
	return errors.Join(first, second)
}
