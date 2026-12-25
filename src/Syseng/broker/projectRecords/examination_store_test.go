package projectRecords

import (
	"database/sql"
	"errors"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestIgnoredExaminationWithoutStoredRowIsNotAConflict(t *testing.T) {
	db := newPlanningSaveTestDB(t)
	// Simulate a storage layer that acknowledges no insert and retains no row.
	if _, err := db.Exec(`CREATE TRIGGER ignore_insert BEFORE INSERT ON project_records
 BEGIN SELECT RAISE(IGNORE); END`); err != nil {
		t.Fatal(err)
	}
	caller := sysengcontracts.AuthenticatedCaller{ProjectId: "project", PrincipalId: "agent", Role: sysengcontracts.CallerRoleAgent}
	record := &brokercontracts.RetainedExamination{ExaminationId: "inspection", Caller: caller}
	receipt, err := commitUpdate(t.Context(), db, &brokercontracts.ProjectRecordUpdate{Caller: caller, Examination: record})
	if receipt != nil || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("ignored insert returned receipt %v, error %v, want no receipt and sql.ErrNoRows", receipt, err)
	}
}

func TestRetainedExaminationCommitDisposition(t *testing.T) {
	db := newPlanningSaveTestDB(t)
	ctx := t.Context()
	caller := sysengcontracts.AuthenticatedCaller{ProjectId: "project", PrincipalId: "agent", Role: sysengcontracts.CallerRoleAgent}
	r := &brokercontracts.RetainedExamination{ExaminationId: "id", Caller: caller, Examined: brokercontracts.Examination{Scope: "app", SnapshotId: "pin"}}
	for _, mode := range []string{"new", "identical", "mismatch"} {
		if mode == "mismatch" {
			r.Examined.Scope = "other"
		}
		raw, err := encode(r)
		if err != nil {
			t.Fatal(err)
		}
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		committed, err := insertRetainedExamination(ctx, tx, caller, r, raw)
		ended := tx.Rollback()
		if (err != nil) != (mode == "mismatch") || committed != (mode == "new") || errors.Is(ended, sql.ErrTxDone) != committed {
			t.Fatalf("%s: inserted=%v err=%v rollback=%v", mode, committed, err, ended)
		}
	}
}
