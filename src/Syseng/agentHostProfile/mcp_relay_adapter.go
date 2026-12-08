package agentHostProfile

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
)

func forwardAdapterFrame(ctx context.Context, frame []byte, host io.Writer, state *relayState) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	parsed, err := parseMCPFrame(frame)
	if err != nil {
		return fmt.Errorf("invalid adapter MCP frame: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, isResponse := parsed.msg.(*jsonrpc.Response); isResponse {
		state.resolve(parsed.key)
	} else if _, isRequest := parsed.msg.(*jsonrpc.Request); !isRequest {
		return errors.New("unsupported adapter JSON-RPC message")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := writeFrame(host, frame); err != nil {
		return fmt.Errorf("forward adapter MCP frame: %w", err)
	}
	return nil
}
