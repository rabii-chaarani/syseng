package gateway

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
)

func (r *firstRun) RecoveryRequest() owner.RecheckFirstNeedsSettlement {
	if r.recovery == nil {
		return owner.RecheckFirstNeedsSettlement{}
	}
	return *r.recovery
}

// A fresh recovery occurrence has only this read, never a proposal.
func (r *firstRun) Recover(ctx context.Context, q owner.RecheckFirstNeedsSettlement) (*bc.UC01FirstNeedsEffectKey, *bc.UC01FirstNeedsRead, *bc.UC01FirstNeedsReadback) {
	if r.recovery == nil || *r.recovery != q {
		return nil, nil, nil
	}
	r.recovery = nil
	read, obs := r.read(ctx, "recover", q.Exchange, nil)
	if read == nil {
		return nil, nil, nil
	}
	return &read.Key, read, obs
}

func (r *firstRun) selectRecovery(key bc.UC01FirstNeedsEffectKey) error {
	invocation := r.interview.Exchange.InvocationId
	if key.Exchange.InvocationId == invocation || key.AdmittedAttemptId == r.interview.AdmittedAttemptId {
		return errFirstUse
	}
	r.reference = key.EffectId
	r.recovery = &owner.RecheckFirstNeedsSettlement{Caller: r.interview.Caller, Exchange: freshFirstExchange(invocation), OriginalEffectReference: r.reference}
	return nil
}
