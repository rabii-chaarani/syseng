package agentHostProfile

import (
	"context"
	"errors"
	"io"
)

func closeRelayEndpoints(hostInput io.ReadCloser, hostOutput io.WriteCloser, adapterInput io.ReadCloser, adapterOutput io.WriteCloser) {
	_ = hostInput.Close()
	_ = hostOutput.Close()
	_ = adapterInput.Close()
	_ = adapterOutput.Close()
}

func validateRelay(ctx context.Context, hostInput io.ReadCloser, hostOutput io.WriteCloser, adapterInput io.ReadCloser, adapterOutput io.WriteCloser, observe MCPToolCallObserver) error {
	if ctx == nil || hostInput == nil || hostOutput == nil || adapterInput == nil || adapterOutput == nil || observe == nil {
		return errors.New("MCP relay context, streams, and observer are required")
	}
	return nil
}
