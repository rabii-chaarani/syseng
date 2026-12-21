package broker

import (
	"errors"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func validatedContractReply(staged *bc.StagedWorkflowResult, id string) (api.WorkflowReply, error) {
	if staged == nil || len(staged.Effects) != 1 {
		return nil, errors.New("missing contract publication")
	}
	reply, ok := staged.Reply.(api.SourceGenerationReply)
	if !ok {
		return nil, errors.New("unexpected contract result")
	}
	expected, _, err := sourcepublication.ForReply(id, reply)
	if err != nil || expected != staged.Effects[0] {
		return nil, errors.New("unbound contract publication")
	}
	return reply, nil
}
