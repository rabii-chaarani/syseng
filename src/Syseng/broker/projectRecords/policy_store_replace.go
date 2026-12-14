package projectRecords

import (
	"context"
	"errors"
)

// ReplaceCurrentPolicies installs the trusted startup policy set atomically.
func (store *PolicyStore) ReplaceCurrentPolicies(ctx context.Context, policies []CurrentAttemptPolicyConfig) error {
	if store == nil {
		return errors.New("Project Records policy store is closed")
	}
	authorized, err := approvedPolicyScopes(policies)
	if err != nil {
		return err
	}
	return store.replaceCurrentPolicies(ctx, policies, authorized)
}

func (store *PolicyStore) replaceCurrentPolicies(ctx context.Context, policies []CurrentAttemptPolicyConfig, authorized map[attemptPolicyScope]struct{}) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	if store.db == nil {
		return errors.New("Project Records policy store is closed")
	}
	if store.running {
		return errors.New("current attempt policies must be replaced before ProjectRecords starts")
	}
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, policy := range policies {
		if err := writeCurrentAttemptPolicy(ctx, tx, policy); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	store.authorized, store.live = authorized, true
	return nil
}
