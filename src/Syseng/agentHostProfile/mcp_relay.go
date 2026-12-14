package agentHostProfile

import (
	"context"
	"io"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
)

// MCPToolCallObservation is the immutable native request captured before it is
// forwarded to the MCP adapter.
type MCPToolCallObservation struct {
	Frame     string
	Tool      string
	RequestID jsonrpc.ID
}

// MCPToolCallObserver records a native tool call independently of forwarding.
type MCPToolCallObserver func(context.Context, MCPToolCallObservation) error

// RelayMCP forwards complete MCP JSON-RPC frames between a native host and its
// adapter. It owns and closes the four supplied stream endpoints.
func RelayMCP(ctx context.Context, hostInput io.ReadCloser, hostOutput io.WriteCloser, adapterInput io.ReadCloser, adapterOutput io.WriteCloser, observe MCPToolCallObserver) error {
	if err := validateRelay(ctx, hostInput, hostOutput, adapterInput, adapterOutput, observe); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		closeRelayEndpoints(hostInput, hostOutput, adapterInput, adapterOutput)
		return err
	}
	return runRelay(ctx, hostInput, hostOutput, adapterInput, adapterOutput, observe)
}
