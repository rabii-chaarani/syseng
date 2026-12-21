package broker

import (
	"context"

	ag "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func computeContracts(ctx context.Context, model nativeSourceModelProvider, adapter modeladapter.Adapter, id string, call api.AgentDispatch, q api.GenerateSource) (api.WorkflowReply, error) {
	bound, failure, err := model.resolveSourceSelection(ctx, id, call.Attempt.Caller, adapter.Scope, q.Model.ModelEntry)
	if err != nil {
		return nil, err
	}
	d := nativeSourceWorkflowDispatch(id, call, q, adapter.Scope, bound, failure)
	exchange, err := nativeSourceEvidenceExchange(id)
	if err != nil {
		return nil, err
	}
	owner := func(ctx context.Context, p bc.WorkflowDispatchPort) error {
		return ag.RunContractOwner(ctx, p, func() (bc.EvidenceExchange, error) { return exchange, nil })
	}
	return stageContracts(ctx, adapter, d, exchange, owner)
}
