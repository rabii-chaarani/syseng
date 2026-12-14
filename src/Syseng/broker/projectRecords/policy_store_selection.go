package projectRecords

import (
	"context"
	"database/sql"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func readRecordsForMode(
	ctx context.Context,
	db *sql.DB,
	store *PolicyStore,
	selection *brokercontracts.RecordSelection,
) (*brokercontracts.ProjectRecordsResult, error) {
	if !usesLiveAttemptPolicy(store, selection) {
		return readRecords(ctx, db, selection)
	}
	attempt := selection.Attempt
	selectionWithoutAttempt := *selection
	selectionWithoutAttempt.Attempt = nil
	result, err := readRecords(ctx, db, &selectionWithoutAttempt)
	if err != nil {
		return nil, err
	}
	if result.Blocker != nil {
		return result, nil
	}
	return readLiveAttemptPolicy(ctx, store, *attempt, result)
}

func readLiveAttemptPolicy(
	ctx context.Context,
	store *PolicyStore,
	attempt sysengcontracts.AgentAttempt,
	result *brokercontracts.ProjectRecordsResult,
) (*brokercontracts.ProjectRecordsResult, error) {
	var policy *brokercontracts.StoredAttemptPolicy
	found, err := store.WithCurrentPolicy(ctx, attempt, func(_ context.Context, current brokercontracts.StoredAttemptPolicy) error {
		policy = &current
		return nil
	})
	if err != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err == nil && found {
		result.Policy = policy
		return result, nil
	}
	message := attemptPolicyBlocker
	result.Blocker = &message
	return result, nil
}
