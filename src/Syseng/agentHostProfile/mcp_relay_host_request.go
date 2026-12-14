package agentHostProfile

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
)

func prepareHostRequest(ctx context.Context, request *jsonrpc.Request, frame []byte, parsed parsedMCPFrame, state *relayState, observe MCPToolCallObserver) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if request.Method == "tools/call" {
		return prepareToolCall(ctx, frame, parsed, state, observe)
	}
	if request.Method == "notifications/cancelled" {
		return prepareCancellation(ctx, parsed.hasID, parsed.root, state)
	}
	if parsed.hasID {
		if err := ctx.Err(); err != nil {
			return err
		}
		return state.addPending(parsed.key)
	}
	return nil
}
