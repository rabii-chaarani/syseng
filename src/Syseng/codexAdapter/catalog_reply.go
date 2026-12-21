package codexAdapter

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func catalogReply(name string, tool observationwire.CatalogTool, reply contracts.WorkflowReply) (*mcp.CallToolResult, error) {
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
