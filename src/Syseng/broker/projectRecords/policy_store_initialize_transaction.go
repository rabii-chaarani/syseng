package projectRecords

import (
	"context"
	"database/sql"
)

func initializeCurrentPolicyScopes(ctx context.Context, db *sql.DB, policies []CurrentAttemptPolicyConfig) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, policy := range policies {
		if err := initializeCurrentAttemptPolicy(ctx, tx, policy); err != nil {
			return err
		}
	}
	return tx.Commit()
}
