package gateway

import (
	"context"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// A single-connection policy store cannot reserve the writer while waiting
// for reads or a queued owner. Instead it rechecks every actual mutation
// inside the transaction that persists it. Publication retains its own fence.
type planningPolicyStore interface {
	CurrentSourcePolicy
	CommitPlanningEffect(context.Context, api.AgentAttempt, *bc.ProjectRecordUpdate, *string, func(context.Context, bc.StoredAttemptPolicy) error) (*bc.StoreReceipt, error)
}

type planningInputStore interface {
	CommitPlanningInput(context.Context, *bc.ProjectRecordUpdate, string) (*bc.StoreReceipt, error)
}
type planningWriterKey struct{}
type planningWriter func(context.Context, *bc.ProjectRecordUpdate, *string) (*bc.StoreReceipt, error)

func PlanningEffect(attempt api.AgentAttempt, apply func(context.Context) error) ProtectedEffect {
	return ProtectedEffect{Attempt: attempt, planning: true, Permit: func(context.Context) bool { return bc.PlanningAdmissionEnabled() }, Apply: apply}
}

func (a *sourcePublicationAuthority) performPlanning(ctx context.Context, store planningPolicyStore, e ProtectedEffect) (string, error) {
	outcome, err := a.withCurrentPolicy(ctx, store, a.checkCurrentPublication)
	if err != nil || outcome != sourceEffectProduced {
		return outcome, err
	}
	check := func(ctx context.Context, p bc.StoredAttemptPolicy) error {
		result, err := a.checkCurrentPublication(ctx, p)
		if err != nil {
			return err
		}
		if result != sourceEffectProduced || !e.Permit(ctx) || a.lifetime.Err() != nil {
			return errors.New("planning authorization expired")
		}
		return nil
	}
	write := planningWriter(func(ctx context.Context, u *bc.ProjectRecordUpdate, pin *string) (*bc.StoreReceipt, error) {
		return store.CommitPlanningEffect(ctx, a.attempt, u, pin, check)
	})
	return a.apply(context.WithValue(ctx, planningWriterKey{}, write), e)
}
