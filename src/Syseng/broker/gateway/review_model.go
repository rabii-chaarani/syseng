package gateway

import (
	"context"
	"crypto/rand"
	"errors"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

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
