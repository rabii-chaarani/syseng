package agentHostProfile

import (
	"context"
	"fmt"
	"io"
)

func forwardHostFrame(ctx context.Context, frame []byte, adapter io.Writer, state *relayState, observe MCPToolCallObserver) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	parsed, err := parseMCPFrame(frame)
	if err != nil {
		return fmt.Errorf("invalid host MCP frame: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	forward, err := prepareHostMessage(ctx, frame, parsed, state, observe)
	if err != nil {
		return err
	}
	if !forward {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := writeFrame(adapter, frame); err != nil {
		return fmt.Errorf("forward host MCP frame: %w", err)
	}
	return nil
}
