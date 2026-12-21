package broker

import (
	"context"
	"crypto/rand"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func computeSetup(ctx context.Context, adapter modeladapter.Adapter, call api.AgentDispatch) (reply api.WorkflowReply, err error) {
	_, selection, err := setupRequest(call.Request)
	if err != nil {
		return nil, err
	}
	run, err := newNativeSourceProviderRun(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, run.stop()) }()
	model := startNativeSourceModelProvider(run, adapter.SysML, adapter.Scope, adapter.SnapshotRoot)
	dispatch := bc.WorkflowDispatch{InvocationId: rand.Text(), Caller: call.Attempt.Caller, Attempt: &call.Attempt, Request: call.Request.(api.WorkflowCall)}
	if selection.SnapshotKey != adapter.Scope.SnapshotId || dispatch.Caller.ProjectId != adapter.Scope.ProjectId {
		return nil, errors.New("setup outside enrolled snapshot")
	}
	if q, ok := call.Request.(api.GenerateSource); ok {
		return computeContracts(run.ctx, model, adapter, dispatch.InvocationId, call, q)
	}
	bound, _, err := model.resolveSelection(run.ctx, dispatch.InvocationId, dispatch.Caller, adapter.Scope, selection.ModelEntry, bc.ModelEvidenceOperationInspectStructure)
	if err != nil || bound == nil {
		return nil, errors.New("artifact setup could not bind model selection")
	}
	dispatch.ModelEvidenceSelection = bound
	return runSetupOwner(run, model, adapter, dispatch, selection)
}
