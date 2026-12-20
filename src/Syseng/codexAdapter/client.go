package codexAdapter

import (
	"context"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Client serves the typed MCP port for either host profile. Its zero value is disabled.
type Client struct {
	Enabled bool
	Handle  func(context.Context, contracts.AgentCall) (contracts.WorkflowReply, error)
}

// ServeOne processes a single exchange. The caller owns both channels and
// serializes calls on a port so replies stay paired with their requests.
func (c Client) ServeOne(ctx context.Context, port contracts.McpToolPort) error {
	return exchange(ctx, port, c)
}

func exchange(ctx context.Context, port contracts.McpToolPort, client Client) error {
	if !client.Enabled {
		return errors.New("MCP client port is disabled")
	}
	if ctx == nil || client.Handle == nil || port.Request == nil || port.Reply == nil {
		return errors.New("MCP client requires a context, handler and complete port")
	}
	request, err := receiveRequest(ctx, port.Request)
	if err != nil {
		return err
	}
	reply, err := client.Handle(ctx, request)
	if err != nil {
		return err
	}
	if missingValue(reply) {
		return errors.New("nil MCP reply")
	}
	return sendReply(ctx, port.Reply, reply)
}
