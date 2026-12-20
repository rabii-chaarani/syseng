package codexAdapter

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

const designInputSchema = `{
	"type":"object","additionalProperties":false,
	"properties":{
		"problemInput":{"type":"object","additionalProperties":false,"properties":{"text":{"type":"string"},"supportingMaterialReferences":{"type":"array","items":{"type":"string"}}}},
		"needsInput":{"type":"object","additionalProperties":false,"properties":{
			"problemContext":{"type":"string"},"affectedStakeholders":{"$ref":"#/$defs/strings"},
			"desiredOutcomes":{"$ref":"#/$defs/strings"},"rationale":{"$ref":"#/$defs/strings"},
			"examples":{"$ref":"#/$defs/strings"},"signsOfSuccess":{"$ref":"#/$defs/strings"},
			"knownConstraints":{"$ref":"#/$defs/strings"},"openQuestions":{"$ref":"#/$defs/strings"}}},
		"simulation":{"type":"object","additionalProperties":false,"properties":{
			"modelKey":{"type":"string"},"scenarioKey":{"type":"string"},"suppliedInputs":{"$ref":"#/$defs/strings"}}},
		"draft":{"type":"object","additionalProperties":false,"required":["stageName","baseRevision","files"],
			"properties":{"stageName":{"type":"string"},"baseRevision":{"type":"string"},"files":{"type":"array","minItems":1,"items":{"type":"object","required":["path","contents"],"additionalProperties":false,"properties":{"path":{"type":"string"},"contents":{"type":"string"}}}}}}
	},
	"$defs":{"strings":{"type":"array","items":{"type":"string"}}}
	}`

func registerOpeningDesignTool(server *mcp.Server, lifetime context.Context, dispatch sourceGenerationDispatch) {
	server.AddTool(&mcp.Tool{Name: observationwire.DesignOperation, InputSchema: json.RawMessage(designInputSchema)},
		func(ctx context.Context, call *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			ctx, cancel := context.WithCancel(ctx)
			defer cancel()
			stop := context.AfterFunc(lifetime, cancel)
			defer stop()
			return runOpeningDesign(ctx, lifetime, call, dispatch)
		})
}

func runOpeningDesign(ctx, lifetime context.Context, call *mcp.CallToolRequest, dispatch sourceGenerationDispatch) (*mcp.CallToolResult, error) {
	request, err := observationwire.DecodeOpeningDesignCall(call.Params.Arguments)
	if err := errors.Join(err, ctx.Err(), lifetime.Err()); err != nil {
		return designToolError(err), nil
	}
	reply, err := dispatch(ctx, call.GetID().Raw(), request)
	if err := errors.Join(err, ctx.Err(), lifetime.Err()); err != nil {
		return designToolError(err), nil
	}
	typed, ok := reply.(contracts.DesignReply)
	if !ok {
		return designToolError(errors.New("broker did not return a typed design reply")), nil
	}
	body, err := json.Marshal(typed)
	if err != nil {
		return nil, err
	}
	return &mcp.CallToolResult{StructuredContent: typed, Content: []mcp.Content{&mcp.TextContent{Text: string(body)}}}, nil
}

func designToolError(err error) *mcp.CallToolResult {
	return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}
}
