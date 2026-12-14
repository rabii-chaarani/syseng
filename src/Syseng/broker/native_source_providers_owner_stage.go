package broker

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func receiveNativeSourceOwnerStage(ctx context.Context, staged <-chan *brokercontracts.StagedWorkflowResult) (*brokercontracts.StagedWorkflowResult, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case result, ok := <-staged:
		if !ok || result == nil {
			return nil, errors.New("UC05 source owner returned no staged result")
		}
		if _, ok := nativeSourceReply(result.Reply); !ok {
			return nil, errors.New("UC05 source owner returned a non-source reply")
		}
		return result, nil
	}
}

func nativeSourceReply(reply contracts.WorkflowReply) (contracts.SourceGenerationReply, bool) {
	switch value := reply.(type) {
	case contracts.SourceGenerationReply:
		return value, true
	case *contracts.SourceGenerationReply:
		if value != nil {
			return *value, true
		}
	}
	return contracts.SourceGenerationReply{}, false
}
