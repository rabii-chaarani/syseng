package repositoryAdapter_test

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	repositoryAdapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	modelvalue "github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestRunScopesExaminationToRequestedSnapshot(t *testing.T) {
	requested := contracts.EvidenceScope{ProjectId: "project-a", SnapshotId: strings.Repeat("a", 40)}
	generation := "generation-current"
	providerGaps := make(modelvalue.List[string], 1, 2)
	providerGaps[0] = "provider gap"

	staleExamination := &contracts.Examination{SnapshotId: strings.Repeat("b", 40), Scope: "changed file", Accessible: true}
	matchingExamination := &contracts.Examination{SnapshotId: requested.SnapshotId, Scope: "changed file", Accessible: true}
	cases := []struct {
		name         string
		observation  contracts.RepositoryEvidenceResult
		want         contracts.RepositoryEvidenceResult
		providerGaps modelvalue.List[string]
	}{
		{
			name: "mismatched examination snapshot becomes a scoped gap",
			observation: contracts.RepositoryEvidenceResult{
				Scope:           requested,
				GraphGeneration: &generation,
				Features:        modelvalue.List[contracts.FeatureEvidence]{{SelectionKey: "feature"}},
				Links:           modelvalue.List[contracts.RealisationEvidence]{{FunctionId: "function"}},
				Change:          &contracts.ChangeEvidence{StateId: "state"},
				Dependencies:    &contracts.RepositoryEvidence{Elements: modelvalue.List[string]{"element"}},
				EditTargets:     modelvalue.List[contracts.EditEvidence]{{EditRole: "target"}},
				Examination:     staleExamination,
				Gaps:            providerGaps,
			},
			want: contracts.RepositoryEvidenceResult{
				Scope:           requested,
				GraphGeneration: &generation,
				Features:        modelvalue.List[contracts.FeatureEvidence]{{SelectionKey: "feature"}},
				Links:           modelvalue.List[contracts.RealisationEvidence]{{FunctionId: "function"}},
				Change:          &contracts.ChangeEvidence{StateId: "state"},
				Dependencies:    &contracts.RepositoryEvidence{Elements: modelvalue.List[string]{"element"}},
				EditTargets:     modelvalue.List[contracts.EditEvidence]{{EditRole: "target"}},
				Gaps:            modelvalue.List[string]{"provider gap", "repository examination snapshot does not match the request"},
			},
			providerGaps: providerGaps,
		},
		{
			name: "matching examination snapshot is preserved",
			observation: contracts.RepositoryEvidenceResult{
				Scope: requested, GraphGeneration: &generation, Examination: matchingExamination,
			},
			want: contracts.RepositoryEvidenceResult{
				Scope: requested, GraphGeneration: &generation, Examination: matchingExamination,
			},
		},
		{
			name: "valid empty result is preserved",
			observation: contracts.RepositoryEvidenceResult{
				Scope: requested, GraphGeneration: &generation,
			},
			want: contracts.RepositoryEvidenceResult{
				Scope: requested, GraphGeneration: &generation,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			requests := make(chan contracts.RepositoryEvidenceCall)
			results := make(chan contracts.RepositoryEvidenceResult)
			done := make(chan struct{})
			go func() {
				defer close(done)
				repositoryAdapter.Run(ctx, contracts.RepositoryEvidencePort{Request: requests, Result: results}, func(context.Context, contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error) {
					return tc.observation, nil
				})
			}()

			select {
			case requests <- contracts.RepositoryEvidenceCall{Scope: requested, UseCaseId: "UC14"}:
			case <-time.After(time.Second):
				t.Fatal("adapter did not receive the typed request")
			}

			var got contracts.RepositoryEvidenceResult
			select {
			case got = <-results:
			case <-time.After(time.Second):
				t.Fatal("adapter did not return the typed result")
			}
			cancel()
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("adapter did not stop after cancellation")
			}

			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("result = %#v, want %#v", got, tc.want)
			}
			if tc.providerGaps != nil && tc.providerGaps[:2][1] != "" {
				t.Fatalf("adapter mutated provider-owned gap storage: %v", tc.providerGaps[:2])
			}
		})
	}
}
