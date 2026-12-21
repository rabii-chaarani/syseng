package codexAdapter

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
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
	server  *mcp.Server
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
	registerCatalog(catalog{server, profile, bind})
	return server, nil
}

func addCatalogTool[In contracts.AgentCall, Out contracts.WorkflowReply](c catalog, name string, schema any) {
	mcp.AddTool(c.server, &mcp.Tool{Name: name, InputSchema: schema}, func(ctx context.Context, req *mcp.CallToolRequest, request In) (*mcp.CallToolResult, any, error) {
		raw := req.Params.Arguments
		if !jsontext.Value(raw).IsValid() {
			return nil, nil, errors.New("invalid JSON tool arguments")
		}
		if err := validateNativeInput(name, raw); err != nil {
			return nil, nil, err
		}
		reply, err := c.exchange(ctx, req.GetID().Raw(), name, request)
		if err != nil {
			return nil, nil, err
		}
		typed, ok := reply.(Out)
		if !ok {
			return nil, nil, fmt.Errorf("wrong reply for %s: %T", name, reply)
		}
		if err := validateCatalogReply(typed); err != nil {
			return nil, nil, err
		}
		// The SDK serializes one object into both structuredContent and the text block.
		return nil, typed, nil
	})
}

func validateNativeInput(name string, raw json.RawMessage) error {
	switch name {
	case observationwire.DesignOperation:
		_, err := observationwire.DecodeOpeningDesignCall(raw)
		return err
	case sourceGenerationTool:
		_, err := decodeSourceGenerationRequest(name, raw)
		return err
	}
	return nil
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
