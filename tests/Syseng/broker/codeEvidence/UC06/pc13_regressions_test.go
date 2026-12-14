package verification_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	codeevidence "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	contracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestUC06UsesResolvedCanonicalModelAndRepositorySelections(t *testing.T) {
	request := investigateRequest("feature-a")
	request.Model.SnapshotKey = "model-alias"
	request.Model.ModelEntry = "caller/model-entry"
	request.Repository = &contracts.SnapshotSelection{SnapshotKey: "repo-alias"}
	modelBinding := &brokercontracts.BoundModelSelection{
		Scope:      brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "model-canonical-id"},
		ModelEntry: "resolved/model.sysml",
	}
	repositoryBinding := &brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "repo-canonical-id"}
	dispatch := pc13UC06Dispatch(request, modelBinding, repositoryBinding)

	result := runPC13UC06(t, dispatch,
		func(call *brokercontracts.ModelEvidenceCall) brokercontracts.ModelEvidenceResult {
			return pc13ModelEvidence(call, modelvalue.List[brokercontracts.FeatureEvidence]{{
				SelectionKey: "feature-a", Actions: modelvalue.List[string]{"start"}, Outcomes: modelvalue.List[string]{"ready"},
			}})
		},
		func(call *brokercontracts.RepositoryEvidenceCall) brokercontracts.RepositoryEvidenceResult {
			key, generation := "feature-a", "graph-canonical"
			bound := *call.RelatedModel
			return brokercontracts.RepositoryEvidenceResult{
				Scope: call.Scope, MatchedModel: &bound, MatchedFeatureKey: &key, GraphGeneration: &generation,
				Links: modelvalue.List[brokercontracts.RealisationEvidence]{{FunctionId: "function-canonical", ActionId: "start", EstablishedInScope: true}},
			}
		})

	if result.err != nil {
		t.Fatal(result.err)
	}
	if result.modelCall == nil || result.modelCall.Scope != modelBinding.Scope || result.modelCall.ModelEntry != modelBinding.ModelEntry {
		t.Fatalf("model request did not use the gateway binding: %+v", result.modelCall)
	}
	if result.repositoryCall == nil || result.repositoryCall.Scope != *repositoryBinding || result.repositoryCall.RelatedModel == nil || *result.repositoryCall.RelatedModel != *modelBinding {
		t.Fatalf("repository request did not use the resolved bindings: %+v", result.repositoryCall)
	}
	reply := investigationReply(t, result.staged)
	if reply.Context == nil || !slices.Equal(reply.Context.Functions, modelvalue.List[string]{"function-canonical"}) {
		t.Fatalf("canonical provider results were not retained: %+v", reply.Context)
	}
}

func TestUC06CopiesProviderGapsBeforeAddingMissingFunction(t *testing.T) {
	providerStorage := []string{"provider-gap", "provider-owned-unused-slot"}
	providerGaps := providerStorage[:1:2]
	request := investigateRequest("feature-a")
	request.Repository = nil
	dispatch := pc13UC06Dispatch(request,
		&brokercontracts.BoundModelSelection{Scope: brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "model-rev-1"}, ModelEntry: "model/system_model.sysml"},
		nil,
	)
	result := runPC13UC06(t, dispatch, func(call *brokercontracts.ModelEvidenceCall) brokercontracts.ModelEvidenceResult {
		return pc13ModelEvidence(call, modelvalue.List[brokercontracts.FeatureEvidence]{{
			SelectionKey: "feature-a", Actions: modelvalue.List[string]{"start"}, Outcomes: modelvalue.List[string]{"ready"}, Gaps: providerGaps,
		}})
	}, nil)

	if result.err != nil {
		t.Fatal(result.err)
	}
	if providerStorage[1] != "provider-owned-unused-slot" {
		t.Fatalf("UC06 mutated the provider's gap backing array: %q", providerStorage)
	}
	reply := investigationReply(t, result.staged)
	if reply.Context == nil || !slices.Equal(reply.Context.Gaps, modelvalue.List[string]{"provider-gap", "missing function"}) {
		t.Fatalf("missing-function gap was not added: %+v", reply.Context)
	}
}

func TestUC06AlreadyCanceledContextLeavesDispatchQueued(t *testing.T) {
	dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
	dispatch := pc13UC06Dispatch(investigateRequest("feature-a"),
		&brokercontracts.BoundModelSelection{Scope: brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "model-rev-1"}, ModelEntry: "model/system_model.sysml"},
		nil,
	)
	dispatches <- dispatch
	modelRequests := make(chan *brokercontracts.ModelEvidenceCall, 1)
	repositoryRequests := make(chan *brokercontracts.RepositoryEvidenceCall, 1)
	staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
	for range 32 {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		err := codeevidence.Run(ctx, brokercontracts.WorkflowDispatchPort{
			Dispatch: dispatches, Staged: staged, ModelRequest: modelRequests, ModelEvidence: make(chan *brokercontracts.ModelEvidenceResult),
			RepositoryRequest: repositoryRequests,
		})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Run error = %v, want context.Canceled", err)
		}
		if len(dispatches) == 0 || len(modelRequests) != 0 || len(repositoryRequests) != 0 || len(staged) != 0 {
			break
		}
	}
	if len(dispatches) != 1 || len(modelRequests) != 0 || len(repositoryRequests) != 0 || len(staged) != 0 {
		t.Fatalf("canceled run consumed work or produced output: dispatches=%d model=%d repository=%d staged=%d", len(dispatches), len(modelRequests), len(repositoryRequests), len(staged))
	}
}

func TestUC06AlreadyCanceledContextDoesNotReturnNilForClosedDispatch(t *testing.T) {
	dispatches := make(chan brokercontracts.WorkflowDispatch)
	close(dispatches)
	for range 32 {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		err := codeevidence.Run(ctx, brokercontracts.WorkflowDispatchPort{Dispatch: dispatches})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Run error = %v, want context.Canceled", err)
		}
	}
}

func TestUC06ClosedOutboundChannelsReturnErrors(t *testing.T) {
	t.Run("model request", func(t *testing.T) {
		request := investigateRequest("feature-a")
		dispatches := pc13DispatchQueue(pc13UC06Dispatch(request,
			&brokercontracts.BoundModelSelection{Scope: brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "model-rev-1"}, ModelEntry: "model/system_model.sysml"},
			nil,
		))
		modelRequests := make(chan *brokercontracts.ModelEvidenceCall)
		close(modelRequests)
		err, panicked := runPC13CapturePanic(context.Background(), brokercontracts.WorkflowDispatchPort{
			Dispatch: dispatches, Staged: make(chan *brokercontracts.StagedWorkflowResult, 1), ModelRequest: modelRequests,
			ModelEvidence: make(chan *brokercontracts.ModelEvidenceResult),
		})
		assertClosedUC06PortError(t, err, panicked)
	})

	t.Run("repository request", func(t *testing.T) {
		request := investigateRequest("feature-a")
		dispatch := pc13UC06Dispatch(request,
			&brokercontracts.BoundModelSelection{Scope: brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "model-rev-1"}, ModelEntry: "model/system_model.sysml"},
			&brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "repo-rev-1"},
		)
		dispatches := pc13DispatchQueue(dispatch)
		modelRequests := make(chan *brokercontracts.ModelEvidenceCall)
		modelEvidence := make(chan *brokercontracts.ModelEvidenceResult)
		go func() {
			call := <-modelRequests
			call.Exchange = &brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "model-pc13"}
			result := pc13ModelEvidence(call, modelvalue.List[brokercontracts.FeatureEvidence]{{
				SelectionKey: "feature-a", Actions: modelvalue.List[string]{"start"}, Outcomes: modelvalue.List[string]{"ready"},
			}})
			result.Exchange = call.Exchange
			modelEvidence <- &result
		}()
		repositoryRequests := make(chan *brokercontracts.RepositoryEvidenceCall)
		close(repositoryRequests)
		err, panicked := runPC13CapturePanic(context.Background(), brokercontracts.WorkflowDispatchPort{
			Dispatch: dispatches, Staged: make(chan *brokercontracts.StagedWorkflowResult, 1),
			ModelRequest: modelRequests, ModelEvidence: modelEvidence, RepositoryRequest: repositoryRequests,
			RepositoryEvidence: make(chan *brokercontracts.RepositoryEvidenceResult, 1),
		})
		assertClosedUC06PortError(t, err, panicked)
	})

	t.Run("staged result", func(t *testing.T) {
		dispatches := pc13DispatchQueue(pc13UC06Dispatch(investigateRequest(""), nil, nil))
		staged := make(chan *brokercontracts.StagedWorkflowResult)
		close(staged)
		err, panicked := runPC13CapturePanic(context.Background(), brokercontracts.WorkflowDispatchPort{Dispatch: dispatches, Staged: staged})
		assertClosedUC06PortError(t, err, panicked)
	})
}

type pc13ModelResponder func(*brokercontracts.ModelEvidenceCall) brokercontracts.ModelEvidenceResult
type pc13RepositoryResponder func(*brokercontracts.RepositoryEvidenceCall) brokercontracts.RepositoryEvidenceResult

type pc13UC06RunResult struct {
	modelCall      *brokercontracts.ModelEvidenceCall
	repositoryCall *brokercontracts.RepositoryEvidenceCall
	staged         *brokercontracts.StagedWorkflowResult
	err            error
}

func runPC13UC06(t *testing.T, dispatch brokercontracts.WorkflowDispatch, model pc13ModelResponder, repository pc13RepositoryResponder) pc13UC06RunResult {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	modelRequests := make(chan *brokercontracts.ModelEvidenceCall)
	modelEvidence := make(chan *brokercontracts.ModelEvidenceResult)
	repositoryRequests := make(chan *brokercontracts.RepositoryEvidenceCall)
	repositoryEvidence := make(chan *brokercontracts.RepositoryEvidenceResult)
	staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
	result := pc13UC06RunResult{}
	if model != nil || repository != nil {
		go func() {
			if model != nil {
				select {
				case call := <-modelRequests:
					result.modelCall = call
					call.Exchange = &brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "model-pc13"}
					response := model(call)
					response.Exchange = call.Exchange
					modelEvidence <- &response
				case <-ctx.Done():
					return
				}
			}
			if repository != nil {
				select {
				case call := <-repositoryRequests:
					result.repositoryCall = call
					call.Exchange = &brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "repository-pc13"}
					response := repository(call)
					response.Exchange = call.Exchange
					repositoryEvidence <- &response
				case <-ctx.Done():
				}
			}
		}()
	}
	dispatches := pc13DispatchQueue(dispatch)
	result.err = codeevidence.Run(ctx, brokercontracts.WorkflowDispatchPort{
		Dispatch: dispatches, Staged: staged, ModelRequest: modelRequests, ModelEvidence: modelEvidence,
		RepositoryRequest: repositoryRequests, RepositoryEvidence: repositoryEvidence,
	})
	if result.err == nil {
		select {
		case result.staged = <-staged:
		case <-ctx.Done():
			t.Fatal("UC06 owner did not stage a reply")
		}
	}
	return result
}

func pc13UC06Dispatch(request contracts.InvestigateFeature, model *brokercontracts.BoundModelSelection, repository *brokercontracts.EvidenceScope) brokercontracts.WorkflowDispatch {
	return brokercontracts.WorkflowDispatch{
		InvocationId: "inv-pc13",
		Caller:       contracts.AuthenticatedCaller{PrincipalId: "engineer-pc13", ProjectId: "project-1", Role: contracts.CallerRoleEngineer},
		Request:      request, ModelEvidenceSelection: model, RepositoryEvidenceScope: repository,
	}
}

func pc13DispatchQueue(dispatch brokercontracts.WorkflowDispatch) <-chan brokercontracts.WorkflowDispatch {
	dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
	dispatches <- dispatch
	close(dispatches)
	return dispatches
}

func pc13ModelEvidence(call *brokercontracts.ModelEvidenceCall, features modelvalue.List[brokercontracts.FeatureEvidence]) brokercontracts.ModelEvidenceResult {
	complete := true
	return brokercontracts.ModelEvidenceResult{Scope: call.Scope, FeatureLookupComplete: &complete, Features: features}
}

func runPC13CapturePanic(ctx context.Context, port brokercontracts.WorkflowDispatchPort) (err error, panicked bool) {
	defer func() {
		if recover() != nil {
			panicked = true
		}
	}()
	return codeevidence.Run(ctx, port), false
}

func assertClosedUC06PortError(t *testing.T, err error, panicked bool) {
	t.Helper()
	if panicked || err == nil || errors.Is(err, context.Canceled) || !strings.Contains(strings.ToLower(err.Error()), "closed") {
		t.Fatalf("Run error = %v, panicked = %t, want a closed-channel error", err, panicked)
	}
}
