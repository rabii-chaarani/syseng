package repositoryAdapter_test

import (
	"context"
	"slices"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestFeatureLinkBinding(t *testing.T) {
	scope := bc.EvidenceScope{ProjectId: "p", SnapshotId: "repo"}
	bound := bc.BoundModelSelection{Scope: bc.EvidenceScope{ProjectId: "p", SnapshotId: "model"}, ModelEntry: "model/main.sysml"}
	link := bc.RealisationEvidence{FunctionId: "demo.Run", ActionId: "Demo::Run", EstablishedInScope: true}
	for _, mode := range []string{"valid", "wrong model", "wrong feature", "unverified", "no exchange", "cross-project", "mixed request", "mixed result", "foreign operation"} {
		t.Run(mode, func(t *testing.T) {
			model := bound
			call := bc.RepositoryEvidenceCall{Scope: scope, UseCaseId: "UC06", Exchange: &bc.EvidenceExchange{InvocationId: "i", RequestId: "q"}, Selection: []string{"Demo::Run"}, RelatedModel: &model}
			switch mode {
			case "no exchange":
				call.Exchange = nil
			case "cross-project":
				model.Scope.ProjectId = "other"
			case "mixed request":
				call.TraceSelection = &bc.TraceEvidenceBinding{}
			case "foreign operation":
				call.UseCaseId = "UC13"
				call.RelatedModel = nil
			}
			observed := bc.RepositoryEvidenceResult{Scope: scope, Exchange: call.Exchange, MatchedModel: new(bound), MatchedFeatureKey: new("Demo::Run"), GraphGeneration: new("g"), Links: []bc.RealisationEvidence{link}, Gaps: []string{"partial"}}
			switch mode {
			case "wrong model":
				observed.MatchedModel.ModelEntry = "other.sysml"
			case "wrong feature":
				*observed.MatchedFeatureKey = "Other"
			case "unverified":
				observed.Links = append(observed.Links, bc.RealisationEvidence{FunctionId: "other"})
			case "mixed result":
				observed.TraceLinks = &bc.TraceRepositoryLinkResult{}
			}
			called := false
			got := roundTripRepositoryEvidence(t, call, func(context.Context, bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
				called = true
				return observed, nil
			})
			if mode == "valid" || mode == "unverified" {
				observed.Links[0].FunctionId = "changed"
				observed.Gaps[0] = "changed"
				observed.MatchedModel.ModelEntry = "changed"
				*observed.MatchedFeatureKey = "changed"
				if !slices.Equal(got.Links, []bc.RealisationEvidence{link}) || got.MatchedModel == nil || *got.MatchedModel != bound || got.MatchedFeatureKey == nil || *got.MatchedFeatureKey != "Demo::Run" || !slices.Contains(got.Gaps, "partial") {
					t.Fatal("lost verified link or retained mutable evidence")
				}
				if mode == "unverified" && !slices.Contains(got.Gaps, "unverified implementation link omitted") {
					t.Fatal("missing omission gap")
				}
				return
			}
			if (mode == "no exchange" || mode == "cross-project" || mode == "mixed request") && called {
				t.Error("invalid request reached provider")
			}
			if len(got.Links) > 0 || got.TraceLinks != nil || got.MatchedModel != nil || got.MatchedFeatureKey != nil || len(got.Gaps) == 0 {
				t.Fatal("returned evidence from another binding")
			}
		})
	}
}
