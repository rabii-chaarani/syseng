package broker

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	repositoryadapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type nativeSourceInvocation struct {
	repository  nativeSourceRepositoryProvider
	model       nativeSourceModelProvider
	scope       brokercontracts.EvidenceScope
	selection   *brokercontracts.BoundModelSelection
	readFailure *brokercontracts.SourceGenerationSelectionReadFailure
	input       *repositoryadapter.MaterializedModelInput
}

func runNativeSourceInvocation(ctx context.Context, providers nativeGoProviders, invocationID string,
	call contracts.AgentDispatch,
) (staged *brokercontracts.StagedWorkflowResult, resultErr error) {
	request, err := nativeSourceRequest(invocationID, call)
	if err != nil {
		return nil, err
	}
	run, err := newNativeSourceProviderRun(ctx)
	if err != nil {
		return nil, err
	}
	var input *repositoryadapter.MaterializedModelInput
	defer func() {
		resultErr = errors.Join(resultErr, run.stop())
		if input != nil {
			resultErr = errors.Join(resultErr, input.Close())
		}
		if resultErr != nil {
			staged = nil
		}
	}()
	state, err := providers.prepare(run, invocationID, call.Attempt.Caller, request)
	input = state.input
	if err != nil {
		return nil, err
	}
	dispatch := nativeSourceWorkflowDispatch(invocationID, call, request, state.scope, state.selection, state.readFailure)
	return runNativeSourceOwner(run, dispatch, state.model, state.repository)
}

func (providers nativeGoProviders) prepare(run *nativeSourceProviderRun, invocationID string,
	caller contracts.AuthenticatedCaller, request contracts.GenerateSource,
) (nativeSourceInvocation, error) {
	state := nativeSourceInvocation{repository: startNativeSourceRepositoryProvider(run, providers)}
	scope, err := state.repository.resolveSelection(run.ctx, invocationID, caller, request.Model.SnapshotKey)
	if err != nil {
		return state, err
	}
	input, err := providers.reader.MaterializeModelInput(run.ctx, scope, request.Model.ModelEntry, providers.scratchParent)
	if err != nil {
		return state, err
	}
	state.scope, state.input = scope, input
	state.model = startNativeSourceModelProvider(run, providers.sysml, scope, input.SnapshotRoot)
	state.selection, state.readFailure, err = state.model.resolveSourceSelection(run.ctx, invocationID, caller, scope, request.Model.ModelEntry)
	return state, err
}
