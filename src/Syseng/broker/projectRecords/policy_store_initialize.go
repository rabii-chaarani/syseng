package projectRecords

import (
	"context"
	"errors"
)

// InitializeCurrentPolicies activates trusted scopes and seeds each scope once.
func (store *PolicyStore) InitializeCurrentPolicies(ctx context.Context, policies []CurrentAttemptPolicyConfig) error {
	if store == nil {
		return errors.New("Project Records policy store is closed")
	}
	authorized, err := approvedPolicyScopes(policies)
	if err != nil {
		return err
	}
	return store.activateCurrentPolicies(ctx, policies, authorized)
}

func (store *PolicyStore) activateCurrentPolicies(
	ctx context.Context,
	policies []CurrentAttemptPolicyConfig,
	authorized map[attemptPolicyScope]struct{},
) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	if store.db == nil {
		return errors.New("Project Records policy store is closed")
	}
	if store.running {
		return errors.New("current attempt policies must be initialized before ProjectRecords starts")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := initializeCurrentPolicyScopes(ctx, store.db, policies); err != nil {
		return err
	}
	store.authorized, store.live = authorized, true
	return nil
}
