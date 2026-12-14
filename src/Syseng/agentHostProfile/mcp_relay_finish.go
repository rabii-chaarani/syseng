package agentHostProfile

import (
	"context"
	"io"
)

func (p *relayPumps) drain(ctx context.Context, state *relayState, adapterOutput io.WriteCloser) error {
	ended, err := state.waitForPending(ctx, p.adapterDone)
	if err != nil {
		p.adapterClosed = ended
		return err
	}
	_ = adapterOutput.Close()
	if ended {
		p.adapterClosed = true
		return nil
	}
	return p.finishAdapter(ctx)
}

func (p *relayPumps) finishAdapter(ctx context.Context) error {
	select {
	case err := <-p.adapterDone:
		p.adapterClosed = true
		if err != nil && err != io.EOF {
			return err
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
