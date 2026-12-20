package repositoryAdapter_test

import (
	"context"
	"reflect"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestTraceProofRequiresOneEstablishedEndpoint(t *testing.T) {
	scope := bc.EvidenceScope{ProjectId: "p", SnapshotId: "r"}
	binding := bc.TraceEvidenceBinding{Repository: scope, Model: bc.BoundModelSelection{Scope: scope, ModelEntry: "model/main.sysml"}, Graph: bc.TraceRepositoryGraphSelection{Generation: new("g")}, EndpointKind: bc.EndpointKindFunctionEndpoint, SelectionKey: "Run"}
	call := bc.RepositoryEvidenceCall{Scope: scope, UseCaseId: "UC09", Exchange: &bc.EvidenceExchange{InvocationId: "i", RequestId: "r"}, TraceSelection: &binding}
	proof := &bc.TraceOutsideScopeProof{EndpointId: "alpha.Run", ScopeEvidenceId: "proof"}
	for _, tc := range []struct {
		name     string
		ids      []string
		complete bool
		unique   *string
		outside  *bc.TraceOutsideScopeProof
		valid    bool
	}{
		{"repeated observation", []string{"alpha.Run", "alpha.Run"}, true, nil, proof, true},
		{"direct proof", []string{"alpha.Run"}, false, new("alpha.Run"), proof, true},
		{"ambiguous", []string{"alpha.Run", "beta.Run"}, true, nil, nil, true},
		{"blank identity", []string{" "}, true, nil, nil, false},
		{"no match", nil, true, new("alpha.Run"), nil, false},
		{"wrong match", []string{"beta.Run"}, true, new("alpha.Run"), nil, false},
		{"ambiguous proof", []string{"alpha.Run", "beta.Run"}, false, new("alpha.Run"), nil, false},
		{"incomplete outside", []string{"alpha.Run"}, false, nil, proof, false},
		{"different outside", []string{"beta.Run"}, true, nil, proof, false},
		{"blank proof", []string{"alpha.Run"}, true, nil, &bc.TraceOutsideScopeProof{EndpointId: "alpha.Run", ScopeEvidenceId: " "}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lookup := &bc.TraceEndpointLookupResult{PinnedSelection: binding, EstablishedEndpointIds: tc.ids, Complete: tc.complete, UniqueEndpointId: tc.unique, OutsideScope: tc.outside}
			got := roundTripRepositoryEvidence(t, call, func(context.Context, bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
				return bc.RepositoryEvidenceResult{Scope: scope, Exchange: call.Exchange, GraphGeneration: new("g"), TraceSelection: lookup}, nil
			})
			if got.Exchange == nil || *got.Exchange != *call.Exchange || got.Scope != scope {
				t.Fatal("lost correlation")
			}
			if tc.valid {
				if !reflect.DeepEqual(got.TraceSelection, lookup) || len(got.Gaps) > 0 {
					t.Fatal("lost supported evidence")
				}
			} else if got.TraceSelection != nil || len(got.Gaps) == 0 {
				t.Fatal("accepted contradictory endpoint evidence")
			}
		})
	}
}

func TestTraceLinkRequiresExclusiveSelection(t *testing.T) {
	scope := bc.EvidenceScope{ProjectId: "p", SnapshotId: "r"}
	model := bc.BoundModelSelection{Scope: scope, ModelEntry: "model/main.sysml"}
	for _, mode := range []string{"blank selection", "mixed feature", "mixed model"} {
		binding := bc.TraceEvidenceBinding{Repository: scope, Model: model, Graph: bc.TraceRepositoryGraphSelection{Generation: new("g")}, EndpointKind: bc.EndpointKindFunctionEndpoint, SelectionKey: "Run"}
		call := bc.RepositoryEvidenceCall{Scope: scope, UseCaseId: "UC09", Exchange: &bc.EvidenceExchange{InvocationId: "i", RequestId: "r"}, TraceLinks: &bc.TraceRepositoryLinkCall{PinnedSelection: binding, EndpointId: "pkg.Run"}}
		switch mode {
		case "blank selection":
			call.TraceLinks.PinnedSelection.SelectionKey = " "
		case "mixed feature":
			call.Selection = []string{"Other"}
		case "mixed model":
			call.RelatedModel = &model
		}
		got := roundTripRepositoryEvidence(t, call, func(context.Context, bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
			t.Errorf("%s reached provider", mode)
			return bc.RepositoryEvidenceResult{}, nil
		})
		if got.Exchange == nil || *got.Exchange != *call.Exchange || len(got.Gaps) == 0 {
			t.Errorf("lost refusal for %s", mode)
		}
	}
}
