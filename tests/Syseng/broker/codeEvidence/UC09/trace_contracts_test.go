package verification_test

import (
	"encoding/json"
	"testing"

	codeevidencecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestUC09TraceEvidenceContracts(t *testing.T) {
	generation := "graph-r3"
	bindGraph := true
	graph := brokercontracts.TraceRepositoryGraphSelection{Generation: &generation}
	binding := brokercontracts.TraceEvidenceBinding{
		Graph:        graph,
		EndpointKind: brokercontracts.EndpointKindFunctionEndpoint,
		SelectionKey: "function:save",
	}
	outside := brokercontracts.TraceOutsideScopeProof{
		EndpointId:      "function:save",
		ScopeEvidenceId: "scope-record-17",
	}
	lookup := brokercontracts.TraceEndpointLookupResult{
		PinnedSelection:        binding,
		EstablishedEndpointIds: modelvalue.List[string]{"function:save"},
		Complete:               true,
		OutsideScope:           &outside,
	}
	linkCall := brokercontracts.TraceRepositoryLinkCall{
		PinnedSelection: binding,
		EndpointId:      outside.EndpointId,
	}
	actionCall := brokercontracts.TraceActionVerificationCall{
		ForEndpoint:       linkCall,
		ProposedActionIds: modelvalue.List[string]{"action:save"},
	}

	var compatibleEndpointKind codeevidencecontracts.EndpointKind = codeevidencecontracts.EndpointKindFunctionEndpoint
	var publicEndpointKind brokercontracts.EndpointKind = compatibleEndpointKind
	if publicEndpointKind != brokercontracts.EndpointKindFunctionEndpoint ||
		codeevidencecontracts.EndpointKindActionEndpoint != brokercontracts.EndpointKindActionEndpoint {
		t.Fatal("legacy endpoint kind selectors no longer bind to the canonical type")
	}
	publicCall := sysengcontracts.TraceCorrespondences{
		EndpointKind: publicEndpointKind,
		Selection:    binding.SelectionKey,
	}
	if publicCall.ModelType() != "SysengEngineerTraceInterfaces::TraceCorrespondences" {
		t.Fatalf("TraceCorrespondences model type = %q", publicCall.ModelType())
	}
	if (sysengcontracts.CorrespondenceReply{}).ModelType() != "SysengEngineerTraceInterfaces::CorrespondenceReply" ||
		(codeevidencecontracts.TraceReply{}).ModelType() != "SysengUC09TraceEvidence::TraceReply" {
		t.Fatal("UC09 public reply model types changed")
	}

	modelCall := brokercontracts.ModelEvidenceCall{TraceSelection: &binding, TraceActions: &actionCall}
	modelResult := brokercontracts.ModelEvidenceResult{
		TraceSelection: &lookup,
		TraceActions: &brokercontracts.TraceActionVerificationResult{
			ForActions:        actionCall,
			VerifiedActionIds: modelvalue.List[string]{"action:save"},
		},
	}
	repositoryResolutionCall := brokercontracts.RepositorySelectionResolutionCall{BindTraceGraph: &bindGraph}
	repositoryResolutionResult := brokercontracts.RepositorySelectionResolutionResult{TraceGraph: &graph}
	repositoryCall := brokercontracts.RepositoryEvidenceCall{TraceSelection: &binding, TraceLinks: &linkCall}
	repositoryResult := brokercontracts.RepositoryEvidenceResult{
		GraphGeneration: &generation,
		TraceSelection:  &lookup,
		TraceLinks: &brokercontracts.TraceRepositoryLinkResult{
			ForEndpoint: linkCall,
			Links: modelvalue.List[brokercontracts.TraceLinkCandidate]{
				{FunctionId: "function:save", ActionId: "action:save"},
			},
		},
	}
	payloads := struct {
		ModelCall                 brokercontracts.ModelEvidenceCall                   `json:"modelCall"`
		ModelResult               brokercontracts.ModelEvidenceResult                 `json:"modelResult"`
		RepositoryResolutionCall  brokercontracts.RepositorySelectionResolutionCall   `json:"repositoryResolutionCall"`
		RepositoryResolutionReply brokercontracts.RepositorySelectionResolutionResult `json:"repositoryResolutionReply"`
		RepositoryCall            brokercontracts.RepositoryEvidenceCall              `json:"repositoryCall"`
		RepositoryReply           brokercontracts.RepositoryEvidenceResult            `json:"repositoryReply"`
	}{
		ModelCall:                 modelCall,
		ModelResult:               modelResult,
		RepositoryResolutionCall:  repositoryResolutionCall,
		RepositoryResolutionReply: repositoryResolutionResult,
		RepositoryCall:            repositoryCall,
		RepositoryReply:           repositoryResult,
	}
	encoded, err := json.Marshal(payloads)
	if err != nil {
		t.Fatal(err)
	}
	var observed struct {
		ModelCall struct {
			TraceSelection json.RawMessage `json:"traceSelection"`
			TraceActions   json.RawMessage `json:"traceActions"`
		} `json:"modelCall"`
		ModelResult struct {
			TraceSelection json.RawMessage `json:"traceSelection"`
			TraceActions   json.RawMessage `json:"traceActions"`
		} `json:"modelResult"`
		RepositoryResolutionCall struct {
			BindTraceGraph *bool `json:"bindTraceGraph"`
		} `json:"repositoryResolutionCall"`
		RepositoryResolutionReply struct {
			TraceGraph json.RawMessage `json:"traceGraph"`
		} `json:"repositoryResolutionReply"`
		RepositoryCall struct {
			TraceSelection json.RawMessage `json:"traceSelection"`
			TraceLinks     json.RawMessage `json:"traceLinks"`
		} `json:"repositoryCall"`
		RepositoryReply struct {
			GraphGeneration *string `json:"graphGeneration"`
			TraceSelection  *struct {
				PinnedSelection struct {
					Graph struct {
						Generation *string `json:"generation"`
					} `json:"graph"`
				} `json:"pinnedSelection"`
				OutsideScope *struct {
					EndpointId      string `json:"endpointId"`
					ScopeEvidenceId string `json:"scopeEvidenceId"`
				} `json:"outsideScope"`
			} `json:"traceSelection"`
			TraceLinks json.RawMessage `json:"traceLinks"`
		} `json:"repositoryReply"`
	}
	if err := json.Unmarshal(encoded, &observed); err != nil {
		t.Fatal(err)
	}
	if len(observed.ModelCall.TraceSelection) == 0 || len(observed.ModelCall.TraceActions) == 0 ||
		len(observed.ModelResult.TraceSelection) == 0 || len(observed.ModelResult.TraceActions) == 0 ||
		observed.RepositoryResolutionCall.BindTraceGraph == nil || !*observed.RepositoryResolutionCall.BindTraceGraph ||
		len(observed.RepositoryResolutionReply.TraceGraph) == 0 ||
		len(observed.RepositoryCall.TraceSelection) == 0 || len(observed.RepositoryCall.TraceLinks) == 0 ||
		len(observed.RepositoryReply.TraceLinks) == 0 {
		t.Fatalf("UC09 provider variants are missing from the typed wire contract: %s", encoded)
	}
	if observed.RepositoryReply.GraphGeneration == nil || *observed.RepositoryReply.GraphGeneration != generation ||
		observed.RepositoryReply.TraceSelection == nil ||
		observed.RepositoryReply.TraceSelection.PinnedSelection.Graph.Generation == nil ||
		*observed.RepositoryReply.TraceSelection.PinnedSelection.Graph.Generation != generation {
		t.Fatalf("repository response lost its matching graph generation: %s", encoded)
	}
	if observed.RepositoryReply.TraceSelection.OutsideScope == nil ||
		observed.RepositoryReply.TraceSelection.OutsideScope.EndpointId != outside.EndpointId ||
		observed.RepositoryReply.TraceSelection.OutsideScope.ScopeEvidenceId == "" {
		t.Fatalf("repository response lost affirmative outside-scope evidence: %s", encoded)
	}
}
