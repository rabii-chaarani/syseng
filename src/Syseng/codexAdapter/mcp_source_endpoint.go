package codexAdapter

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const sourceGenerationProtocolVersion = "2025-11-25"

const sourceGenerationInputSchema = `{"type":"object","properties":{"model":{"type":"object","properties":{"modelEntry":{"type":"string"},"snapshotKey":{"type":"string"}},"required":["modelEntry","snapshotKey"],"additionalProperties":false},"targetLanguage":{"type":"string"}},"required":["model","targetLanguage"],"additionalProperties":false}`

func serveSourceGenerationMCP(lifetime context.Context, enabled bool, dispatch sourceGenerationDispatch, designEnabled bool) error {
	if lifetime == nil || enabled && dispatch == nil {
		return errors.New("endpoint context and enabled responder are required")
	}

	server := mcp.NewServer(
		&mcp.Implementation{Name: "syseng-mcp-adapter", Version: "1"},
		&mcp.ServerOptions{SupportedProtocolVersions: []string{sourceGenerationProtocolVersion}},
	)
	if enabled {
		server.AddTool(&mcp.Tool{Name: sourceGenerationTool, InputSchema: json.RawMessage(sourceGenerationInputSchema)},
			sourceGenerationToolHandler(lifetime, dispatch))
		if designEnabled {
			registerOpeningDesignTool(server, lifetime, dispatch)
		}
	}
	return server.Run(lifetime, &mcp.StdioTransport{})
}
