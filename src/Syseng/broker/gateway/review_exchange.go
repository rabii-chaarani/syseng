package gateway

import (
	"context"
	"crypto/rand"
	"errors"
	"reflect"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Review runs an admitted engineer call on fresh owner and provider lanes.
func (p ReviewProviders) Review(ctx context.Context, caller api.AuthenticatedCaller, request api.WorkflowCall, owner func(context.Context, bc.WorkflowDispatchPort) error) (api.WorkflowReply, error) {
	d := bc.WorkflowDispatch{InvocationId: rand.Text(), Caller: caller, Request: request}
	if err := p.selectReview(ctx, &d); err != nil {
		return nil, err
	}
	port, peer := newEngineerUC06Lane()
	run, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	var ownerErr error
	go func() { defer close(done); ownerErr = owner(run, port) }()
	defer func() { cancel(); <-done }()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-done:
		return nil, errors.New("review owner unavailable")
	case peer.Dispatch <- d:
	}
	close(peer.Dispatch)
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-done:
			if ownerErr == nil {
				ownerErr = errors.New("review stopped without result")
			}
			return nil, ownerErr
		case staged := <-peer.Staged:
			if staged == nil || len(staged.Effects) != 0 || staged.Reply == nil {
				return nil, errors.New("invalid review stage")
			}
			return staged.Reply, ctx.Err()
		case c := <-peer.ModelRequest:
			if err := p.reviewModel(ctx, d, peer, c); err != nil {
				return nil, err
			}
		case c := <-peer.RepositoryRequest:
			if err := p.reviewRepository(ctx, d, peer, c); err != nil {
				return nil, err
			}
		}
	}
}

func traceMatches(d bc.WorkflowDispatch, b *bc.TraceEvidenceBinding) bool {
	r, ok := d.Request.(api.TraceCorrespondences)
	return ok && b != nil && b.Model == *d.ModelEvidenceSelection && b.Repository == *d.RepositoryEvidenceScope && reflect.DeepEqual(b.Graph, *d.TraceRepositoryGraph) && b.EndpointKind == r.EndpointKind && b.SelectionKey == r.Selection
}

func (p ReviewProviders) reviewModel(ctx context.Context, d bc.WorkflowDispatch, peer bc.WorkflowDispatchPortPeer, c *bc.ModelEvidenceCall) error {
	b := d.ModelEvidenceSelection
	if b == nil || c == nil || c.Scope != b.Scope || c.ModelEntry != b.ModelEntry {
		return errors.New("unmatched review request")
	}
	switch c.Operation {
	case bc.ModelEvidenceOperationInspectDesignReview:
		if _, ok := d.Request.(api.ReviewDesign); !ok || c.Exchange == nil {
			return errors.New("unexpected design inspection")
		}
	case bc.ModelEvidenceOperationResolveTraceAction:
		if !traceMatches(d, c.TraceSelection) {
			return errors.New("unbound action resolution")
		}
	case bc.ModelEvidenceOperationVerifyTraceActions:
		if c.TraceActions == nil || !traceMatches(d, &c.TraceActions.ForEndpoint.PinnedSelection) {
			return errors.New("unbound action verification")
		}
	default:
		return errors.New("unsupported review operation")
	}
	if c.Exchange == nil {
		c.Exchange = new(engineerExchange(d.InvocationId, rand.Text()))
	}
	ex := *c.Exchange
	if ex.InvocationId != d.InvocationId || ex.RequestId == "" {
		return errors.New("unbound review exchange")
	}
	req := *c
	req.Exchange = new(ex)
	req.TraceSelection = copyTracePin(c.TraceSelection)
	if c.TraceActions != nil {
		actions := *c.TraceActions
		actions.ForEndpoint.PinnedSelection = *copyTracePin(&c.TraceActions.ForEndpoint.PinnedSelection)
		actions.ProposedActionIds = slices.Clone(c.TraceActions.ProposedActionIds)
		req.TraceActions = &actions
	}
	q := make(chan bc.ModelEvidenceCall)
	a := make(chan bc.ModelEvidenceResult)
	result, err := runEngineerProviderOperation(ctx, "review evidence", p.Model, bc.ModelEvidencePort{Request: q, Result: a}, q, a, req)
	if err != nil {
		return err
	}
	if result.Exchange == nil || *result.Exchange != ex || result.Scope != b.Scope {
		return errors.New("unmatched review provider")
	}
	return sendEngineerPort(ctx, peer.ModelEvidence, &result)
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
