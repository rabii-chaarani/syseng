package gateway

import (
	"context"
	"crypto/rand"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
)

func (r *firstRun) Create(ctx context.Context, s owner.FirstNeedsPreflight, effect bc.StagedEffect) *owner.FirstNeedsWriterObservation {
	if !r.validFirstEffect(effect) {
		return nil
	}
	p := *effect.FirstNeedsProposal
	obs := &owner.FirstNeedsWriterObservation{Attempted: p, SuppressedBeforeForwarding: true}
	if r.selected == nil || *r.selected != s || p.Exchange != s.ProposalExchange || p.EffectId != s.EffectId {
		return obs
	}
	r.selected = nil
	key := bc.UC01FirstNeedsEffectKey{Exchange: p.Exchange, Caller: s.Interview.Caller, EffectId: p.EffectId, AdmittedAttemptId: s.Interview.AdmittedAttemptId,
		InterviewFingerprint: s.Interview.InterviewFingerprint, Schedule: p.Schedule, Base: s.Base, ProofId: s.ProofId, ProofRevision: s.ProofRevision, PolicyRevision: s.PolicyRevision, ReservationId: rand.Text()}
	err := r.verified(ctx, "create", p.Exchange, func(g FirstUseGrant) error {
		if !r.sameEntry(s, g) {
			return errFirstUse
		}
		return r.forward(ctx, g, key, obs)
	})
	if err != nil && !obs.SuppressedBeforeForwarding {
		return nil
	}
	return obs
}
