package verification_test

import (
	"context"
	"slices"
	"testing"
	"time"

	codeevidence "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	contracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestUC06DispatchUsesModelFactsAndOnlyProvenRepositoryLinks(t *testing.T) {
	request := investigateRequest("feature-a")
	var modelCall *brokercontracts.ModelEvidenceCall
	var repositoryCall *brokercontracts.RepositoryEvidenceCall
	result := runUC06(t, request,
		func(call *brokercontracts.ModelEvidenceCall) brokercontracts.ModelEvidenceResult {
			modelCall = call
			return modelFeatures(call, true)
		},
		func(call *brokercontracts.RepositoryEvidenceCall) brokercontracts.RepositoryEvidenceResult {
			repositoryCall = call
			key := "feature-a"
			generation := "graph-7"
			bound := *call.RelatedModel
			return brokercontracts.RepositoryEvidenceResult{
				Scope: call.Scope, MatchedModel: &bound, MatchedFeatureKey: &key, GraphGeneration: &generation,
				Links: modelvalue.List[brokercontracts.RealisationEvidence]{{FunctionId: "function-run", ActionId: "start", EstablishedInScope: true}},
			}
		})

	if result.err != nil {
		t.Fatal(result.err)
	}
	if modelCall == nil || modelCall.Operation != brokercontracts.ModelEvidenceOperationInspectFeatures || modelCall.Scope != result.dispatch.ModelEvidenceSelection.Scope || modelCall.FeatureSelection == nil || *modelCall.FeatureSelection != "feature-a" {
		t.Fatalf("model request did not use the trusted selection: %+v", modelCall)
	}
	if modelCall.Exchange == nil || *modelCall.Exchange != (brokercontracts.EvidenceExchange{InvocationId: "inv-1", RequestId: "model-1"}) {
		t.Fatalf("model exchange was not gateway-assigned: %+v", modelCall.Exchange)
	}
	if repositoryCall == nil || repositoryCall.UseCaseId != "UC06" || repositoryCall.Scope != *result.dispatch.RepositoryEvidenceScope || repositoryCall.RelatedModel == nil || *repositoryCall.RelatedModel != *result.dispatch.ModelEvidenceSelection || !slices.Equal(repositoryCall.Selection, modelvalue.List[string]{"feature-a"}) {
		t.Fatalf("repository request was not bound to the resolved feature: %+v", repositoryCall)
	}
	if repositoryCall.Exchange == nil || *repositoryCall.Exchange != (brokercontracts.EvidenceExchange{InvocationId: "inv-1", RequestId: "repository-1"}) {
		t.Fatalf("repository exchange was not gateway-assigned: %+v", repositoryCall.Exchange)
	}
	reply := investigationReply(t, result.staged)
	if reply.Context == nil || !slices.Equal(reply.Context.Actions, modelvalue.List[string]{"start"}) || !slices.Equal(reply.Context.Outcomes, modelvalue.List[string]{"ready"}) || !slices.Equal(reply.Context.Functions, modelvalue.List[string]{"function-run"}) || len(reply.Context.Gaps) != 0 || !slices.Equal(reply.Context.Comparisons, modelvalue.List[brokercontracts.SymptomRelation]{{Observation: "stuck", Expected: "ready"}}) {
		t.Fatalf("investigation context = %+v", reply.Context)
	}
}

func TestUC06DispatchRetainsModelFactsWhenRepositoryAttestationDoesNotMatch(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*brokercontracts.RepositoryEvidenceResult)
	}{
		{"repository snapshot", func(result *brokercontracts.RepositoryEvidenceResult) { result.Scope.SnapshotId = "stale-repo" }},
		{"model entry", func(result *brokercontracts.RepositoryEvidenceResult) {
			result.MatchedModel.ModelEntry = "model/stale.sysml"
		}},
		{"model project", func(result *brokercontracts.RepositoryEvidenceResult) {
			result.MatchedModel.Scope.ProjectId = "other-project"
		}},
		{"model snapshot", func(result *brokercontracts.RepositoryEvidenceResult) {
			result.MatchedModel.Scope.SnapshotId = "stale-model"
		}},
		{"canonical feature", func(result *brokercontracts.RepositoryEvidenceResult) { *result.MatchedFeatureKey = "feature-b" }},
		{"graph generation", func(result *brokercontracts.RepositoryEvidenceResult) { result.GraphGeneration = nil }},
		{"action identity", func(result *brokercontracts.RepositoryEvidenceResult) { result.Links[0].ActionId = "not-an-action" }},
		{"scope attestation", func(result *brokercontracts.RepositoryEvidenceResult) { result.Links[0].EstablishedInScope = false }},
	} {
		t.Run(test.name, func(t *testing.T) {
			result := runUC06(t, investigateRequest("feature-a"),
				func(call *brokercontracts.ModelEvidenceCall) brokercontracts.ModelEvidenceResult {
					return modelFeatures(call, true)
				},
				func(call *brokercontracts.RepositoryEvidenceCall) brokercontracts.RepositoryEvidenceResult {
					key, generation := "feature-a", "graph-7"
					bound := *call.RelatedModel
					evidence := brokercontracts.RepositoryEvidenceResult{
						Scope: call.Scope, MatchedModel: &bound, MatchedFeatureKey: &key, GraphGeneration: &generation,
						Links: modelvalue.List[brokercontracts.RealisationEvidence]{{FunctionId: "untrusted-function", ActionId: "start", EstablishedInScope: true}},
					}
					test.mutate(&evidence)
					return evidence
				})
			if result.err != nil {
				t.Fatal(result.err)
			}
			reply := investigationReply(t, result.staged)
			if reply.Context == nil || !slices.Equal(reply.Context.Actions, modelvalue.List[string]{"start"}) || !slices.Equal(reply.Context.Outcomes, modelvalue.List[string]{"ready"}) || len(reply.Context.Functions) != 0 || !slices.Contains(reply.Context.Gaps, "missing function") {
				t.Fatalf("unmatched repository attestation lost model facts or exposed a link: %+v", reply.Context)
			}
		})
	}
}

func TestUC06DispatchClarifiesWithoutAFeatureSelection(t *testing.T) {
	result := runUC06(t, investigateRequest(""), nil, nil)
	if result.err != nil {
		t.Fatal(result.err)
	}
	reply := investigationReply(t, result.staged)
	if reply.Clarification == nil || *reply.Clarification != "missing selection" || reply.Context != nil || result.modelCall != nil || result.repositoryCall != nil {
		t.Fatalf("missing selection result = %+v, model request = %+v, repository request = %+v", reply, result.modelCall, result.repositoryCall)
	}
}

func TestUC06DispatchReportsUnmatchedCompleteLookup(t *testing.T) {
	result := runUC06(t, investigateRequest("feature-a"), func(call *brokercontracts.ModelEvidenceCall) brokercontracts.ModelEvidenceResult {
		complete := true
		return brokercontracts.ModelEvidenceResult{Scope: call.Scope, FeatureLookupComplete: &complete}
	}, nil)
	if result.err != nil {
		t.Fatal(result.err)
	}
	reply := investigationReply(t, result.staged)
	if reply.Clarification == nil || *reply.Clarification != "no matching feature" || reply.Context != nil || result.repositoryCall != nil {
		t.Fatalf("complete empty lookup = %+v, repository request = %+v", reply, result.repositoryCall)
	}
}

func TestUC06DispatchKeepsAmbiguityFromIncompleteLookup(t *testing.T) {
	result := runUC06(t, investigateRequest("feature-a"), func(call *brokercontracts.ModelEvidenceCall) brokercontracts.ModelEvidenceResult {
		result := modelFeatures(call, false)
		result.Features = append(result.Features, result.Features[0])
		return result
	}, nil)
	if result.err != nil {
		t.Fatal(result.err)
	}
	reply := investigationReply(t, result.staged)
	if reply.Clarification == nil || *reply.Clarification != "ambiguous selection" || reply.Context != nil || result.repositoryCall != nil {
		t.Fatalf("incomplete ambiguous lookup = %+v, repository request = %+v", reply, result.repositoryCall)
	}
}

func TestUC06DispatchRetainsModelFactsWithoutRepositoryScope(t *testing.T) {
	request := investigateRequest("feature-a")
	request.Repository = nil
	result := runUC06(t, request, func(call *brokercontracts.ModelEvidenceCall) brokercontracts.ModelEvidenceResult {
		return modelFeatures(call, true)
	}, nil)
	if result.err != nil {
		t.Fatal(result.err)
	}
	reply := investigationReply(t, result.staged)
	if reply.Context == nil || !slices.Equal(reply.Context.Actions, modelvalue.List[string]{"start"}) || !slices.Equal(reply.Context.Outcomes, modelvalue.List[string]{"ready"}) || len(reply.Context.Functions) != 0 || !slices.Contains(reply.Context.Gaps, "missing function") || result.repositoryCall != nil {
		t.Fatalf("model-only investigation = %+v, repository request = %+v", reply.Context, result.repositoryCall)
	}
}

func TestUC06DispatchFailsClosedOnIncompleteFeatureLookup(t *testing.T) {
	result := runUC06(t, investigateRequest("feature-a"), func(call *brokercontracts.ModelEvidenceCall) brokercontracts.ModelEvidenceResult {
		return modelFeatures(call, false)
	}, nil)
	if result.err == nil || result.staged != nil || result.repositoryCall != nil {
		t.Fatalf("incomplete feature lookup returned a reply instead of an execution error: %+v", result)
	}
}

type uc06Run struct {
	dispatch       brokercontracts.WorkflowDispatch
	staged         *brokercontracts.StagedWorkflowResult
	modelCall      *brokercontracts.ModelEvidenceCall
	repositoryCall *brokercontracts.RepositoryEvidenceCall
	err            error
}

func runUC06(t *testing.T, request contracts.InvestigateFeature, respondModel func(*brokercontracts.ModelEvidenceCall) brokercontracts.ModelEvidenceResult, respondRepository func(*brokercontracts.RepositoryEvidenceCall) brokercontracts.RepositoryEvidenceResult) uc06Run {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dispatch := brokercontracts.WorkflowDispatch{
		InvocationId: "inv-1",
		Caller:       contracts.AuthenticatedCaller{PrincipalId: "engineer-1", ProjectId: "project-1", Role: contracts.CallerRoleEngineer},
		Request:      request,
		ModelEvidenceSelection: &brokercontracts.BoundModelSelection{
			Scope: brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "model-rev-1"}, ModelEntry: "model/system_model.sysml",
		},
	}
	if request.Repository != nil {
		dispatch.RepositoryEvidenceScope = &brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: request.Repository.SnapshotKey}
	}
	dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
	dispatches <- dispatch
	close(dispatches)
	staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
	modelRequests := make(chan *brokercontracts.ModelEvidenceCall, 1)
	modelEvidence := make(chan *brokercontracts.ModelEvidenceResult, 1)
	repositoryRequests := make(chan *brokercontracts.RepositoryEvidenceCall, 1)
	repositoryEvidence := make(chan *brokercontracts.RepositoryEvidenceResult, 1)
	port := brokercontracts.WorkflowDispatchPort{
		Dispatch: dispatches, Staged: staged, ModelRequest: modelRequests, ModelEvidence: modelEvidence,
		RepositoryRequest: repositoryRequests, RepositoryEvidence: repositoryEvidence,
	}

	var run uc06Run
	run.dispatch = dispatch
	if respondModel != nil || respondRepository != nil {
		go func() {
			if respondModel != nil {
				select {
				case call := <-modelRequests:
					run.modelCall = call
					call.Exchange = &brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "model-1"}
					result := respondModel(call)
					result.Exchange = call.Exchange
					modelEvidence <- &result
				case <-ctx.Done():
					return
				}
			}
			if respondRepository != nil {
				select {
				case call := <-repositoryRequests:
					run.repositoryCall = call
					call.Exchange = &brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "repository-1"}
					result := respondRepository(call)
					result.Exchange = call.Exchange
					repositoryEvidence <- &result
				case <-ctx.Done():
				}
			}
		}()
	}
	run.err = codeevidence.Run(ctx, port)
	if run.err == nil {
		select {
		case run.staged = <-staged:
		case <-ctx.Done():
			t.Fatal("UC06 owner did not stage a reply")
		}
	}
	return run
}

func investigateRequest(selection string) contracts.InvestigateFeature {
	var selected *string
	if selection != "" {
		selected = &selection
	}
	return contracts.InvestigateFeature{
		Model:      contracts.ModelSelection{ModelEntry: "model/system_model.sysml", SnapshotKey: "model-rev-1"},
		Repository: &contracts.SnapshotSelection{SnapshotKey: "repo-rev-1"},
		Selection:  selected,
		Symptoms:   modelvalue.List[string]{"stuck"},
	}
}

func modelFeatures(call *brokercontracts.ModelEvidenceCall, complete bool) brokercontracts.ModelEvidenceResult {
	lookupComplete := complete
	return brokercontracts.ModelEvidenceResult{
		Scope:                 call.Scope,
		FeatureLookupComplete: &lookupComplete,
		Features: modelvalue.List[brokercontracts.FeatureEvidence]{
			{
				SelectionKey: "feature-a", Actions: modelvalue.List[string]{"start"}, Outcomes: modelvalue.List[string]{"ready"},
				Functions: modelvalue.List[string]{"model-provided-untrusted-function"},
				Relations: modelvalue.List[brokercontracts.SymptomRelation]{{Observation: "stuck", Expected: "ready"}},
			},
		},
	}
}

func investigationReply(t *testing.T, result *brokercontracts.StagedWorkflowResult) contracts.InvestigationReply {
	t.Helper()
	if result == nil {
		t.Fatal("UC06 owner did not stage a workflow result")
	}
	reply, ok := result.Reply.(contracts.InvestigationReply)
	if !ok {
		t.Fatalf("staged reply = %T, want typed InvestigationReply", result.Reply)
	}
	return reply
}
