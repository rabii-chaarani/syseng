package broker

import (
	"context"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/contractproof"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func stageContracts(ctx context.Context, adapter modeladapter.Adapter, d bc.WorkflowDispatch, exchange bc.EvidenceExchange, owner func(context.Context, bc.WorkflowDispatchPort) error) (api.WorkflowReply, error) {
	bound, id := d.ModelEvidenceSelection, d.InvocationId
	ctx, attest := contractproof.Enroll(ctx)
	var reply api.WorkflowReply
	peer := func(ctx context.Context, p bc.WorkflowDispatchPortPeer) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case p.Dispatch <- d:
		}
		if bound != nil {
			if err := inspectContracts(ctx, p, adapter, *bound, exchange, attest); err != nil {
				return err
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case staged := <-p.Staged:
			result, err := validatedContractReply(staged, id)
			reply = result
			return err
		}
	}
	err := WithGenerationOperations(ctx, peer, owner)
	return reply, err
}
