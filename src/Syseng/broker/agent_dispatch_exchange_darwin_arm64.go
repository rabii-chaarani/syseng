//go:build darwin && arm64

package broker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func forwardUnixAgentDispatch(ctx context.Context, forward func(context.Context, contracts.AgentDispatchPort) error, call contracts.AgentDispatch) (json.RawMessage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	dispatch := make(chan contracts.AgentDispatch, 1)
	replies := make(chan contracts.WorkflowReply, 1)
	done := make(chan error, 1)
	dispatch <- call
	close(dispatch)
	go func() { done <- forward(ctx, contracts.AgentDispatchPort{Dispatch: dispatch, Reply: replies}) }()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case err := <-done:
		if err != nil {
			return nil, err
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return encodeUnixAgentDispatchReply(replies)
}

func encodeUnixAgentDispatchReply(replies <-chan contracts.WorkflowReply) (json.RawMessage, error) {
	select {
	case reply := <-replies:
		data, err := json.Marshal(reply)
		if err == nil && bytes.Equal(data, []byte("null")) {
			return nil, errors.New("native dispatch peer returned no typed reply")
		}
		return data, err
	default:
		return nil, errors.New("native dispatch peer returned no typed reply")
	}
}
