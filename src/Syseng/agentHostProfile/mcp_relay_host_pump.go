package agentHostProfile

import (
	"bufio"
	"context"
	"io"
)

func forwardHostFrames(ctx context.Context, reader *bufio.Reader, adapter io.Writer, state *relayState, observe MCPToolCallObserver) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		frame, err := readMCPFrame(reader)
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := forwardHostFrame(ctx, frame, adapter, state, observe); err != nil {
			return err
		}
	}
}
