package codexAdapter

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

// NewCatalogServer creates a separate opt-in MCP endpoint for a trusted host profile.
// Disabled endpoints expose no tools. Native source-only endpoints remain separate.
func NewCatalogServer(enabled bool, profile string, bind CatalogBinding) (*mcp.Server, error) {
	server := newMCPServer()
	if !enabled {
		return server, nil
	}
	if bind == nil || strings.TrimSpace(profile) == "" {
		return nil, errors.New("MCP catalog requires a trusted profile and broker binding")
	}
	for name, tool := range observationwire.CatalogTools() {
		server.AddTool(&mcp.Tool{Name: name, InputSchema: json.RawMessage(tool.Schema)}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return callCatalog(ctx, req, profile, bind, name, tool)
		})
	}
	return server, nil
}

func callCatalog(ctx context.Context, req *mcp.CallToolRequest, profile string, bind CatalogBinding, name string, tool observationwire.CatalogTool) (*mcp.CallToolResult, error) {
	request, err := observationwire.DecodeCatalogCall(name, req.Params.Arguments)
	if err != nil {
		return designToolError(err), nil
	}
	reply, err := exchangeCatalog(ctx, profile, bind, req.GetID().Raw(), name, request)
	if err != nil {
		return designToolError(err), nil
	}
	return catalogReply(name, tool, reply)
}

// ServeCatalogMCP runs in the trusted launcher's adapter child. The supplied
// binding carries requests over its separately authenticated dispatch channel.
func ServeCatalogMCP(ctx context.Context, enabled bool, profile string, bind CatalogBinding) error {
	if ctx == nil {
		return errors.New("catalog server requires a lifetime")
	}
	server, err := NewCatalogServer(enabled, profile, bind)
	if err != nil {
		return err
	}
	return server.Run(ctx, &mcp.StdioTransport{})
}
