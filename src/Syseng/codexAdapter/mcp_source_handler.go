package codexAdapter

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func sourceGenerationToolHandler(lifetime context.Context, dispatch sourceGenerationDispatch) func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(requestCtx context.Context, call *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		invocationCtx, cancel := context.WithCancel(requestCtx)
		stopRootCancel := context.AfterFunc(lifetime, cancel)
		defer func() { stopRootCancel(); cancel() }()
		result, err := runSourceGeneration(invocationCtx, lifetime, call.GetID().Raw(), call.Params.Arguments, dispatch)
		if err != nil {
			return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil
		}
		return &mcp.CallToolResult{
			StructuredContent: result.StructuredContent,
			Content:           []mcp.Content{&mcp.TextContent{Text: result.Content[0].Text}},
		}, nil
	}
}

func runSourceGeneration(ctx, lifetime context.Context, requestID any, arguments json.RawMessage, dispatch sourceGenerationDispatch) (SourceGenerationResult, error) {
	request, err := decodeSourceGenerationRequest(sourceGenerationTool, arguments)
	if err := errors.Join(err, ctx.Err(), lifetime.Err()); err != nil {
		return SourceGenerationResult{}, err
	}
	reply, err := dispatch(ctx, requestID, request)
	if err := errors.Join(err, ctx.Err(), lifetime.Err()); err != nil {
		return SourceGenerationResult{}, err
	}
	return projectSourceGenerationReply(sourceGenerationTool, reply)
}
