package codexAdapter

import (
	"context"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Send projects one typed call and returns only its protected broker reply.
func (sender *AgentDispatchSender) Send(ctx context.Context, id any, call contracts.AgentCall) (contracts.WorkflowReply, error) {
	if sender == nil || sender.connect == nil || ctx == nil {
		return nil, errors.New("agent dispatch sender is unavailable")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	frame, err := sender.request(id, call)
	if err != nil {
		return nil, err
	}
	payload, err := sender.exchange(ctx, frame)
	if err != nil {
		return nil, err
	}
	reply, err := sender.decode(call, payload)
	if err := errors.Join(err, ctx.Err()); err != nil {
		return nil, err
	}
	if reply == nil {
		return nil, errors.New("agent dispatch returned no typed reply")
	}
	return reply, nil
}
