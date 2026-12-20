package agentHostProfile

import (
	"context"
	"errors"
)

func prepareToolCall(ctx context.Context, frame []byte, parsed parsedMCPFrame, state *relayState, observe MCPToolCallObserver) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !parsed.hasID {
		return errors.New("host tools/call is missing its request ID")
	}
	tool, ok := callToolName(parsed.root)
	if !ok {
		return errors.New("host tools/call is missing a string tool name")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := state.addPending(parsed.key); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return state.startObserver(ctx, parsed.key, observe, MCPToolCallObservation{Frame: string(frame), Tool: tool, RequestID: parsed.id})
}
