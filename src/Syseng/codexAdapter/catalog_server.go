package codexAdapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

// CatalogBinding resolves a protected host session's SDK request ID and operation
// to the independently observed attempt and a private, single-exchange broker lane.
// The lane must be retired when the supplied context ends.
type CatalogBinding func(context.Context, any, string) (contracts.AgentAttempt, contracts.AgentDispatchPortPeer, error)

type catalog struct {
	profile string
	bind    CatalogBinding
}

// NewCatalogServer creates a separate opt-in MCP endpoint for a trusted host profile.
// Disabled endpoints expose no tools. Native source-only endpoints remain separate.
func NewCatalogServer(enabled bool, profile string, bind CatalogBinding) (*mcp.Server, error) {
	server := mcp.NewServer(&mcp.Implementation{Name: "syseng-mcp-adapter", Version: "1"}, &mcp.ServerOptions{SupportedProtocolVersions: []string{sourceGenerationProtocolVersion}})
	if !enabled {
		return server, nil
	}
	if bind == nil || strings.TrimSpace(profile) == "" {
		return nil, errors.New("MCP catalog requires a trusted profile and broker binding")
	}
	c := catalog{profile, bind}
	for name, tool := range observationwire.CatalogTools() {
		server.AddTool(&mcp.Tool{Name: name, InputSchema: json.RawMessage(tool.Schema)}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return c.call(ctx, req, name, tool)
		})
	}
	return server, nil
}

func (c catalog) call(ctx context.Context, req *mcp.CallToolRequest, name string, tool observationwire.CatalogTool) (*mcp.CallToolResult, error) {
	request, err := observationwire.DecodeCatalogCall(name, req.Params.Arguments)
	if err != nil {
		return designToolError(err), nil
	}
	reply, err := c.exchange(ctx, req.GetID().Raw(), name, request)
	if err != nil {
		return designToolError(err), nil
	}
	if !tool.Accepts(reply) {
		return designToolError(fmt.Errorf("wrong reply for %s: %T", name, reply)), nil
	}
	if err := validateCatalogReply(reply); err != nil {
		return designToolError(err), nil
	}
	body, err := json.Marshal(reply)
	if err != nil {
		return designToolError(err), nil
	}
	return &mcp.CallToolResult{StructuredContent: json.RawMessage(body), Content: []mcp.Content{&mcp.TextContent{Text: string(body)}}}, nil
}

func validateCatalogReply(reply contracts.WorkflowReply) error {
	switch r := reply.(type) {
	case contracts.ScaffoldReply:
		if (r.Scaffold == nil) == (r.Blocker == nil) {
			return errors.New("scaffold reply must contain exactly one of scaffold or blocker")
		}
	case contracts.ComponentStructureReply:
		if (r.Structure == nil) == (r.Failure == nil) {
			return errors.New("component structure reply must contain exactly one of structure or failure")
		}
	}
	return nil
}
