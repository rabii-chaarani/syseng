package agentHostProfile

import (
	"context"
	"errors"
	"fmt"
	"io"
)

func (p *relayPumps) coordinate(ctx context.Context, state *relayState, adapterOutput io.WriteCloser) error {
	select {
	case err := <-p.hostDone:
		p.hostFinished = true
		if err != io.EOF {
			return err
		}
	case err := <-p.adapterDone:
		return p.classifyAdapterEnd(err, state)
	case <-ctx.Done():
		return ctx.Err()
	}
	return p.drain(ctx, state, adapterOutput)
}

func adapterEndedEarly(err error) error {
	if err == nil {
		err = errors.New("adapter output ended")
	}
	return fmt.Errorf("adapter output ended before host input: %w", err)
}
