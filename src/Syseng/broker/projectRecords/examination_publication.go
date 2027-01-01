package projectRecords

import (
	"context"
	"database/sql"
	"os"
	"reflect"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Capture only intakes already present when the protected work starts.
func MatchExamination(ctx context.Context, q api.ExamineCodebase) error {
	w, _ := ctx.Value(activeExaminationKey{}).(*examinationAccess)
	if os.Getenv("SYSENG_ENABLE_WORKSPACE") != "1" || w == nil || q.Scope == nil || q.Repository.SnapshotKey != w.scope.SnapshotId || !canonicalPolicyValue(*q.Scope) {
		return nil
	}
	a := w.attempt.Caller
	id := intakeID(a, w.scope.SnapshotId, *q.Scope)
	r, err := loadIntake(ctx, w.tx, a, id)
	if err != nil {
		return err
	}
	if r != nil && r.Request.ExaminationId == nil && r.Request.Scope == *q.Scope && r.Snapshot == w.scope.SnapshotId {
		w.intake = id
	}
	return nil
}

// The evidence commit may survive a denied publication. Link it for the
// engineer only in the separate transaction that releases the agent reply.
func PublishExamination(ctx context.Context, reply api.ExaminationReply) error {
	w, _ := ctx.Value(examinationKey{}).(*examinationWork)
	if os.Getenv("SYSENG_ENABLE_WORKSPACE") != "1" || w == nil || w.intake == "" {
		return nil
	}
	f, ok := ctx.Value(currentPolicyFenceKey{}).(*currentPolicyFence)
	if !ok || f == nil {
		return errExamination
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.active || f.store != w.store || !reflect.DeepEqual(f.attempt, w.attempt) || f.attempt.Operation != "syseng_examine_codebase" {
		return errExamination
	}
	return w.linkExamination(ctx, f.tx, reply)
}

func (w *examinationWork) linkExamination(ctx context.Context, tx *sql.Tx, reply api.ExaminationReply) error {
	a := w.attempt.Caller
	r, err := loadIntake(ctx, tx, a, w.intake)
	if err != nil || r == nil || reply.Scope == nil || reply.SnapshotId == nil ||
		*reply.Scope != r.Request.Scope || *reply.SnapshotId != r.Snapshot || r.Request.Id != w.intake {
		return errExamination
	}
	if r.Request.ExaminationId != nil {
		return nil
	}
	r.Request.ExaminationId = reply.ExaminationId
	r.Gaps = nil
	if reply.ExaminationId == nil {
		r.Gaps = reply.Gaps
		if len(r.Gaps) == 0 {
			r.Gaps = reply.Clarification
		}
	}
	return r.update(ctx, tx, a)
}

func (r *examinationIntake) update(ctx context.Context, tx *sql.Tx, a api.AuthenticatedCaller) error {
	raw, err := encode(r)
	if err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, `UPDATE project_records SET payload=? WHERE project_id=? AND principal_id=? AND role=? AND record_type=? AND record_key=?`, raw, a.ProjectId, a.PrincipalId, a.Role, intakeRecord, r.Request.Id)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return errExamination
	}
	return nil
}
