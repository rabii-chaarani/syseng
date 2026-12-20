package codexAdapter

import (
	"context"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func sendReply(ctx context.Context, out chan<- contracts.WorkflowReply, reply contracts.WorkflowReply) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	// A send on a closed channel panics even inside select.
	defer func() {
		if recover() != nil {
			err = errors.New("MCP reply channel is closed")
		}
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case out <- reply:
		return nil
	}
}
