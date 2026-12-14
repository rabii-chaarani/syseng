package codexAdapter

import (
	"context"
	"encoding/json"
	"errors"
)

func (sender *AgentDispatchSender) exchange(ctx context.Context, frame agentDispatchFrame) (json.RawMessage, error) {
	conn, err := sender.connect(ctx)
	if err != nil {
		return nil, errors.Join(err, ctx.Err())
	}
	if conn == nil {
		return nil, errors.New("agent dispatch connector returned no protected connection")
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := json.NewEncoder(conn).Encode(frame); err != nil {
		return nil, errors.Join(err, ctx.Err())
	}
	payload, err := readAgentDispatchReply(conn)
	if err := errors.Join(err, ctx.Err()); err != nil {
		return nil, err
	}
	return payload, nil
}
