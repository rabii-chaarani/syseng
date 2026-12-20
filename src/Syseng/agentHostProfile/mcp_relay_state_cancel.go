package agentHostProfile

import (
	"context"
	"errors"
)

var errMCPCallCancelled = errors.New("MCP call cancelled")
var errIgnoreMalformedCancellation = errors.New("ignore malformed cancellation notification")

func prepareCancellation(ctx context.Context, hasID bool, root map[string]any, state *relayState) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if hasID {
		return errIgnoreMalformedCancellation
	}
	id, err := canceledRequestID(root)
	if err != nil {
		return errIgnoreMalformedCancellation
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	state.cancelRequest(id)
	return nil
}

func (s *relayState) cancelRequest(id nativeIDKey) {
	s.retirePending(id)
	s.cancelObserver(id)
}

func (s *relayState) cancelObserver(id nativeIDKey) {
	s.mu.Lock()
	cancel := s.observers[id]
	delete(s.observers, id)
	s.mu.Unlock()
	if cancel != nil {
		cancel(errMCPCallCancelled)
	}
}
