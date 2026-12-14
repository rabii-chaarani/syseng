package projectRecords

import (
	"context"
	"database/sql"
	"errors"

	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const currentPolicyInitializationVersion = "current-attempt-policy-initialized:v1"

func currentPolicyInitialized(ctx context.Context, tx *sql.Tx, caller sysengcontracts.AuthenticatedCaller, operation string) (bool, error) {
	var payload []byte
	err := tx.QueryRowContext(ctx, `SELECT payload FROM project_records
		WHERE project_id=? AND principal_id=? AND role=? AND record_type=? AND record_key=?`,
		caller.ProjectId, caller.PrincipalId, string(caller.Role), currentAttemptPolicyInitializedRecord, operation).Scan(&payload)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if string(payload) != currentPolicyInitializationVersion {
		return false, errors.New("current attempt policy initialization marker is invalid")
	}
	return true, nil
}

func markCurrentPolicyInitialized(ctx context.Context, tx *sql.Tx, caller sysengcontracts.AuthenticatedCaller, operation string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO project_records
		(project_id,principal_id,role,record_type,record_key,payload) VALUES(?,?,?,?,?,?)
		ON CONFLICT (project_id,principal_id,role,record_type,record_key)
		DO UPDATE SET payload=excluded.payload`,
		caller.ProjectId, caller.PrincipalId, string(caller.Role), currentAttemptPolicyInitializedRecord,
		operation, []byte(currentPolicyInitializationVersion))
	return err
}
