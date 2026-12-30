package optionalpins

import (
	"encoding/json"
	"strings"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestUC12Projection(t *testing.T) {
	base := bc.EvidenceScope{ProjectId: "p", SnapshotId: "base"}
	head := bc.EvidenceScope{ProjectId: "p", SnapshotId: "head"}
	query := api.AssessChangeImpactWithEvidenceCall{Kind: api.ImpactChangeKindCompleted, Repository: api.SnapshotSelection{SnapshotKey: "head"}, CompletedBase: &api.SnapshotSelection{SnapshotKey: "base"}, Targets: []string{"x", "x"}}
	var _ api.AgentCall = query
	var _ api.WorkflowReply = api.ChangeImpactEvidenceReply{}
	dispatch := bc.WorkflowDispatch{Request: query, RepositoryEvidenceScope: &head, CompletedBaseScope: &base}
	if *dispatch.CompletedBaseScope != base || *dispatch.RepositoryEvidenceScope != head {
		t.Fatal("dispatch lost selected scopes")
	}
	request := make(chan bc.RepositoryEvidenceCall, 1)
	result := make(chan bc.RepositoryEvidenceResult, 1)
	peer := bc.RepositoryEvidencePortPeer{Request: request, Result: result}
	provider := bc.RepositoryEvidencePort{Request: request, Result: result}
	peer.Request <- bc.RepositoryEvidenceCall{Scope: head, Uc12: bc.CompareCompletedImpactChange{Base: base}}
	q := <-provider.Request
	if q.Uc12.(bc.CompareCompletedImpactChange).Base != base || q.Scope != head {
		t.Fatal("wrong comparison")
	}
	provider.Result <- bc.RepositoryEvidenceResult{Scope: head, Uc12: bc.CompletedImpactComparison{Base: base, Delta: &bc.ObservedImpactDelta{}}}
	got := <-peer.Result
	comparison := got.Uc12.(bc.CompletedImpactComparison)
	if got.Scope != head || comparison.Base != base || comparison.Delta == nil || got.Change != nil {
		t.Fatal("verified empty delta lost or reused UC11")
	}
	var _ bc.ImpactRepositoryRequest = bc.ReadImpactSnapshot{}
	var _ bc.ImpactRepositoryReply = bc.ImpactSnapshotObservation{}
}

func TestUC12OptionalFields(t *testing.T) {
	for _, v := range []any{bc.RepositoryEvidenceCall{}, bc.RepositoryEvidenceResult{}, bc.WorkflowDispatch{Request: api.AssessChangeImpact{}}} {
		b, err := json.Marshal(v)
		if err != nil || strings.Contains(string(b), "uc12") || strings.Contains(string(b), "completedBaseScope") {
			t.Fatalf("changed legacy bytes: %s %v", b, err)
		}
	}
	call := api.AssessChangeImpactWithEvidenceCall{Kind: api.ImpactChangeKindProposed, Proposal: &api.ProposedImpactFacts{RemovedRelations: []string{"r", "r"}}}
	b, err := json.Marshal(call)
	var out api.AssessChangeImpactWithEvidenceCall
	if err != nil || json.Unmarshal(b, &out) != nil || out.Proposal == nil || len(out.Proposal.RemovedRelations) != 2 || out.CompletedBase != nil {
		t.Fatalf("lost repeated proposal facts: %s", b)
	}
}
