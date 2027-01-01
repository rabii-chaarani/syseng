package projectRecords

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type selectionRecord struct {
	Revision  string
	Engineer  string
	Selection api.ApprovalSelection
}

func (s *PolicyStore) ReadWorkspaceSelection(ctx context.Context, caller api.AuthenticatedCaller) (api.ApprovalSettings, error) {
	return s.workspaceSelection(ctx, caller, nil)
}

func (s *PolicyStore) SaveWorkspaceSelection(ctx context.Context, caller api.AuthenticatedCaller, change api.ReplaceApprovalPoints) (api.ApprovalSettings, error) {
	return s.workspaceSelection(ctx, caller, &change)
}

func (s *PolicyStore) workspaceSelection(ctx context.Context, caller api.AuthenticatedCaller, change *api.ReplaceApprovalPoints) (api.ApprovalSettings, error) {
	var none api.ApprovalSettings
	if s == nil || !validCaller(caller) || caller.Role != api.CallerRoleEngineer {
		return none, errors.New("project engineer required")
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.db == nil || s.head != nil {
		return none, errors.New("ordinary workspace records unavailable")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return none, err
	}
	defer tx.Rollback()
	if s.workspacePolicies != nil && (caller.ProjectId != s.workspacePolicies[0].Caller.ProjectId || !workspacePermitted(ctx, tx, s.workspacePolicies)) {
		return none, ErrStandaloneStale
	}
	record, err := readWorkspacePolicy(ctx, tx, caller.ProjectId)
	if err != nil {
		return none, err
	}
	if change != nil {
		if record.Revision == "" || record.Revision != change.ExpectedRevision {
			return none, ErrStandaloneStale
		}
		record = selectionRecord{Revision: rand.Text(), Engineer: caller.PrincipalId, Selection: change.Selection}
		if err := commitWorkspacePolicy(ctx, tx, caller.ProjectId, record); err != nil {
			return none, err
		}
	}
	if err = tx.Commit(); err != nil {
		return none, err
	}
	return api.ApprovalSettings{PolicyRevision: record.Revision, Selection: record.Selection}, nil
}

func readWorkspacePolicy(ctx context.Context, tx *sql.Tx, project string) (selectionRecord, error) {
	var raw []byte
	var record selectionRecord
	err := tx.QueryRowContext(ctx, `SELECT payload FROM project_records
        WHERE project_id=? AND principal_id='' AND role='engineer'
        AND record_type='workspace-selection' AND record_key='current'`, project).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		record.Revision = fmt.Sprintf("initial-%x", sha256.Sum256([]byte(project)))
		record.Selection = api.ApprovalSelection{Preset: api.ReviewPresetHuman, Points: []string{}}
		return record, nil
	}
	if err != nil {
		return record, err
	}
	err = json.Unmarshal(raw, &record)
	return record, err
}

func commitWorkspacePolicy(ctx context.Context, tx *sql.Tx, project string, record selectionRecord) error {
	// shortcut: only idle projects, retire pending offers atomically before enabling live edits.
	var pending bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM project_records WHERE project_id=?
        AND record_type IN ('workspace-pending','workspace-uncertain'))`, project).Scan(&pending); err != nil {
		return err
	}
	if pending {
		return errors.New("resolve the outstanding workspace decision first")
	}
	payload, err := json.Marshal(record)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO project_records(project_id,principal_id,role,record_type,record_key,payload)
        VALUES(?,'','engineer','workspace-selection','current',?)
        ON CONFLICT(project_id,principal_id,role,record_type,record_key) DO UPDATE SET payload=excluded.payload`, project, payload)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO project_records(project_id,principal_id,role,record_type,record_key,payload)
        VALUES(?,?,'engineer','workspace-selection-history',?,?)`, project, record.Engineer, record.Revision, payload)
	return err
}
