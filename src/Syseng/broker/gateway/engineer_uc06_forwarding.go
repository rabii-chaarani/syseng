package gateway

import (
	"context"
	"errors"
	"fmt"
	"strings"

	codeevidence "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func (admission *EngineerUC06Admission) admitSelectedInvestigation(
	ctx context.Context,
	caller contracts.AuthenticatedCaller,
	request contracts.InvestigateFeature,
	invocationID string,
) (contracts.InvestigationReply, error) {
	if request.Selection == nil || strings.TrimSpace(*request.Selection) == "" {
		return contracts.InvestigationReply{}, errors.New("UC06 selected investigation requires a feature selection")
	}
	if admission.modelRunner == nil {
		return contracts.InvestigationReply{}, errors.New("UC06 selected investigation requires configured model evidence ports")
	}
	bound, err := admission.resolveEngineerModel(ctx, caller, request, invocationID)
	if err != nil {
		return contracts.InvestigationReply{}, err
	}
	repositoryScope, err := admission.resolveEngineerRepository(ctx, caller, request.Repository, invocationID)
	if err != nil {
		return contracts.InvestigationReply{}, err
	}

	ownerPort, ownerPeer := newEngineerUC06Lane()
	ownerCtx, cancelOwner := context.WithCancel(ctx)
	ownerDone := make(chan error, 1)
	go func() { ownerDone <- codeevidence.Run(ownerCtx, ownerPort) }()
	finished := false
	defer func() {
		cancelOwner()
		if !finished {
			<-ownerDone
		}
	}()

	boundCopy := *bound
	dispatch := brokercontracts.WorkflowDispatch{InvocationId: invocationID, Caller: caller, Request: request, ModelEvidenceSelection: &boundCopy}
	if repositoryScope != nil {
		scopeCopy := *repositoryScope
		dispatch.RepositoryEvidenceScope = &scopeCopy
	}
	if err := sendEngineerPort(ctx, ownerPeer.Dispatch, dispatch); err != nil {
		close(ownerPeer.Dispatch)
		return contracts.InvestigationReply{}, err
	}
	close(ownerPeer.Dispatch)

	for {
		select {
		case <-ctx.Done():
			return contracts.InvestigationReply{}, ctx.Err()
		case err := <-ownerDone:
			finished = true
			if err == nil {
				return contracts.InvestigationReply{}, errors.New("UC06 Code Evidence owner stopped without a reply")
			}
			return contracts.InvestigationReply{}, err
		case result, ok := <-ownerPeer.Staged:
			if !ok {
				return contracts.InvestigationReply{}, errors.New("UC06 Code Evidence reply port is closed")
			}
			if err := ctx.Err(); err != nil {
				return contracts.InvestigationReply{}, err
			}
			if result == nil {
				return contracts.InvestigationReply{}, errors.New("UC06 Code Evidence returned no reply")
			}
			if len(result.Effects) != 0 {
				return contracts.InvestigationReply{}, errors.New("UC06 Code Evidence returned unapproved effects")
			}
			reply, ok := result.Reply.(contracts.InvestigationReply)
			if !ok {
				return contracts.InvestigationReply{}, fmt.Errorf("UC06 Code Evidence returned %T", result.Reply)
			}
			cancelOwner()
			<-ownerDone
			finished = true
			return reply, nil
		case call, ok := <-ownerPeer.ModelRequest:
			if !ok {
				return contracts.InvestigationReply{}, errors.New("UC06 Code Evidence model request port is closed")
			}
			result, err := admission.forwardEngineerModelEvidence(ctx, invocationID, *bound, *request.Selection, call)
			if err != nil {
				return contracts.InvestigationReply{}, err
			}
			if err := sendEngineerPort(ownerCtx, ownerPeer.ModelEvidence, result); err != nil {
				return contracts.InvestigationReply{}, fmt.Errorf("return UC06 model evidence: %w", err)
			}
		case call, ok := <-ownerPeer.RepositoryRequest:
			if !ok {
				return contracts.InvestigationReply{}, errors.New("UC06 Code Evidence repository request port is closed")
			}
			result, err := admission.forwardEngineerRepositoryEvidence(ctx, invocationID, *bound, repositoryScope, *request.Selection, call)
			if err != nil {
				return contracts.InvestigationReply{}, err
			}
			if err := sendEngineerPort(ownerCtx, ownerPeer.RepositoryEvidence, result); err != nil {
				return contracts.InvestigationReply{}, fmt.Errorf("return UC06 repository evidence: %w", err)
			}
		}
	}
}

func (admission *EngineerUC06Admission) resolveEngineerModel(
	ctx context.Context,
	caller contracts.AuthenticatedCaller,
	request contracts.InvestigateFeature,
	invocationID string,
) (*brokercontracts.BoundModelSelection, error) {
	exchange := engineerExchange(invocationID, "model-selection")
	call := &brokercontracts.ModelSelectionResolutionCall{
		Exchange: exchange, Caller: caller, SnapshotKey: request.Model.SnapshotKey,
		ModelEntry: request.Model.ModelEntry, Operation: brokercontracts.ModelEvidenceOperationInspectFeatures,
	}
	requests := make(chan *brokercontracts.ModelSelectionResolutionCall)
	results := make(chan *brokercontracts.ModelSelectionResolutionResult)
	result, err := runEngineerProviderOperation(
		ctx, "model selection", admission.modelRunner,
		brokercontracts.ModelEvidencePort{ResolveSelection: requests, ResolvedSelection: results},
		requests, results, call,
	)
	if err != nil {
		return nil, fmt.Errorf("send UC06 model selection: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if result == nil || result.Exchange != exchange {
		return nil, errors.New("UC06 model selection exchange does not match the gateway assignment")
	}
	if result.Blocker != nil || result.ReadFailure != nil || result.Bound == nil {
		return nil, errors.New("UC06 model selection could not be resolved")
	}
	bound := *result.Bound
	if bound.Scope.ProjectId != caller.ProjectId || strings.TrimSpace(bound.Scope.SnapshotId) == "" || strings.TrimSpace(bound.ModelEntry) == "" {
		return nil, errors.New("UC06 model selection was resolved outside the admitted project or without an exact entry")
	}
	return &bound, nil
}

func (admission *EngineerUC06Admission) resolveEngineerRepository(
	ctx context.Context,
	caller contracts.AuthenticatedCaller,
	selection *contracts.SnapshotSelection,
	invocationID string,
) (*brokercontracts.EvidenceScope, error) {
	if selection == nil || admission.repositoryRunner == nil {
		return nil, nil
	}
	exchange := engineerExchange(invocationID, "repository-selection")
	call := &brokercontracts.RepositorySelectionResolutionCall{Exchange: exchange, Caller: caller, SnapshotKey: selection.SnapshotKey}
	requests := make(chan *brokercontracts.RepositorySelectionResolutionCall)
	results := make(chan *brokercontracts.RepositorySelectionResolutionResult)
	result, err := runEngineerProviderOperation(
		ctx, "repository selection", admission.repositoryRunner,
		brokercontracts.RepositoryEvidencePort{ResolveSelection: requests, ResolvedSelection: results},
		requests, results, call,
	)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if result == nil || result.Exchange != exchange {
		return nil, errors.New("UC06 repository selection exchange does not match the gateway assignment")
	}
	if result.Blocker != nil || result.Scope == nil {
		return nil, nil
	}
	if result.Scope.ProjectId != caller.ProjectId || strings.TrimSpace(result.Scope.SnapshotId) == "" {
		return nil, errors.New("UC06 repository selection was resolved outside the admitted project or without an immutable scope")
	}
	scope := *result.Scope
	return &scope, nil
}

func (admission *EngineerUC06Admission) forwardEngineerModelEvidence(
	ctx context.Context,
	invocationID string,
	bound brokercontracts.BoundModelSelection,
	selection string,
	call *brokercontracts.ModelEvidenceCall,
) (*brokercontracts.ModelEvidenceResult, error) {
	if call == nil || call.Operation != brokercontracts.ModelEvidenceOperationInspectFeatures || call.Scope != bound.Scope || call.ModelEntry != bound.ModelEntry || call.FeatureSelection == nil || *call.FeatureSelection != selection {
		return nil, errors.New("UC06 Code Evidence model request does not match the admitted selection")
	}
	exchange := engineerExchange(invocationID, "model-inspect-features")
	call.Exchange = &exchange
	providerCall := *call
	providerExchange := exchange
	providerCall.Exchange = &providerExchange
	featureSelection := selection
	providerCall.FeatureSelection = &featureSelection
	requests := make(chan brokercontracts.ModelEvidenceCall)
	results := make(chan brokercontracts.ModelEvidenceResult)
	result, err := runEngineerProviderOperation(
		ctx, "model evidence", admission.modelRunner,
		brokercontracts.ModelEvidencePort{Request: requests, Result: results},
		requests, results, providerCall,
	)
	if err != nil {
		return nil, fmt.Errorf("send UC06 model evidence: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if call.Exchange == nil || *call.Exchange != exchange || result.Exchange == nil || *result.Exchange != exchange || result.Scope != bound.Scope {
		return nil, errors.New("UC06 model evidence exchange or scope does not match the gateway assignment")
	}
	if result.Blocker != nil {
		return nil, errors.New("UC06 model evidence provider refused the selected lookup")
	}
	for _, feature := range result.Features {
		if feature.SelectionKey != selection {
			return nil, errors.New("UC06 model evidence returned a different feature selection")
		}
	}
	result.Exchange = &exchange
	return &result, nil
}

func (admission *EngineerUC06Admission) forwardEngineerRepositoryEvidence(
	ctx context.Context,
	invocationID string,
	bound brokercontracts.BoundModelSelection,
	repositoryScope *brokercontracts.EvidenceScope,
	selection string,
	call *brokercontracts.RepositoryEvidenceCall,
) (*brokercontracts.RepositoryEvidenceResult, error) {
	if repositoryScope == nil || call == nil || call.Scope != *repositoryScope || call.UseCaseId != "UC06" || len(call.Selection) != 1 || call.Selection[0] != selection || call.RelatedModel == nil || *call.RelatedModel != bound {
		return nil, errors.New("UC06 Code Evidence repository request does not match the admitted selection")
	}
	exchange := engineerExchange(invocationID, "repository-query")
	call.Exchange = &exchange
	providerCall := *call
	providerExchange := exchange
	providerCall.Exchange = &providerExchange
	providerCall.Selection = append(modelvalue.List[string](nil), call.Selection...)
	model := bound
	providerCall.RelatedModel = &model
	requests := make(chan brokercontracts.RepositoryEvidenceCall)
	results := make(chan brokercontracts.RepositoryEvidenceResult)
	result, err := runEngineerProviderOperation(
		ctx, "repository evidence", admission.repositoryRunner,
		brokercontracts.RepositoryEvidencePort{Request: requests, Result: results},
		requests, results, providerCall,
	)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		// The optional repository lane can fail without discarding model-owned facts.
		return &brokercontracts.RepositoryEvidenceResult{Scope: *repositoryScope, Exchange: &exchange}, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if call.Exchange == nil || *call.Exchange != exchange || result.Exchange == nil || *result.Exchange != exchange {
		return nil, errors.New("UC06 repository evidence exchange does not match the gateway assignment")
	}
	// Code Evidence owns link attestation and retains model facts when repository provenance is incomplete.
	result.Exchange = &exchange
	return &result, nil
}

func newEngineerUC06Lane() (brokercontracts.WorkflowDispatchPort, brokercontracts.WorkflowDispatchPortPeer) {
	dispatch := make(chan brokercontracts.WorkflowDispatch)
	staged := make(chan *brokercontracts.StagedWorkflowResult)
	modelRequest := make(chan *brokercontracts.ModelEvidenceCall)
	modelEvidence := make(chan *brokercontracts.ModelEvidenceResult)
	repositoryRequest := make(chan *brokercontracts.RepositoryEvidenceCall)
	repositoryEvidence := make(chan *brokercontracts.RepositoryEvidenceResult)
	return brokercontracts.WorkflowDispatchPort{
		Dispatch: dispatch, Staged: staged, ModelRequest: modelRequest, ModelEvidence: modelEvidence,
		RepositoryRequest: repositoryRequest, RepositoryEvidence: repositoryEvidence,
	}, brokercontracts.WorkflowDispatchPortPeer{
		Dispatch: dispatch, Staged: staged, ModelRequest: modelRequest, ModelEvidence: modelEvidence,
		RepositoryRequest: repositoryRequest, RepositoryEvidence: repositoryEvidence,
	}
}

func engineerExchange(invocationID, request string) brokercontracts.EvidenceExchange {
	return brokercontracts.EvidenceExchange{InvocationId: invocationID, RequestId: invocationID + ":" + request}
}

// Fresh ports keep late provider replies attached to the operation that created them.
func runEngineerProviderOperation[Port, Request, Result any](
	ctx context.Context,
	name string,
	runner func(context.Context, Port) error,
	port Port,
	requests chan Request,
	results <-chan Result,
	request Request,
) (result Result, err error) {
	if runner == nil {
		return result, fmt.Errorf("UC06 %s provider is unavailable", name)
	}
	operationCtx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- runner(operationCtx, port) }()
	runnerDone := false
	defer func() {
		close(requests)
		cancel()
		if !runnerDone {
			<-done
		}
	}()
	select {
	case <-ctx.Done():
		return result, ctx.Err()
	case runErr := <-done:
		runnerDone = true
		return result, providerStoppedWithoutReply(name, runErr)
	case requests <- request:
	}
	select {
	case <-ctx.Done():
		return result, ctx.Err()
	case response, ok := <-results:
		if !ok {
			return result, fmt.Errorf("UC06 %s result port is closed", name)
		}
		if err := ctx.Err(); err != nil {
			var zero Result
			return zero, err
		}
		return response, nil
	case runErr := <-done:
		runnerDone = true
		if err := ctx.Err(); err != nil {
			var zero Result
			return zero, err
		}
		select {
		case response, ok := <-results:
			if ok {
				return response, nil
			}
		default:
		}
		return result, providerStoppedWithoutReply(name, runErr)
	}
}

func providerStoppedWithoutReply(name string, err error) error {
	if err == nil {
		return fmt.Errorf("UC06 %s provider stopped without a reply", name)
	}
	return fmt.Errorf("UC06 %s provider stopped without a reply: %w", name, err)
}

func sendEngineerPort[T any](ctx context.Context, port chan<- T, value T) (err error) {
	if port == nil {
		return errors.New("UC06 provider request port is unavailable")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	defer func() {
		if recover() != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				err = ctxErr
			} else {
				err = errors.New("UC06 provider request port is closed")
			}
		}
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case port <- value:
		return nil
	}
}
