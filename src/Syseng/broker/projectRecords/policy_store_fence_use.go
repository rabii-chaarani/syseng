package projectRecords

import (
	"context"
	"database/sql"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func commitCurrentPolicyUse(
	ctx context.Context,
	tx *sql.Tx,
	attemptID string,
	policy *brokercontracts.StoredAttemptPolicy,
	use func(context.Context, brokercontracts.StoredAttemptPolicy) error,
) error {
	policy.AttemptId = attemptID
	if err := use(ctx, *policy); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}
