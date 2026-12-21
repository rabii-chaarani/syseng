package broker

import (
	"context"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func stageSetup(run *nativeSourceProviderRun, model nativeSourceModelProvider, dispatch bc.WorkflowDispatch, owner func(context.Context, bc.WorkflowDispatchPort) error) (reply api.WorkflowReply, err error) {
	gatewayPeer := func(ctx context.Context, p bc.WorkflowDispatchPortPeer) error {
		if _, ok := dispatch.Request.(api.GenerateComponentStructure); ok {
			run.start("structure evidence", func() error { return model.bridge(run.ctx, p.ModelRequest, p.ModelEvidence) })
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case p.Dispatch <- dispatch:
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case result := <-p.Staged:
			if result == nil || result.Reply == nil || len(result.Effects) != 0 {
				return errors.New("unexpected setup effects or missing reply")
			}
			reply = result.Reply
			return nil
		}
	}
	err = WithGenerationOperations(run.ctx, gatewayPeer, owner)
	return reply, err
}
