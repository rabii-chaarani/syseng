//go:build darwin && arm64

package repositoryAdapter_test

import (
	"context"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestRunGoModuleRejectsUnboundRequestsBeforeObservation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*contracts.RepositoryEvidenceCall)
	}{
		{"wrong use case", func(call *contracts.RepositoryEvidenceCall) { call.UseCaseId = "UC12" }},
		{"missing directory", func(call *contracts.RepositoryEvidenceCall) { call.GoPackageDirectory = nil }},
		{"missing exchange", func(call *contracts.RepositoryEvidenceCall) { call.Exchange = nil }},
		{"incomplete exchange", func(call *contracts.RepositoryEvidenceCall) { call.Exchange.RequestId = "" }},
		{"other project", func(call *contracts.RepositoryEvidenceCall) { call.RelatedModel.Scope.ProjectId = "other-project" }},
		{"other commit", func(call *contracts.RepositoryEvidenceCall) {
			call.RelatedModel.Scope.SnapshotId = strings.Repeat("c", 40)
		}},
		{"noncanonical entry", func(call *contracts.RepositoryEvidenceCall) { call.RelatedModel.ModelEntry = "model/./entry.sysml" }},
		{"escaping directory", func(call *contracts.RepositoryEvidenceCall) { *call.GoPackageDirectory = "../other" }},
		{"mixed request evidence", func(call *contracts.RepositoryEvidenceCall) { call.Selection = modelvalue.List[string]{"unexpected"} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			call := goModulePortControlRequest()
			tc.change(&call)
			observed := 0
			result := exchangeGoModuleCall(t, call, func(_ context.Context, request contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error) {
				observed++
				return goModulePortControlReceipt(request), nil
			})
			requireGoModuleFailure(t, result)
			if observed != 0 {
				t.Fatalf("unbound request reached the provider %d times", observed)
			}
		})
	}
}

func TestRunGoModuleRejectsMismatchedObservationsAndKeepsGraphRoute(t *testing.T) {
	graphGeneration := "verified-graph"
	for _, tc := range []struct {
		name   string
		change func(*contracts.RepositoryEvidenceResult)
	}{
		{"other exchange", func(result *contracts.RepositoryEvidenceResult) { result.Exchange.RequestId = "other" }},
		{"other scope", func(result *contracts.RepositoryEvidenceResult) { result.Scope.ProjectId = "other" }},
		{"other directory", func(result *contracts.RepositoryEvidenceResult) { result.GoModule.PackageDirectory = "other" }},
		{"other model entry", func(result *contracts.RepositoryEvidenceResult) {
			result.MatchedModel = &contracts.BoundModelSelection{Scope: result.Scope, ModelEntry: "model/different.sysml"}
		}},
		{"trace mixed with module", func(result *contracts.RepositoryEvidenceResult) {
			result.TraceSelection = &contracts.TraceEndpointLookupResult{}
		}},
		{"examination mixed with module", func(result *contracts.RepositoryEvidenceResult) {
			result.Examination = &contracts.Examination{}
		}},
		{"graph mixed with module", func(result *contracts.RepositoryEvidenceResult) { result.GraphGeneration = &graphGeneration }},
		{"generic blocker mixed with module", func(result *contracts.RepositoryEvidenceResult) { result.Gaps = modelvalue.List[string]{"blocked"} }},
		{"unavailable still carries module path", func(result *contracts.RepositoryEvidenceResult) {
			result.GoModule.Status = contracts.GoModuleStatusUnavailable
		}},
		{"out-of-scope enclosing directory", func(result *contracts.RepositoryEvidenceResult) { *result.GoModule.Root = "elsewhere" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			call := goModulePortControlRequest()
			result := exchangeGoModuleCall(t, call, func(_ context.Context, request contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error) {
				observation := goModulePortControlReceipt(request)
				tc.change(&observation)
				return observation, nil
			})
			requireGoModuleFailure(t, result)
		})
	}
	call := goModulePortControlRequest()
	call.UseCaseId = "UC12"
	call.GoPackageDirectory = nil
	result := exchangeGoModuleCall(t, call, func(_ context.Context, request contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error) {
		observation := goModulePortControlReceipt(goModulePortControlRequest())
		observation.GraphGeneration = &graphGeneration
		observation.Dependencies = &contracts.RepositoryEvidence{Elements: modelvalue.List[string]{"graph fact"}}
		return observation, nil
	})
	if result.GraphGeneration == nil || *result.GraphGeneration != graphGeneration || result.Dependencies == nil ||
		len(result.Dependencies.Elements) != 1 || result.GoModule != nil || len(result.Gaps) != 0 {
		t.Fatalf("existing graph result did not retain its generation and facts: %+v", result)
	}
}

func goModulePortControlRequest() contracts.RepositoryEvidenceCall {
	selection := contracts.BoundModelSelection{
		Scope: contracts.EvidenceScope{ProjectId: "fixture", SnapshotId: strings.Repeat("a", 40)}, ModelEntry: "model/entry.sysml",
	}
	return newGoModuleRequest(selection, "future/child")
}

func goModulePortControlReceipt(request contracts.RepositoryEvidenceCall) contracts.RepositoryEvidenceResult {
	exchange := *request.Exchange
	root, modulePath := ".", "example.invalid/port-control"
	return contracts.RepositoryEvidenceResult{
		Scope: request.Scope, Exchange: &exchange,
		GoModule: &contracts.GoModuleObservation{
			PackageDirectory: *request.GoPackageDirectory, Status: contracts.GoModuleStatusResolved,
			Root: &root, ModulePath: &modulePath,
		},
	}
}

func TestRunGoModuleKeepsAdmissionIndependentOfTheObserver(t *testing.T) {
	call := goModulePortControlRequest()
	originalExchange, originalDirectory := *call.Exchange, *call.GoPackageDirectory
	result := exchangeGoModuleCall(t, call, func(_ context.Context, request contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error) {
		request.Exchange.RequestId = "rewritten"
		*request.GoPackageDirectory = "rewritten"
		return goModulePortControlReceipt(request), nil
	})
	requireGoModuleFailure(t, result)
	if *call.Exchange != originalExchange || *call.GoPackageDirectory != originalDirectory {
		t.Fatal("the provider rewrote the original admitted exchange or directory")
	}
}
