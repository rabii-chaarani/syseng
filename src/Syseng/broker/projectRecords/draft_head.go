package projectRecords

import (
	"context"
	"database/sql"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// DraftHead obtains the immutable base, retained overlay and accepted inputs
// from one version. A pending outcome prevents any further proposal.
func (w DraftWriter) DraftHead(ctx context.Context, a api.AgentAttempt, q bc.UC01DraftPreparationRead, check firstCheck) (designwork.Head, error) {
	var h designwork.Head
	err := w.fence(ctx, a, check, func(tx *sql.Tx) error {
		p := a.Caller.ProjectId
		if q.Exchange.InvocationId == "" || q.Exchange.RequestId == "" {
			return errDraftDenied
		}
		pending, err := readRecord[draftSettlement](ctx, tx, p, "", "", pendingDraft, "current")
		if err != nil || pending != nil {
			return errDraftDenied
		}
		schedule, err := readRecord[firstSchedule](ctx, tx, p, "", "", "uc01-draft-stage-schedule", "current")
		if err != nil || schedule == nil || !firstSame(ctx, tx, p, "design-version", schedule.Version) {
			return errDraftDenied
		}
		key, err := readRecord[bc.UC01FirstNeedsEffectKey](ctx, tx, p, "", "", "uc01-first-consumed", "current")
		if err != nil || key == nil || key.Caller != a.Caller {
			return errDraftDenied
		}
		change, err := currentCorrection(ctx, tx, p, schedule.Version)
		if err != nil {
			if change != nil && change.AwaitingFeedback && change.Target.StageName == q.StageName {
				authority, _, e := currentDraftRules(ctx, tx, w.Path, w.Anchor, bc.UC01AffectedDraft{Candidate: bc.UC01DraftCandidate{Base: key.Base}})
				if e == nil && authority == change.Authority {
					return &designwork.PendingFeedback{Snapshot: key.Base.Scope.SnapshotId, Earlier: change.EarlierDecision}
				}
			}
			return errDraftDenied
		}
		if change != nil {
			if change.Target.StageName != q.StageName {
				return errDraftDenied
			}
			schedule.Schedule.PendingStages = append([]string{q.StageName}, slices.DeleteFunc(slices.Clone(schedule.Schedule.PendingStages), func(s string) bool { return s == q.StageName })...)
		}
		if len(schedule.Schedule.PendingStages) == 0 || schedule.Schedule.PendingStages[0] != q.StageName {
			return errDraftDenied
		}
		ledger, err := readRecord[bc.UC01ReviewLedger](ctx, tx, p, "", "", designRecord, "current")
		if err != nil || ledger == nil {
			return errDraftDenied
		}
		h = designwork.Head{Correction: change, Version: schedule.Version, Ledger: *ledger, Read: bc.UC01DraftReadSet{Request: q, CurrentStage: q.StageName, Schedule: &schedule.Schedule, Base: key.Base}}
		if err := readHeadSource(ctx, tx, &h, *key); err != nil {
			return err
		}
		if h.Correction != nil || h.Previous != nil {
			h.ScenarioAgreements, err = readScenarioAgreements(ctx, tx, p, schedule.Schedule.EffectiveOrder)
		}
		return err
	})
	if err != nil {
		return designwork.Head{}, err
	}
	return h, nil
}

func readHeadSource(ctx context.Context, tx *sql.Tx, h *designwork.Head, k bc.UC01FirstNeedsEffectKey) error {
	p, stage := k.Caller.ProjectId, h.Read.CurrentStage
	for _, approval := range h.Ledger.Approved {
		r := approval.ReviewedOffer.Draft.Revision
		if h.Correction != nil && slices.Index(h.Read.Schedule.EffectiveOrder, r.StageName) >= slices.Index(h.Read.Schedule.EffectiveOrder, stage) {
			continue
		}
		if r.StageName == stage {
			return errDraftDenied
		}
		if !slices.Contains(h.Ledger.Revalidate, r.StageName) {
			src, err := readRecord[bc.UC01WorkingDraftSource](ctx, tx, p, "", "", draftSource, r.StageName)
			if err != nil || src == nil || src.Base != k.Base || src.Revision != r || !slices.Equal(src.ObservedInputs, approval.ReviewedOffer.Draft.Inputs) {
				return errDraftDenied
			}
			h.Sources = append(h.Sources, *src)
			h.Read.ApprovedInputs = append(h.Read.ApprovedInputs, r)
		}
	}
	src, err := readRecord[bc.UC01WorkingDraftSource](ctx, tx, p, "", "", draftSource, stage)
	if err != nil {
		return err
	}
	if src != nil {
		if src.Base != k.Base {
			return errDraftDenied
		}
		if slices.Contains(h.Ledger.Revalidate, stage) {
			prior, err := readRecord[designwork.RevisionInventory](ctx, tx, p, "", "", draftInventory, stage)
			if err != nil || prior == nil || prior.Revision != src.Revision {
				return errDraftDenied
			}
			h.Inventory = &prior.Verified
		}
		h.Previous = src
		h.Read.Predecessor = &src.Revision
	} else if stage == "Needs" {
		state, err := readRecord[firstState](ctx, tx, p, "", "", "uc01-first-state", "current")
		if err != nil || state == nil || !sameFirstRecords(ctx, tx, *state, k, h.Version) {
			return errDraftDenied
		}
		r, err := readRecord[bc.UC01FirstNeedsSettlement](ctx, tx, p, "", "", "uc01-first-settlement", k.EffectId)
		if err != nil || r == nil || currentFirstNeeds(ctx, tx, *state, r) == nil {
			return errDraftDenied
		}
		h.Read.FirstNeedsLineage = &bc.UC01FirstNeedsSourceLineage{OriginalEffectId: k.EffectId, ReservationId: k.ReservationId, Base: k.Base, DesignVersion: h.Version}
	}
	return nil
}

// RegistrationVersion is issued only for the actual current source after
// independent reconciliation. Register compares it again inside the writer.
func (w DraftWriter) RegistrationVersion(ctx context.Context, a api.AgentAttempt, src bc.UC01WorkingDraftSource, check firstCheck) (string, error) {
	var version string
	err := w.fence(ctx, a, check, func(tx *sql.Tx) error {
		p := a.Caller.ProjectId
		v, err := readRecord[string](ctx, tx, p, "", "", "design-version", "current")
		if err != nil || v == nil || !currentDraftSource(ctx, tx, p, src) {
			return errDraftDenied
		}
		version = *v
		return nil
	})
	return version, err
}
