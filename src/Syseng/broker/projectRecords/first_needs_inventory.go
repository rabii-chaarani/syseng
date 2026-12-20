package projectRecords

import (
	"context"
	"database/sql"
)

// Count only state that can conflict with initial Design authority.
// Independent policy, planning, and examination records do not establish
// or supersede that authority. Unknown kinds fail closed until classified.
func firstInventory(ctx context.Context, tx *sql.Tx, project string, expected int) bool {
	var count int
	err := tx.QueryRowContext(ctx, `SELECT count(*) FROM project_records
 WHERE project_id=? AND record_type NOT IN (?,?,?,?,?,?,?,?,?,?,?,?)`,
		project, currentAttemptPolicyRecord, currentAttemptPolicyInitializedRecord,
		attemptPolicyRecord, planningRecord, planningRules, examinationRecord,
		planningSaveFenceRecord, planningSaveCheckpointRecord, planningSaveReceiptRecord,
		planningSaveApplicationRecord, planningSavePublicationRecord, draftRuleAuthority).Scan(&count)
	return err == nil && count == expected
}
