package projectRecords

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// RunWithReadiness serves the logical ProjectRecords port using this live store.
func (store *PolicyStore) RunWithReadiness(ctx context.Context, port brokercontracts.ProjectRecordsPort, ready chan<- struct{}) error {
	if store == nil {
		return errors.New("Project Records live policy configuration is not ready")
	}
	store.mu.Lock()
	if store.db == nil || !store.live {
		store.mu.Unlock()
		return errors.New("Project Records live policy configuration is not ready")
	}
	if err := ctx.Err(); err != nil {
		store.mu.Unlock()
		return err
	}
	if store.running {
		store.mu.Unlock()
		return errors.New("Project Records policy store is already running")
	}
	store.running = true
	db := store.db
	store.mu.Unlock()
	defer func() {
		store.mu.Lock()
		store.running = false
		store.mu.Unlock()
	}()
	return runProjectRecords(ctx, db, store, port, ready)
}

// RunWithPolicyReadiness is the one-shot path for trusted startup provisioning.
func RunWithPolicyReadiness(
	ctx context.Context,
	sqlitePath string,
	port brokercontracts.ProjectRecordsPort,
	ready chan<- struct{},
	policies []CurrentAttemptPolicyConfig,
) (err error) {
	store, err := OpenPolicyStore(ctx, sqlitePath)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, store.Close()) }()
	if err := store.InitializeCurrentPolicies(ctx, policies); err != nil {
		return err
	}
	return store.RunWithReadiness(ctx, port, ready)
}
