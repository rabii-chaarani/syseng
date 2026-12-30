package codexAdapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	wire "github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

// ServeExaminationMCP registers the pair on an enrolled native endpoint.
func ServeExaminationMCP(ctx context.Context, sender *AgentDispatchSender, design bool, scope, snapshot string) error {
	if ctx == nil || sender == nil || scope == "" || snapshot == "" || !wire.NativeExaminationEnabled() {
		return errors.New("examination profile unavailable")
	}
	server := newMCPServer()
	if design {
		registerOpeningDesignTool(server, ctx, sender.Send)
	}
	tools := wire.CatalogTools()
	for _, name := range []string{wire.ExamineOperation, wire.ValidateOperation} {
		tool := tools[name]
		description := fmt.Sprintf("Examine the registered source and test evidence. Use repository.snapshotKey %q and scope %q or one of its subdirectories. Report the examined revision, citations and gaps.", snapshot, scope)
		if name == wire.ValidateOperation {
			description = "Check exact SysML v2 draft strings in order for the examinationId returned by syseng_examine_codebase. Return each receipt, findings and blockers."
		}
		server.AddTool(&mcp.Tool{Name: name, Description: description, InputSchema: json.RawMessage(tool.Schema)}, func(callCtx context.Context, call *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			run, cancel := context.WithCancel(callCtx)
			defer cancel()
			stop := context.AfterFunc(ctx, cancel)
			defer stop()
			request, err := wire.DecodeCatalogCall(name, call.Params.Arguments)
			if err != nil {
				return designToolError(err), nil
			}
			reply, err := sender.Send(run, call.GetID().Raw(), request)
			if err := errors.Join(err, ctx.Err(), run.Err()); err != nil {
				return designToolError(err), nil
			}
			return catalogReply(name, tool, reply)
		})
	}
	return server.Run(ctx, &mcp.StdioTransport{})
}
