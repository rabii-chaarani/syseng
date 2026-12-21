package projectRecords

import (
	"context"
	"database/sql"
	"encoding/json"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Assembly reads the exact approved closure without advancing the checkpoint.
func (w DraftWriter) Assembly(ctx context.Context, a api.AgentAttempt, check firstCheck) (designwork.Head, error) {
	var h designwork.Head
	err := w.fence(ctx, a, check, func(tx *sql.Tx) error {
		p := a.Caller.ProjectId
		schedule, err := readRecord[firstSchedule](ctx, tx, p, "", "", "uc01-draft-stage-schedule", "current")
		if err != nil || schedule == nil || len(schedule.Schedule.PendingStages) != 0 || schedule.Version == "" || !firstSame(ctx, tx, p, "design-version", schedule.Version) {
			return errDraftDenied
		}
		if change, err := currentCorrection(ctx, tx, p, schedule.Version); err != nil || change != nil {
			return errDraftDenied
		}
		ledger, err := readRecord[bc.UC01ReviewLedger](ctx, tx, p, "", "", designRecord, "current")
		if err != nil || ledger == nil || len(ledger.Revalidate) > 0 || len(ledger.Approved)+1 != len(schedule.Schedule.EffectiveOrder) {
			return errDraftDenied
		}
		h = designwork.Head{Version: schedule.Version, Ledger: *ledger, Read: bc.UC01DraftReadSet{Schedule: &schedule.Schedule}}
		byStage := map[string]api.UC01RevisionBinding{}
		for _, approval := range ledger.Approved {
			r := approval.ReviewedOffer.Draft.Revision
			if _, duplicate := byStage[r.StageName]; duplicate {
				return errDraftDenied
			}
			byStage[r.StageName] = r
		}
		for _, stage := range schedule.Schedule.EffectiveOrder[:len(ledger.Approved)] {
			r, ok := byStage[stage]
			if !ok {
				return errDraftDenied
			}
			src, err := readRecord[bc.UC01WorkingDraftSource](ctx, tx, p, "", "", draftSource, r.StageName)
			if err != nil || src == nil || src.Revision != r || src.Base.Scope.ProjectId != p || src.Base.Scope.SnapshotId != w.Anchor.Snapshot || src.Base.ModelEntry != w.Anchor.Entry {
				return errDraftDenied
			}
			raw, err := json.Marshal(src.Overlay)
			if err != nil || draftDigest(raw) != r.Fingerprint {
				return errDraftDenied
			}
			h.Sources = append(h.Sources, *src)
		}
		return nil
	})
	if err != nil {
		return designwork.Head{}, err
	}
	return h, nil
}
