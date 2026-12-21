package codexAdapter

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

const sourceGenerationProtocolVersion = "2025-11-25"

const sourceGenerationInputSchema = observationwire.SourceGenerationInputSchema

func serveSourceGenerationMCP(lifetime context.Context, enabled bool, dispatch sourceGenerationDispatch, designEnabled bool) error {
	if lifetime == nil || enabled && dispatch == nil {
		return errors.New("endpoint context and enabled responder are required")
	}

	server := newMCPServer()
	if enabled {
		server.AddTool(&mcp.Tool{Name: sourceGenerationTool, InputSchema: json.RawMessage(sourceGenerationInputSchema)},
			sourceGenerationToolHandler(lifetime, dispatch))
		if designEnabled {
			registerOpeningDesignTool(server, lifetime, dispatch)
		}
	}
	return server.Run(lifetime, &mcp.StdioTransport{})
}

func newMCPServer() *mcp.Server {
	return mcp.NewServer(
		&mcp.Implementation{Name: "syseng-mcp-adapter", Version: "1"},
		&mcp.ServerOptions{SupportedProtocolVersions: []string{sourceGenerationProtocolVersion}},
	)
}
