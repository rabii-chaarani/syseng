package projectRecords

import (
	"context"
	"database/sql"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// WithCurrentPolicy holds one reserved SQLite writer transaction through use.
// The callback must not re-enter this store while the reservation is held.
func (store *PolicyStore) WithCurrentPolicy(
	ctx context.Context,
	attempt sysengcontracts.AgentAttempt,
	use func(context.Context, brokercontracts.StoredAttemptPolicy) error,
) (bool, error) {
	return store.withCurrentPolicy(ctx, attempt, nil, use)
}

func (store *PolicyStore) withCurrentPolicy(
	ctx context.Context,
	attempt sysengcontracts.AgentAttempt,
	verify func(*sql.Tx) error,
	use func(context.Context, brokercontracts.StoredAttemptPolicy) error,
) (bool, error) {
	if store == nil {
		return false, errors.New("Project Records policy store is closed")
	}
	store.mu.RLock()
	defer store.mu.RUnlock()
	if store.db == nil {
		return false, errors.New("Project Records policy store is closed")
	}
	if use == nil {
		return false, errors.New("current attempt policy callback is required")
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if !store.authorizedAttempt(attempt) {
		return false, nil
	}
	return runCurrentPolicyFence(ctx, store.db, attempt, verify, use)
}
