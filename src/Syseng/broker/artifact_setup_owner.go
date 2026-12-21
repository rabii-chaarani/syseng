package broker

import (
	"context"

	ag "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func runSetupOwner(run *nativeSourceProviderRun, model nativeSourceModelProvider, adapter modeladapter.Adapter, dispatch bc.WorkflowDispatch, selection api.ModelSelection) (reply api.WorkflowReply, err error) {
	var owner func(context.Context, bc.WorkflowDispatchPort) error
	switch dispatch.Request.(type) {
	case api.GenerateScaffold:
		submission, err := adapter.ScaffoldSubmission(run.ctx, *dispatch.ModelEvidenceSelection)
		if err != nil {
			return nil, err
		}
		evidence := ag.ScaffoldEvidence{InvocationID: dispatch.InvocationId, Caller: dispatch.Caller, Requested: selection, Selection: *dispatch.ModelEvidenceSelection, Submission: submission}
		owner = func(ctx context.Context, p bc.WorkflowDispatchPort) error {
			_, err := ag.RunScaffoldOwner(ctx, p, evidence)
			return err
		}
	case api.GenerateComponentStructure:
		inspect, err := nativeSourceEvidenceExchange(dispatch.InvocationId)
		if err != nil {
			return nil, err
		}
		owner = func(ctx context.Context, p bc.WorkflowDispatchPort) error {
			return ag.RunComponentStructureOwner(ctx, p, inspect)
		}
	}
	return stageSetup(run, model, dispatch, owner)
}
