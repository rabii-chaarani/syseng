package projectRecords

import (
	"context"
	"database/sql"
	"errors"
	"slices"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func saveRetainedExamination(ctx context.Context, db *sql.DB, caller sysengcontracts.AuthenticatedCaller, record *brokercontracts.RetainedExamination) error {
	payload, err := encode(record)
	if err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = insertRetainedExamination(ctx, tx, caller, record, payload)
	return err
}

func insertRetainedExamination(ctx context.Context, tx *sql.Tx, caller sysengcontracts.AuthenticatedCaller, record *brokercontracts.RetainedExamination, payload []byte) (committed bool, err error) {
	result, err := tx.ExecContext(ctx, `INSERT INTO project_records
		(project_id, principal_id, role, record_type, record_key, payload)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (project_id, principal_id, role, record_type, record_key) DO NOTHING`,
		caller.ProjectId, caller.PrincipalId, string(caller.Role), examinationRecord, record.ExaminationId, payload)
	if err != nil {
		return false, err
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if inserted == 1 {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		err = tx.Commit()
		return err == nil, err
	}
	existing, err := readRecord[brokercontracts.RetainedExamination](ctx, tx, caller.ProjectId, caller.PrincipalId, string(caller.Role), examinationRecord, record.ExaminationId)
	if err != nil {
		return false, err
	}
	if existing == nil {
		return false, sql.ErrNoRows
	}
	if !sameRetainedExamination(*existing, *record) {
		return false, errors.New("examination ID already retains different evidence")
	}
	return false, nil
}

func sameRetainedExamination(left, right brokercontracts.RetainedExamination) bool {
	return left.ExaminationId == right.ExaminationId && sameCaller(left.Caller, right.Caller) &&
		left.Examined.SnapshotId == right.Examined.SnapshotId && left.Examined.Scope == right.Examined.Scope &&
		left.Examined.Accessible == right.Examined.Accessible && left.Examined.ClearScope == right.Examined.ClearScope &&
		slices.Equal(left.Examined.CitedEvidence, right.Examined.CitedEvidence) &&
		slices.Equal(left.Examined.Gaps, right.Examined.Gaps)
}
