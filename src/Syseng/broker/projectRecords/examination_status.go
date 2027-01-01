package projectRecords

import (
	"context"
	"database/sql"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (r *examinationIntake) status(ctx context.Context, tx *sql.Tx, agent api.AuthenticatedCaller) (api.WorkspaceStatus, error) {
	out := api.WorkspaceStatus{SourceRevision: &r.Snapshot, ExaminationIntake: &r.Request, Outcome: api.UC01OutcomeQuestion}
	if r.Request.ExaminationId == nil {
		if len(r.Gaps) > 0 {
			out.Outcome = api.UC01OutcomeBlocked
			out.Gaps = r.Gaps
		}
		return out, nil
	}
	id := *r.Request.ExaminationId
	record, err := readRecord[bc.RetainedExamination](ctx, tx, agent.ProjectId, agent.PrincipalId, string(agent.Role), examinationRecord, id)
	if err != nil || record == nil ||
		record.Caller != agent || record.ExaminationId != id || record.Examined.SnapshotId != r.Snapshot ||
		strings.TrimSpace(record.Examined.Scope) != r.Request.Scope || !record.Examined.Accessible || !record.Examined.ClearScope {
		return api.WorkspaceStatus{}, errExamination
	}
	out.Outcome = api.UC01OutcomeAccepted
	out.Citations = record.Examined.CitedEvidence
	out.Gaps = record.Examined.Gaps
	return out, nil
}
