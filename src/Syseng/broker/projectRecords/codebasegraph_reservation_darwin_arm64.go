//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"context"
	"database/sql"
	"encoding/json"
	"reflect"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (s *N1Stores) checkReservation(ctx context.Context, o *N1Opened, tx *sql.Tx, reopen bool) error {
	project := s.spec.Caller.ProjectId
	state := s.spec.State
	var retained []byte
	var spent, receipt sql.NullString
	if err := o.control.QueryRowContext(ctx, `SELECT spent,receipt FROM activation WHERE project=? AND manifest=? AND revoked=0`, project, n1Manifest(s.spec)).Scan(&spent, &receipt); err != nil {
		return errInstallation
	}
	if err := o.journal.QueryRowContext(ctx, `SELECT retained FROM first_needs WHERE project=? AND proof=? AND generation=?`, project, state.ProofID, state.ProofRevision).Scan(&retained); err != nil {
		return errInstallation
	}
	if !reopen {
		if spent.Valid || receipt.Valid || retained != nil {
			return errInstallation
		}
		return firstVacant(ctx, tx, project, state)
	}
	if !spent.Valid || spent.String == "" || !receipt.Valid || receipt.String != draftDigest(retained) {
		return errInstallation
	}
	k, err := canonicalDraftRuleJSON[bc.UC01FirstNeedsEffectKey](retained)
	if err != nil || k.EffectId != spent.String || k.Caller != s.spec.Caller || k.Base != state.Base || k.ProofId != state.ProofID || k.ProofRevision != state.ProofRevision || k.PolicyRevision != state.PolicyRevision || k.ReservationId == "" || !validInitialOrder(k.Schedule) {
		return errInstallation
	}
	return checkN1Design(ctx, tx, state, k)
}

func checkN1Design(ctx context.Context, tx *sql.Tx, state firstState, k bc.UC01FirstNeedsEffectKey) error {
	project := k.Caller.ProjectId
	if !firstSame(ctx, tx, project, "uc01-first-consumed", k) {
		return errInstallation
	}
	settled, err := readRecord[bc.UC01FirstNeedsSettlement](ctx, tx, project, "", "", "uc01-first-settlement", k.EffectId)
	if err != nil || settled == nil || settled.Outcome != bc.UC01FirstNeedsSettlementKindCommitted || settled.CommittedDesignVersion == nil || *settled.CommittedDesignVersion == "" || !reflect.DeepEqual(settled.Key, k) {
		return errInstallation
	}
	source, err := readRecord[bc.UC01WorkingDraftSource](ctx, tx, project, "", "", draftSource, "Needs")
	if err != nil {
		return errInstallation
	}
	if source == nil {
		if currentFirstNeeds(ctx, tx, state, settled) == nil {
			return errInstallation
		}
		return nil
	}
	return checkN1SavedDraft(ctx, tx, settled, *source)
}

func checkN1SavedDraft(ctx context.Context, tx *sql.Tx, settled *bc.UC01FirstNeedsSettlement, source bc.UC01WorkingDraftSource) error {
	k := settled.Key
	project := k.Caller.ProjectId
	raw, err := json.Marshal(source.Overlay)
	if err != nil || source.Base != k.Base || source.Revision.StageName != "Needs" || source.Revision.Fingerprint != pilotOverlay || draftDigest(raw) != pilotOverlay || len(source.ObservedInputs) != 0 {
		return errInstallation
	}
	schedule, err := readRecord[firstSchedule](ctx, tx, project, "", "", "uc01-draft-stage-schedule", "current")
	if err != nil || schedule == nil || schedule.Version == "" || schedule.Version == *settled.CommittedDesignVersion || !firstSame(ctx, tx, project, "design-version", schedule.Version) {
		return errInstallation
	}
	ledger, err := readRecord[bc.UC01ReviewLedger](ctx, tx, project, "", "", designRecord, "current")
	if err != nil || ledger == nil || len(ledger.Approved) > 1 {
		return errInstallation
	}
	want := k.Schedule
	if len(ledger.Approved) == 1 {
		if ledger.Approved[0].ReviewedOffer.Draft.Revision != source.Revision {
			return errInstallation
		}
		want.PendingStages = want.PendingStages[1:]
	} else if len(ledger.Working) != 1 || ledger.Working[0].Revision != source.Revision {
		return errInstallation
	}
	if !reflect.DeepEqual(schedule.Schedule, want) {
		return errInstallation
	}
	return nil
}
