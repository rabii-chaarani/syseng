package codexAdapter

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const sourceGenerationProtocolVersion = "2025-11-25"

const sourceGenerationInputSchema = `{"type":"object","properties":{"model":{"type":"object","properties":{"modelEntry":{"type":"string"},"snapshotKey":{"type":"string"}},"required":["modelEntry","snapshotKey"],"additionalProperties":false},"targetLanguage":{"type":"string"}},"required":["model","targetLanguage"],"additionalProperties":false}`

func ServeSourceGenerationMCP(lifetime context.Context, enabled bool, dispatch func(context.Context, contracts.AgentCall) (contracts.WorkflowReply, error)) error {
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
	}
	return server.Run(lifetime, &mcp.StdioTransport{})
}

func sourceGenerationToolHandler(lifetime context.Context, dispatch func(context.Context, contracts.AgentCall) (contracts.WorkflowReply, error)) func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(requestCtx context.Context, call *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		invocationCtx, cancel := context.WithCancel(requestCtx)
		stopRootCancel := context.AfterFunc(lifetime, cancel)
		defer func() { stopRootCancel(); cancel() }()
		result, err := runSourceGeneration(invocationCtx, lifetime, call.Params.Arguments, dispatch)
		if err != nil {
			return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil
		}
		return &mcp.CallToolResult{
			StructuredContent: result.StructuredContent,
			Content:           []mcp.Content{&mcp.TextContent{Text: result.Content[0].Text}},
		}, nil
	}
}

func runSourceGeneration(ctx, lifetime context.Context, arguments json.RawMessage, dispatch func(context.Context, contracts.AgentCall) (contracts.WorkflowReply, error)) (SourceGenerationResult, error) {
	request, err := decodeSourceGenerationRequest(sourceGenerationTool, arguments)
	if err := errors.Join(err, ctx.Err(), lifetime.Err()); err != nil {
		return SourceGenerationResult{}, err
	}
	reply, err := dispatch(ctx, request)
	if err := errors.Join(err, ctx.Err(), lifetime.Err()); err != nil {
		return SourceGenerationResult{}, err
	}
	return projectSourceGenerationReply(sourceGenerationTool, reply)
}
