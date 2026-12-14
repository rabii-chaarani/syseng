package projectRecords

import (
	"context"
	"database/sql"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (s *PolicyStore) FirstNeedsReady(ctx context.Context, a api.AgentAttempt, state firstState, check firstCheck) error {
	return s.firstFence(ctx, a, check, func(tx *sql.Tx) error { return firstVacant(ctx, tx, a.Caller.ProjectId, state) })
}

// Require the installer-provisioned counterpart AND absence of conflicting
// project state. Unknown record kinds are ineligible on the default path.
func firstVacant(ctx context.Context, tx *sql.Tx, project string, state firstState) error {
	if state.Base.Scope.ProjectId != project || state.Version == "" {
		return errFirstState
	}
	existing, err := readRecord[firstState](ctx, tx, project, "", "", "uc01-first-state", "current")
	if err != nil || existing == nil || *existing != state {
		return errFirstState
	}
	var n int
	err = tx.QueryRowContext(ctx, `SELECT count(*) FROM project_records WHERE project_id=?
 AND record_type NOT IN ('attempt-policy-current','attempt-policy-initialized')`, project).Scan(&n)
	if err != nil || n != 1 {
		return errFirstState
	}
	return nil
}
