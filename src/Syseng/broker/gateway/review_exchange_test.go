package gateway

import (
	"context"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestMilestone5ImmutableTraceRequest(t *testing.T) {
	binding := bc.TraceEvidenceBinding{Model: bc.BoundModelSelection{Scope: bc.EvidenceScope{ProjectId: "p", SnapshotId: "m"}, ModelEntry: "entry"}, Repository: bc.EvidenceScope{ProjectId: "p", SnapshotId: "r"}, Graph: bc.TraceRepositoryGraphSelection{Generation: new("g")}, SelectionKey: "f", EndpointKind: bc.EndpointKindFunctionEndpoint}
	d := bc.WorkflowDispatch{InvocationId: "i", ModelEvidenceSelection: &binding.Model, RepositoryEvidenceScope: &binding.Repository, TraceRepositoryGraph: &binding.Graph, Request: api.TraceCorrespondences{Selection: "f", EndpointKind: binding.EndpointKind}}
	actions := bc.TraceActionVerificationCall{ForEndpoint: bc.TraceRepositoryLinkCall{PinnedSelection: binding, EndpointId: "f"}, ProposedActionIds: []string{"A"}}
	c := &bc.ModelEvidenceCall{Scope: binding.Model.Scope, ModelEntry: "entry", Operation: bc.ModelEvidenceOperationVerifyTraceActions, TraceActions: &actions}
	p := ReviewProviders{Model: func(ctx context.Context, port bc.ModelEvidencePort) error {
		req := <-port.Request
		req.TraceActions.ProposedActionIds[0] = "Changed"
		*req.TraceActions.ForEndpoint.PinnedSelection.Graph.Generation = "other"
		port.Result <- bc.ModelEvidenceResult{Scope: req.Scope, Exchange: req.Exchange, TraceActions: &bc.TraceActionVerificationResult{ForActions: *req.TraceActions}}
		return nil
	}}
	peer := bc.WorkflowDispatchPortPeer{ModelEvidence: make(chan *bc.ModelEvidenceResult, 1)}
	_ = p.reviewModel(t.Context(), d, peer, c)
	if actions.ProposedActionIds[0] != "A" || *binding.Graph.Generation != "g" {
		t.Fatal("provider changed admitted actions or graph pin")
	}
}
