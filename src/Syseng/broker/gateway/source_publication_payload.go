package gateway

import (
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func checkedSourcePayload(invocationID string, staged *brokercontracts.StagedWorkflowResult) ([]byte, error) {
	if staged == nil || len(staged.Effects) != 1 {
		return nil, nil
	}
	reply, ok := typedSourceReply(staged.Reply)
	if !ok {
		return nil, nil
	}
	effect, encoded, err := sourcepublication.ForReply(invocationID, reply)
	if err != nil || effect != staged.Effects[0] {
		return nil, err
	}
	return encoded, nil
}

func typedSourceReply(reply contracts.WorkflowReply) (contracts.SourceGenerationReply, bool) {
	switch reply := reply.(type) {
	case contracts.SourceGenerationReply:
		return reply, true
	case *contracts.SourceGenerationReply:
		if reply != nil {
			return *reply, true
		}
	}
	return contracts.SourceGenerationReply{}, false
}
