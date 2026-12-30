package projectRecords

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"reflect"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Review uses one protected transaction for the enrolled reviewer, current
// validation, presentation and advancement. Ordinary writes stay disabled.
func (w DraftWriter) Review(ctx context.Context, caller api.AuthenticatedCaller, r bc.UC01DraftValidationRegistration, apply func(*bc.UC01ReviewLedger, []byte, []string) ([]byte, error)) error {
	s := w.Store
	p := caller.ProjectId
	if s == nil || caller.Role != api.CallerRoleEngineer || p != w.Anchor.Project || apply == nil {
		return errDraftDenied
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.db == nil || !s.live {
		return errDraftDenied
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := s.checkHead(ctx, tx, false); err != nil {
		return err
	}
	id, _, err := currentDraftRules(ctx, tx, w.Path, w.Anchor, bc.UC01AffectedDraft{Candidate: bc.UC01DraftCandidate{Base: r.Source.Base}})
	if err != nil || id.EngineerPrincipalId != caller.PrincipalId {
		return errDraftDenied
	}
	row, err := readRecord[registeredDraft](ctx, tx, p, "", "", registrationRecord, r.EffectId)
	if err != nil || row == nil || !reflect.DeepEqual(row.Receipt.Registration, r) || row.Receipt.RegisteredLedger == nil || row.Receipt.RegisteredDesignVersion == nil {
		return errDraftDenied
	}
	return s.settleRegistered(ctx, tx, p, id, row.Receipt, apply)
}

// A consumed review can record a protected reopening only against the
// exact checkpoint that the same decision produced. It does not grant
// permission to write an approved head.
type approvalCheckpoint struct {
	Version string
	Ledger  bc.UC01ReviewLedger
}

func (s *PolicyStore) settleRegistered(ctx context.Context, tx *sql.Tx, p string, authority bc.UC01DraftPolicyIdentity, r bc.UC01DraftValidationRegistrationReceipt, apply func(*bc.UC01ReviewLedger, []byte, []string) ([]byte, error)) error {
	const kind = "uc01-managed-review"
	reg := r.Registration
	schedule, err := readRecord[firstSchedule](ctx, tx, p, "", "", "uc01-draft-stage-schedule", "current")
	if err != nil || schedule == nil || !firstSame(ctx, tx, p, "design-version", schedule.Version) || !currentDraftSource(ctx, tx, p, reg.Source) {
		return errDraftDenied
	}
	ledger := r.RegisteredLedger
	if schedule.Version != *r.RegisteredDesignVersion {
		checkpoint, err := readRecord[approvalCheckpoint](ctx, tx, p, "", "", "uc01-approval-checkpoint", reg.EffectId)
		if err != nil || checkpoint == nil || checkpoint.Version != schedule.Version {
			return errDraftDenied
		}
		ledger = &checkpoint.Ledger
	}
	if !firstSame(ctx, tx, p, designRecord, *ledger) {
		return errDraftDenied
	}
	prior, err := readRecord[[]byte](ctx, tx, p, "", "", kind, reg.EffectId)
	if err != nil {
		return err
	}
	var previous []byte
	if prior != nil {
		previous = *prior
		// A clarification cannot transfer a withheld decision to a new
		// policy or replace another hold on the same project.
		expected, err := protectedChange(schedule.Version, authority, previous)
		if err != nil {
			return err
		}
		if expected != nil {
			saved, err := readRecord[designwork.Correction](ctx, tx, p, "", "", correctionRecord, "current")
			if err != nil || !reflect.DeepEqual(saved, expected) {
				return errDraftDenied
			}
		}
	}
	stages := make([]string, 0, len(ledger.Approved)+len(ledger.Working))
	for _, approved := range ledger.Approved {
		stages = append(stages, approved.ReviewedOffer.Draft.Revision.StageName)
	}
	for _, draft := range ledger.Working {
		stages = append(stages, draft.Revision.StageName)
	}
	records, err := readScenarioAgreements(ctx, tx, p, stages)
	if err != nil {
		return err
	}
	state := map[string]json.RawMessage{}
	if previous != nil {
		if err := json.Unmarshal(previous, &state); err != nil {
			return errDraftDenied
		}
	}
	state["scenarioRecords"], err = json.Marshal(records)
	if err != nil {
		return err
	}
	previous, err = json.Marshal(state)
	if err != nil {
		return err
	}
	count := len(ledger.Approved)
	next, err := apply(ledger, previous, slices.Clone(schedule.Schedule.EffectiveOrder))
	if err != nil || next == nil {
		return err
	}
	if err := settleScenarioReview(ctx, tx, p, reg, ledger, previous, next); err != nil {
		return err
	}
	rows := []designRow{{kind, reg.EffectId, next}}
	if len(ledger.Approved) != count {
		pending := schedule.Schedule.PendingStages
		if len(pending) == 0 || pending[0] != reg.Source.Revision.StageName || len(ledger.Approved) != count+1 || ledger.Approved[count].ReviewedOffer.Draft.Revision != reg.Source.Revision {
			return errDraftDenied
		}
		schedule.Schedule.PendingStages = slices.Clone(pending[1:])
		schedule.Version = rand.Text()
		rows = append(rows, designRow{"uc01-approval-checkpoint", reg.EffectId, approvalCheckpoint{schedule.Version, *ledger}}, designRow{designRecord, "current", ledger}, designRow{"design-version", "current", schedule.Version}, designRow{"uc01-draft-stage-schedule", "current", schedule})
	}
	change, err := protectedChange(schedule.Version, authority, next)
	if err != nil {
		return err
	}
	if change != nil {
		rows = append(rows, designRow{correctionRecord, "current", *change})
	}
	if err := writeDesignRows(ctx, tx, p, rows); err != nil {
		return err
	}
	if err := s.checkHead(ctx, tx, true); err != nil {
		return err
	}
	return tx.Commit()
}
