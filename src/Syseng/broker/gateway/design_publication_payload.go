package gateway

import (
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func checkedDesignPayload(invocationID string, staged *brokercontracts.StagedWorkflowResult) ([]byte, error) {
	if staged == nil || len(staged.Effects) != 1 {
		return nil, nil
	}
	reply, ok := staged.Reply.(contracts.DesignReply)
	if !ok {
		return nil, nil
	}
	effect, body, err := sourcepublication.ForDesignReply(invocationID, reply)
	if err != nil || effect != staged.Effects[0] {
		return nil, err
	}
	return body, nil
}
