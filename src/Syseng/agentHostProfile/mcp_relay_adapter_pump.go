package agentHostProfile

import (
	"bufio"
	"context"
	"io"
)

func forwardAdapterFrames(ctx context.Context, reader *bufio.Reader, host io.Writer, state *relayState) error {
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
		if err := forwardAdapterFrame(ctx, frame, host, state); err != nil {
			return err
		}
	}
}
