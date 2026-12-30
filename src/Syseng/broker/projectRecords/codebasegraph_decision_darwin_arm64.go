//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"context"
	"database/sql"
	"reflect"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type n1DecisionCheck func([]byte, api.AuthenticatedCaller, bc.UC01DraftValidationRegistrationReceipt) (bool, bool)

// VerifyN1Decision returns only a qualification verdict. The private
// review records and decision do not cross the broker boundary.
func (o *N1Opened) VerifyN1Decision(ctx context.Context, check n1DecisionCheck) error {
	if o == nil || o.Controller == nil || ctx == nil {
		return errInstallation
	}
	return o.Controller.WithActive(ctx, func() error {
		_, _, err := o.verifiedDecision(ctx, check)
		return err
	})
}

func (o *N1Opened) verifiedDecision(ctx context.Context, check n1DecisionCheck) (string, bool, error) {
	if check == nil || o.policy.head == nil {
		return "", false, errInstallation
	}
	tx, err := o.policy.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return "", false, err
	}
	defer tx.Rollback()
	if err = o.policy.checkHead(ctx, tx, false); err != nil {
		return "", false, err
	}
	var effect string
	err = tx.QueryRowContext(ctx, `SELECT min(record_key) FROM project_records WHERE project_id=? AND record_type='uc01-managed-review' HAVING count(*)=1`, pilotProject).Scan(&effect)
	if err != nil || effect == "" {
		return "", false, errInstallation
	}
	row, err := readRecord[registeredDraft](ctx, tx, pilotProject, "", "", registrationRecord, effect)
	if err != nil || row == nil || row.Receipt.Registration.EffectId != effect || row.Receipt.RegisteredDesignVersion == nil || row.Receipt.RegisteredLedger == nil {
		return "", false, errInstallation
	}
	source := row.Receipt.Registration.Source
	if source.Revision.Fingerprint != pilotOverlay || !currentDraftSource(ctx, tx, pilotProject, source) {
		return "", false, errInstallation
	}
	review, err := readRecord[[]byte](ctx, tx, pilotProject, "", "", "uc01-managed-review", effect)
	if err != nil || review == nil {
		return "", false, errInstallation
	}
	reviewer := api.AuthenticatedCaller{PrincipalId: pilotEngineer, Role: api.CallerRoleEngineer, ProjectId: pilotProject}
	withheld, ok := check(*review, reviewer, row.Receipt)
	if !ok {
		return "", false, errInstallation
	}
	version, err := n1ReviewedVersion(ctx, tx, row.Receipt, withheld)
	if err != nil || ctx.Err() != nil {
		return "", false, errInstallation
	}
	return version, withheld, nil
}

func n1ReviewedVersion(ctx context.Context, tx *sql.Tx, r bc.UC01DraftValidationRegistrationReceipt, withheld bool) (string, error) {
	schedule, err := readRecord[firstSchedule](ctx, tx, pilotProject, "", "", "uc01-draft-stage-schedule", "current")
	if err != nil || schedule == nil || schedule.Version == "" || !firstSame(ctx, tx, pilotProject, "design-version", schedule.Version) {
		return "", errInstallation
	}
	approval, err := readRecord[approvalCheckpoint](ctx, tx, pilotProject, "", "", "uc01-approval-checkpoint", r.Registration.EffectId)
	if err != nil || len(r.RegisteredLedger.Working) != 1 || len(r.RegisteredLedger.Approved) != 0 {
		return "", errInstallation
	}
	expected := *r.RegisteredLedger
	if withheld {
		if approval != nil || schedule.Version != *r.RegisteredDesignVersion {
			return "", errInstallation
		}
	} else {
		if approval == nil || approval.Version != schedule.Version || schedule.Version == *r.RegisteredDesignVersion || len(approval.Ledger.Approved) != 1 {
			return "", errInstallation
		}
		saved := approval.Ledger.Approved[0].ReviewedOffer
		if saved.OfferId != r.Registration.Validation.AttemptId || !N1OfferMatches(saved) || !reflect.DeepEqual(saved.Draft, expected.Working[0]) {
			return "", errInstallation
		}
		expected.Approved = approval.Ledger.Approved
		if !reflect.DeepEqual(approval.Ledger, expected) {
			return "", errInstallation
		}
	}
	if !firstSame(ctx, tx, pilotProject, designRecord, expected) {
		return "", errInstallation
	}
	return schedule.Version, nil
}
