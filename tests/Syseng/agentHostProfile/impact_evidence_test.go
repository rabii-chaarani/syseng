package agentHostProfile_test

import (
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"testing"
)

func TestImpactEvidenceFingerprint(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_UC12_EVIDENCE", "1")
	const name = "syseng_assess_impact_with_evidence"
	const raw = `{"targets":["x"],"repository":{"snapshotKey":"head"},"kind":"proposed","proposal":{"removedRelations":["a","a"]}}`
	request := api.AssessChangeImpactWithEvidenceCall{Repository: api.SnapshotSelection{SnapshotKey: "head"}, Targets: []string{"x"}, Kind: api.ImpactChangeKindProposed, Proposal: &api.ProposedImpactFacts{RemovedRelations: []string{"a", "a"}}}
	op, want, err := gateway.BindCatalogCall(request)
	got := capturedPin(t, name, raw)
	if err != nil || op != name || got == nil || *got != want {
		t.Fatalf("different host and gateway identities: %v %v", got, err)
	}
	request.Proposal.RemovedRelations = request.Proposal.RemovedRelations[:1]
	if _, changed, err := gateway.BindCatalogCall(request); err != nil || changed == want {
		t.Fatal("repeated relation lost from fingerprint", err)
	}
}
