package gateway

import (
	"context"
	"crypto/rand"
	"errors"
	"reflect"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func traceMatches(d bc.WorkflowDispatch, b *bc.TraceEvidenceBinding) bool {
	r, ok := d.Request.(api.TraceCorrespondences)
	return ok && b != nil && b.Model == *d.ModelEvidenceSelection && b.Repository == *d.RepositoryEvidenceScope && reflect.DeepEqual(b.Graph, *d.TraceRepositoryGraph) && b.EndpointKind == r.EndpointKind && b.SelectionKey == r.Selection
}

func (p ReviewProviders) reviewRepository(ctx context.Context, d bc.WorkflowDispatch, peer bc.WorkflowDispatchPortPeer, c *bc.RepositoryEvidenceCall) error {
	if c == nil || c.UseCaseId != "UC09" || d.RepositoryEvidenceScope == nil || c.Scope != *d.RepositoryEvidenceScope || (c.TraceSelection == nil) == (c.TraceLinks == nil) {
		return errors.New("unexpected trace request")
	}
	binding := c.TraceSelection
	if c.TraceLinks != nil {
		binding = &c.TraceLinks.PinnedSelection
	}
	if !traceMatches(d, binding) {
		return errors.New("unbound trace request")
	}
	ex := engineerExchange(d.InvocationId, rand.Text())
	c.Exchange = new(ex)
	req := *c
	req.Exchange = new(ex)
	req.TraceSelection = copyTracePin(c.TraceSelection)
	if c.TraceLinks != nil {
		links := *c.TraceLinks
		links.PinnedSelection = *copyTracePin(&c.TraceLinks.PinnedSelection)
		req.TraceLinks = &links
	}
	q := make(chan bc.RepositoryEvidenceCall)
	a := make(chan bc.RepositoryEvidenceResult)
	result, err := runEngineerProviderOperation(ctx, "trace repository", p.Repository, bc.RepositoryEvidencePort{Request: q, Result: a}, q, a, req)
	if err != nil {
		return err
	}
	if result.Exchange == nil || *result.Exchange != ex || result.Scope != c.Scope {
		return errors.New("unmatched repository provider")
	}
	return sendEngineerPort(ctx, peer.RepositoryEvidence, &result)
}

func copyTracePin(b *bc.TraceEvidenceBinding) *bc.TraceEvidenceBinding {
	if b == nil {
		return nil
	}
	clone := *b
	if g := b.Graph.Generation; g != nil {
		clone.Graph.Generation = new(*g)
	}
	if u := b.Graph.Unavailable; u != nil {
		clone.Graph.Unavailable = new(*u)
	}
	return &clone
}

// Only the original exchange can establish a binding. A read failure has no
// canonical alias resolution, so it must identify the exact requested snapshot.
func bindReviewResult(d *bc.WorkflowDispatch, req bc.ModelSelectionResolutionCall, r *bc.ModelSelectionResolutionResult) error {
	if r == nil || r.Exchange != req.Exchange || r.Blocker != nil || (r.Bound == nil) == (r.ReadFailure == nil) {
		return errors.New("unmatched review selection")
	}
	if r.ReadFailure != nil {
		if req.Operation != bc.ModelEvidenceOperationInspectDesignReview || r.ReadFailure.Scope.ProjectId != d.Caller.ProjectId || r.ReadFailure.Scope.SnapshotId != req.SnapshotKey {
			return errors.New("unbound review read failure")
		}
		d.DesignReviewReadFailure = new(*r.ReadFailure)
		return nil
	}
	if r.Bound.Scope.ProjectId != d.Caller.ProjectId || strings.TrimSpace(r.Bound.Scope.SnapshotId) == "" || strings.TrimSpace(r.Bound.ModelEntry) == "" {
		return errors.New("unresolved review selection")
	}
	d.ModelEvidenceSelection = new(*r.Bound)
	return nil
}
