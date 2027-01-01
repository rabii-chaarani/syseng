package projectRecords

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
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
		if !st.ValidSelection(change.Selection) || record.Revision == "" || record.Revision != change.ExpectedRevision {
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

func initialWorkspaceRevision(project string) string {
	return fmt.Sprintf("initial-%x", sha256.Sum256([]byte(project)))
}

func readWorkspacePolicy(ctx context.Context, tx *sql.Tx, project string) (selectionRecord, error) {
	var raw []byte
	var record selectionRecord
	err := tx.QueryRowContext(ctx, `SELECT payload FROM project_records
        WHERE project_id=? AND principal_id='' AND role='engineer'
        AND record_type='workspace-selection' AND record_key='current'`, project).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		record.Revision = initialWorkspaceRevision(project)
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
	// Unresolved workspace operations still require reconciliation.
	var pending bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM project_records WHERE project_id=?
        AND record_type IN ('workspace-pending','workspace-uncertain'))`, project).Scan(&pending); err != nil {
		return err
	}
	if pending {
		return errors.New("resolve the outstanding workspace decision first")
	}
	if err := retireStandaloneFinal(ctx, tx, project, record.Selection); err != nil {
		return err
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
	if err != nil {
		return err
	}
	return retireStandaloneDrafts(ctx, tx, project, record)
}

// Archive the affected suffix without rewriting a checked draft or its decision.
// Keeping only the accepted prefix active also prevents reviving older offers.
func retireStandaloneDrafts(ctx context.Context, tx *sql.Tx, project string, policy selectionRecord) error {
	rows, err := tx.QueryContext(ctx, `SELECT rowid,principal_id,role,payload FROM project_records WHERE project_id=? AND record_type=? ORDER BY rowid`, project, standaloneRevisionRecord)
	if err != nil {
		return err
	}
	defer rows.Close()
	type scope struct{ author, role, profile, design string }
	type prefix struct {
		last            int64
		reopen, pending bool
	}
	histories := map[scope]prefix{}
	for rows.Next() {
		var key scope
		var row int64
		var data []byte
		if err := rows.Scan(&row, &key.author, &key.role, &data); err != nil {
			return err
		}
		record, err := decode[standaloneRevisionEnvelope](data)
		if err != nil {
			return err
		}
		r := record.Revision
		if r.PolicyRevision == "" {
			continue
		}
		key.profile, key.design = record.Profile, record.Design
		p := histories[key]
		p.pending = r.Status == "pending" || r.Status == "validating"
		if r.Status == "approved" && !p.reopen {
			if r.Reviewer == "automatic" && st.RequiresReview(policy.Selection, r.Stage) {
				p.reopen = true
			} else {
				p.last = row
			}
		}
		histories[key] = p
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for key, p := range histories {
		if !p.reopen && !p.pending {
			continue
		}
		prefix := standaloneRecordPrefix(key.profile, key.design)
		_, err := tx.ExecContext(ctx, `UPDATE project_records SET record_type=? WHERE project_id=? AND principal_id=? AND role=?
 AND ((record_type=? AND rowid>? AND substr(record_key,1,length(?))=?) OR (record_type=? AND record_key=?))`,
			"standalone-retired-"+policy.Revision, project, key.author, key.role, standaloneRevisionRecord, p.last, prefix, prefix, standaloneFinal, prefix+"current")
		if err != nil {
			return err
		}
	}
	return nil
}

func checkStandaloneDecisions(ctx context.Context, tx *sql.Tx, project string, records []standaloneRevisionEnvelope) error {
	if len(records) == 0 || records[0].Revision.PolicyRevision == "" {
		return nil
	}
	policies := map[string]api.ApprovalSelection{initialWorkspaceRevision(project): {Preset: api.ReviewPresetHuman}}
	for _, row := range records {
		r := row.Revision
		if r.Reviewer == "" {
			continue
		}
		selection, ok := policies[r.PolicyRevision]
		if !ok {
			var data []byte
			err := tx.QueryRowContext(ctx, `SELECT payload FROM project_records WHERE project_id=? AND role='engineer' AND record_type='workspace-selection-history' AND record_key=?`, project, r.PolicyRevision).Scan(&data)
			if err != nil {
				return err
			}
			var saved selectionRecord
			if err := json.Unmarshal(data, &saved); err != nil {
				return err
			}
			if saved.Revision != r.PolicyRevision || saved.Engineer == "" || !st.ValidSelection(saved.Selection) {
				return ErrStandaloneStale
			}
			selection = saved.Selection
			policies[r.PolicyRevision] = selection
		}
		if (r.Reviewer == "automatic") == st.RequiresReview(selection, r.Stage) {
			return ErrStandaloneStale
		}
	}
	return nil
}
