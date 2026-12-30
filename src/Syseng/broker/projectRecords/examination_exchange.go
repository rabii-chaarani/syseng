package projectRecords

import (
	"context"
	"reflect"
	"strings"
	"sync/atomic"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// ExaminationLane binds a single owner exchange before any provider runs.
// Contexts without a live store use the supplied provider. A consumed or
// mismatched reservation must fail closed instead of taking that fallback.
func ExaminationLane(ctx context.Context, d bc.WorkflowDispatch) func(context.Context, bc.ProjectRecordsPort) error {
	w, _ := ctx.Value(activeExaminationKey{}).(*examinationAccess)
	if w == nil && ctx.Value(examinationKey{}) == nil {
		return nil
	}
	if w == nil || !w.used.CompareAndSwap(false, true) || !w.matches(d) {
		return func(context.Context, bc.ProjectRecordsPort) error { return errExamination }
	}
	var issued atomic.Bool
	return func(ctx context.Context, port bc.ProjectRecordsPort) error {
		if ctx.Err() != nil || !issued.CompareAndSwap(false, true) {
			return errExamination
		}
		switch q := d.Request.(type) {
		case api.ExamineCodebase:
			if w.attempt.Operation == "syseng_examine_codebase" && q.Repository.SnapshotKey == w.scope.SnapshotId {
				return w.retain(ctx, port, d.InvocationId, q.Scope)
			}
		case api.ValidateDrafts:
			if w.attempt.Operation == "syseng_validate_drafts" {
				return w.load(ctx, port, q.ExaminationId)
			}
		}
		return errExamination
	}
}

func (w *examinationAccess) matches(d bc.WorkflowDispatch) bool {
	return w.attempt.Caller.Role == api.CallerRoleAgent && w.attempt.Caller.ProjectId == w.scope.ProjectId &&
		d.Attempt != nil && reflect.DeepEqual(*d.Attempt, w.attempt) && d.Caller == w.attempt.Caller &&
		d.RepositoryEvidenceScope != nil && *d.RepositoryEvidenceScope == w.scope && d.InvocationId != ""
}

func (w *examinationAccess) load(ctx context.Context, port bc.ProjectRecordsPort, id string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case q := <-port.Selection:
		a := w.attempt.Caller
		expected := bc.RecordSelection{Caller: a, ExaminationId: &id}
		if id == "" || !reflect.DeepEqual(q, &expected) {
			return errExamination
		}
		record, err := readRecord[bc.RetainedExamination](ctx, w.tx, a.ProjectId, a.PrincipalId, string(a.Role), examinationRecord, id)
		if err != nil {
			return err
		}
		if record != nil && (record.Caller != a || record.ExaminationId != id || record.Examined.SnapshotId != w.scope.SnapshotId) {
			record = nil
		}
		return send(ctx, port.Records, &bc.ProjectRecordsResult{Examination: record})
	}
}

func (w *examinationAccess) retain(ctx context.Context, port bc.ProjectRecordsPort, id string, scope *string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case update := <-port.Update:
		if update == nil || update.Examination == nil || validateProjectRecordUpdate(update) != nil {
			return errExamination
		}
		record := update.Examination
		a := w.attempt.Caller
		if scope != nil && strings.TrimSpace(*scope) != "" && strings.TrimSpace(*scope) != strings.TrimSpace(record.Examined.Scope) {
			return errExamination
		}
		if !record.Examined.Accessible || !record.Examined.ClearScope || record.Caller != a || record.ExaminationId != id || record.Examined.SnapshotId != w.scope.SnapshotId || !reflect.DeepEqual(update, &bc.ProjectRecordUpdate{Caller: a, Examination: record}) {
			return errExamination
		}
		payload, err := encode(record)
		if err != nil {
			return err
		}
		w.committed, err = insertRetainedExamination(ctx, w.tx, a, record, payload)
		if err != nil {
			return err
		}
		return send(ctx, port.Commit, &bc.StoreReceipt{Committed: true})
	}
}
