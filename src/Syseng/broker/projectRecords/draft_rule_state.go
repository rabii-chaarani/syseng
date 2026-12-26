package projectRecords

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
)

const draftRuleAuthority = "uc01-draft-rule-authority"

func draftRuleState(ctx context.Context, db rowQuerier, project string) ([]byte, error) {
	var data []byte
	err := db.QueryRowContext(ctx, `SELECT payload FROM project_records
		WHERE project_id = ? AND principal_id = '' AND role = '' AND record_type = ? AND record_key = 'current'`,
		project, draftRuleAuthority).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return data, err
}

// ProvisionDraftRuleState applies the protected installer's exact transition in the Records transaction.
func ProvisionDraftRuleState(ctx context.Context, recordsPath string, anchor DraftRuleAnchor, data []byte) error {
	next, err := verifyDraftRulePackage(data, anchor, recordsPath, true)
	if err != nil {
		return err
	}
	store, err := OpenPolicyStore(ctx, recordsPath)
	if err != nil {
		return err
	}
	defer store.Close()
	return store.persistDraftRuleTransition(ctx, recordsPath, anchor, data, next)
}

func (store *PolicyStore) persistDraftRuleTransition(ctx context.Context, recordsPath string, anchor DraftRuleAnchor,
	data []byte, next draftRuleTransition) error {
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	retained, err := draftRuleState(ctx, tx, anchor.Project)
	if err != nil {
		return err
	}
	if bytes.Equal(retained, data) {
		return nil
	}
	if retained != nil {
		previous, err := verifyDraftRulePackage(retained, anchor, recordsPath, false)
		if err != nil || previous.Generation >= next.Generation ||
			(next.Status == "retired" && next.Activation != previous.Activation) {
			return errors.New("protected draft authority cannot replace conflicting retained state")
		}
	}
	if err := writeDraftRuleState(ctx, tx, anchor.Project, data); err != nil {
		return err
	}
	return tx.Commit()
}

func writeDraftRuleState(ctx context.Context, tx *sql.Tx, project string, data []byte) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO project_records
		(project_id,principal_id,role,record_type,record_key,payload) VALUES (?, '', '', ?, 'current', ?)
		ON CONFLICT(project_id,principal_id,role,record_type,record_key) DO UPDATE SET payload=excluded.payload`,
		project, draftRuleAuthority, data)
	return err
}

// DraftRuleAuthorityStatus verifies retained signed bytes without provisioning or changing authority.
func (store *PolicyStore) DraftRuleAuthorityStatus(ctx context.Context, recordsPath string, anchor DraftRuleAnchor) string {
	data, err := draftRuleState(ctx, store.db, anchor.Project)
	if err != nil || data == nil {
		return "unavailable"
	}
	transition, err := verifyDraftRulePackage(data, anchor, recordsPath, true)
	if err != nil {
		return "unavailable"
	}
	if transition.Status == "retired" {
		return "retired"
	}
	return "current"
}
