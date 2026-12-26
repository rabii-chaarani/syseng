//go:build syseng_codebasegraph && cgo

package codexAdapter

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

// The private pilot has no source generation, review or planning operations.
func NewN1DesignServer(ctx context.Context, dispatch sourceGenerationDispatch) (*mcp.Server, error) {
	if ctx == nil || ctx.Err() != nil || dispatch == nil || !observationwire.NativeDraftEnabled() {
		return nil, errors.New("private Design service unavailable")
	}
	server := newMCPServer()
	registerOpeningDesignTool(server, ctx, dispatch)
	return server, nil
}
