package projectRecords

import (
	"context"
	"database/sql"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func commitCurrentPolicyUse(
	ctx context.Context,
	store *PolicyStore,
	tx *sql.Tx,
	attempt api.AgentAttempt,
	policy *brokercontracts.StoredAttemptPolicy,
	use func(context.Context, brokercontracts.StoredAttemptPolicy) error,
) error {
	policy.AttemptId = attempt.AttemptId
	ctx, work := activeExamination(ctx, store, attempt, tx)
	if err := use(ctx, *policy); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if work != nil && work.committed {
		return nil
	}
	return tx.Commit()
}
