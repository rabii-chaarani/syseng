package gateway

import (
	"context"
	"crypto/rand"

	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
)

func (r *firstRun) Preflight(ctx context.Context, i owner.FirstNeedsOrderObservations) (owner.FirstNeedsSelectionDecision, *owner.FirstNeedsPreflight, *string) {
	unavailable := owner.FirstNeedsSelectionDecisionUnavailable
	if i != r.interview || r.started {
		return unavailable, nil, nil
	}
	r.started = true
	if err := r.verified(ctx, "preflight", i.Exchange, func(g FirstUseGrant) error { return r.selectFirst(ctx, g) }); err != nil {
		return unavailable, nil, nil
	}
	if r.recovery != nil {
		ref := r.reference
		return owner.FirstNeedsSelectionDecisionRecover, nil, &ref
	}
	if r.selected == nil {
		return owner.FirstNeedsSelectionDecisionOrdinary, nil, nil
	}
	selection := *r.selected
	return owner.FirstNeedsSelectionDecisionFresh, &selection, nil
}

func (r *firstRun) selectFresh(g FirstUseGrant) {
	s := g.State

	r.reference = rand.Text()
	r.selected = &owner.FirstNeedsPreflight{Interview: r.interview, ProposalExchange: freshFirstExchange(r.interview.Exchange.InvocationId),
		EffectId: r.reference, Base: s.Base, ProofId: s.ProofID, ProofRevision: s.ProofRevision, PolicyRevision: s.PolicyRevision, FirstStateVersion: s.Version}
}
