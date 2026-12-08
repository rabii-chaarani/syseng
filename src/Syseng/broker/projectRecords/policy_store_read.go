package projectRecords

import (
	"context"
	"database/sql"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type currentPolicyQueryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func readCurrentAttemptPolicy(ctx context.Context, query currentPolicyQueryer, caller sysengcontracts.AuthenticatedCaller, operation string) (*brokercontracts.StoredAttemptPolicy, error) {
	payload, found, err := readCurrentPolicyPayload(ctx, query, caller, operation)
	if err != nil || !found {
		return nil, err
	}
	policy, valid := decodeCurrentAttemptPolicy(payload, caller, operation)
	if !valid {
		return nil, nil
	}
	return policy, nil
}

func readCurrentPolicyPayload(ctx context.Context, query currentPolicyQueryer, caller sysengcontracts.AuthenticatedCaller, operation string) ([]byte, bool, error) {
	rows, err := query.QueryContext(ctx, `SELECT payload FROM project_records
		WHERE project_id=? AND principal_id=? AND role=? AND record_type=? AND record_key=?`,
		caller.ProjectId, caller.PrincipalId, string(caller.Role), currentAttemptPolicyRecord, operation)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, false, rows.Err()
	}
	var payload []byte
	if err := rows.Scan(&payload); err != nil {
		return nil, false, err
	}
	if rows.Next() {
		return nil, false, nil
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	return payload, true, nil
}
