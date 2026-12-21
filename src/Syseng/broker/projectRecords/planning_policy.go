package projectRecords

import (
	"context"
	"database/sql"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type planningPolicyKey struct{}
type planningPolicy struct {
	attempt api.AgentAttempt
	check   func(context.Context, bc.StoredAttemptPolicy) error
}

// CommitPlanningEffect reuses the Records transaction and receipt path.
// The policy is read and evaluated under the same SQLite writer lock.
func (s *PolicyStore) CommitPlanningEffect(ctx context.Context, a api.AgentAttempt, u *bc.ProjectRecordUpdate, pin *string, check func(context.Context, bc.StoredAttemptPolicy) error) (*bc.StoreReceipt, error) {
	if s == nil || u == nil || check == nil || a.Caller != u.Caller || !bc.PlanningAdmissionEnabled() ||
		(a.Operation != "syseng_plan_start" && a.Operation != "syseng_plan_continue") ||
		(u.Planning == nil && u.PlanningSave == nil && u.PlanningCheckpoint == nil && u.PlanningApplication == nil && u.PlanningPublication == nil) {
		return nil, errors.New("unbound planning write")
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.db == nil || !s.live || !s.authorizedAttempt(a) {
		return nil, errors.New("planning authority unavailable")
	}
	if pin != nil {
		ctx = context.WithValue(ctx, acceptedPinKey{}, *pin)
	}
	return commitUpdate(context.WithValue(ctx, planningPolicyKey{}, planningPolicy{a, check}), s.db, u)
}

func beginPlanningWrite(ctx context.Context, db *sql.DB, caller api.AuthenticatedCaller) (*sql.Tx, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	policy, required := ctx.Value(planningPolicyKey{}).(planningPolicy)
	if !required {
		return tx, nil
	}
	a := policy.attempt
	current, err := readCurrentAttemptPolicy(ctx, tx, caller, a.Operation)
	if err != nil || current == nil || a.Caller != caller || !current.StepPermits {
		tx.Rollback()
		return nil, errors.New("planning authorization revoked")
	}
	current.AttemptId = a.AttemptId
	if err := policy.check(ctx, *current); err != nil {
		tx.Rollback()
		return nil, err
	}
	return tx, nil
}
