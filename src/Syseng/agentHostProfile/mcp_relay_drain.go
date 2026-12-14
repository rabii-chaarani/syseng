package agentHostProfile

import (
	"context"
	"errors"
	"fmt"
	"io"
)

func (s *relayState) waitForPending(ctx context.Context, adapterDone <-chan error) (bool, error) {
	for {
		s.mu.Lock()
		if len(s.pending) == 0 {
			s.mu.Unlock()
			return false, nil
		}
		changed := s.changed
		s.mu.Unlock()
		select {
		case <-changed:
		case err := <-adapterDone:
			if err == io.EOF && !s.hasPending() {
				return true, nil
			}
			return true, adapterEndedWhilePending(err)
		case <-ctx.Done():
			return false, ctx.Err()
		}
	}
}

func adapterEndedWhilePending(err error) error {
	if err == nil {
		err = errors.New("adapter output ended")
	}
	return fmt.Errorf("adapter output ended with pending host requests: %w", err)
}
