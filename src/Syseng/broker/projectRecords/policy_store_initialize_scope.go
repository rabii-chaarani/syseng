package projectRecords

import (
	"context"
	"database/sql"
	"errors"
)

func initializeCurrentAttemptPolicy(ctx context.Context, tx *sql.Tx, policy CurrentAttemptPolicyConfig) error {
	initialized, err := currentPolicyInitialized(ctx, tx, policy.Caller, policy.Operation)
	if err != nil {
		return err
	}
	payload, found, err := readCurrentPolicyPayload(ctx, tx, policy.Caller, policy.Operation)
	if err != nil {
		return err
	}
	if found {
		if _, valid := decodeCurrentAttemptPolicy(payload, policy.Caller, policy.Operation); !valid {
			return errors.New("existing current attempt policy is invalid")
		}
		if initialized {
			return nil
		}
		return markCurrentPolicyInitialized(ctx, tx, policy.Caller, policy.Operation)
	}
	if initialized {
		return nil
	}
	return writeCurrentAttemptPolicy(ctx, tx, policy)
}
