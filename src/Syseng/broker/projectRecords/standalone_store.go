package projectRecords

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const standaloneRevisionRecord = "standalone-design-revision"

// ErrStandaloneStale reports a revision or review offer that no longer matches the current head.
var ErrStandaloneStale = errors.New("standalone revision is stale")

type StandaloneRevision = standalone.Revision

type standaloneRevisionEnvelope struct {
	Design    string
	Profile   string
	Interview api.UC01CapturedNeeds
	Revision  StandaloneRevision
}

func (store *PolicyStore) LoadStandalone(ctx context.Context, attempt api.AgentAttempt, design string) ([]StandaloneRevision, error) {
	fence, release, err := currentStandaloneFence(ctx, store, attempt, design)
	if err != nil {
		return nil, err
	}
	defer release()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	records, err := loadStandaloneEnvelopes(ctx, fence.tx, attempt, design)
	if err != nil {
		return nil, err
	}
	revisions := make([]StandaloneRevision, len(records))
	for i, record := range records {
		revisions[i] = record.Revision
	}
	return revisions, nil
}

func (store *PolicyStore) StandaloneSelection(ctx context.Context, attempt api.AgentAttempt, design string) (api.ApprovalSettings, error) {
	fence, release, err := currentStandaloneFence(ctx, store, attempt, design)
	if err != nil {
		return api.ApprovalSettings{}, err
	}
	defer release()
	record, err := readWorkspacePolicy(ctx, fence.tx, attempt.Caller.ProjectId)
	return api.ApprovalSettings{PolicyRevision: record.Revision, Selection: record.Selection}, err
}

func (store *PolicyStore) SaveStandalone(
	ctx context.Context,
	attempt api.AgentAttempt,
	design string,
	interview api.UC01CapturedNeeds,
	expected string,
	next StandaloneRevision,
) error {
	fence, release, err := currentStandaloneFence(ctx, store, attempt, design)
	if err != nil {
		return err
	}
	defer release()
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := validateStandaloneRevision(next); err != nil {
		return err
	}
	if next.PolicyRevision != "" {
		record, err := readWorkspacePolicy(ctx, fence.tx, attempt.Caller.ProjectId)
		if err != nil {
			return err
		}
		if record.Revision != next.PolicyRevision || !standalone.ValidSelection(record.Selection) {
			return ErrStandaloneStale
		}
		if next.Reviewer != "" && (next.Reviewer == "automatic") == standalone.RequiresReview(record.Selection, next.Stage) {
			return ErrStandaloneStale
		}
	}
	records, err := loadStandaloneEnvelopes(ctx, fence.tx, attempt, design)
	if err != nil {
		return err
	}
	insert, current, err := validateStandaloneSave(records, attempt, design, interview, expected, next)
	if err != nil {
		return err
	}
	envelope := standaloneRevisionEnvelope{
		Design: design, Profile: attempt.ProfileId, Interview: interview, Revision: next,
	}
	payload, err := encode(envelope)
	if err != nil {
		return err
	}
	recordKey := standaloneRecordKey(attempt.ProfileId, design, next.ID)
	var result sql.Result
	if insert {
		result, err = fence.tx.ExecContext(ctx, `INSERT INTO project_records
			(project_id, principal_id, role, record_type, record_key, payload)
			VALUES (?, ?, ?, ?, ?, ?)`,
			attempt.Caller.ProjectId, attempt.Caller.PrincipalId, string(attempt.Caller.Role), standaloneRevisionRecord, recordKey, payload)
	} else {
		result, err = fence.tx.ExecContext(ctx, `UPDATE project_records SET payload=?
			WHERE project_id=? AND principal_id=? AND role=? AND record_type=? AND record_key=?`,
			payload, attempt.Caller.ProjectId, attempt.Caller.PrincipalId, string(attempt.Caller.Role), standaloneRevisionRecord, recordKey)
	}
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed != 1 {
		return fmt.Errorf("standalone revision compare-and-swap failed for %q", current)
	}
	return ctx.Err()
}

func loadStandaloneEnvelopes(ctx context.Context, tx *sql.Tx, attempt api.AgentAttempt, design string) ([]standaloneRevisionEnvelope, error) {
	return readStandaloneHistory(ctx, tx, attempt.Caller, attempt.ProfileId, design)
}

// ReadWorkspaceDesign is a separate, read-only engineer operation. The
// author and profile come from the broker's enrollment, never the tab.
func (s *PolicyStore) ReadWorkspaceDesign(ctx context.Context, engineer, author api.AuthenticatedCaller, profile, design string) (standalone.DesignSnapshot, error) {
	var none standalone.DesignSnapshot
	if s == nil || !validCaller(engineer) || engineer.Role != api.CallerRoleEngineer || !validCaller(author) || author.Role != api.CallerRoleAgent || author.ProjectId != engineer.ProjectId || profile != "installed-codex" || !canonicalPolicyValue(design) {
		return none, ErrStandaloneStale
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.db == nil || s.head != nil {
		return none, ErrStandaloneStale
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return none, err
	}
	defer tx.Rollback()
	if s.workspacePolicies != nil && (len(s.workspacePolicies) == 0 || author != s.workspacePolicies[0].Caller || !workspacePermitted(ctx, tx, s.workspacePolicies)) {
		return none, ErrStandaloneStale
	}
	records, err := readStandaloneHistory(ctx, tx, author, profile, design)
	if err != nil {
		return none, err
	}
	if len(records) == 0 {
		return none, ErrStandaloneStale
	}
	rows := make([]StandaloneRevision, len(records))
	for i, r := range records {
		rows[i] = r.Revision
	}
	current, err := currentStandaloneFinal(ctx, tx, author, profile, design)
	if err != nil {
		return none, err
	}
	if current.Key != "" && current.Reviewer != engineer {
		return none, ErrStandaloneStale
	}
	policy, err := readWorkspacePolicy(ctx, tx, engineer.ProjectId)
	if err != nil {
		return none, err
	}
	if policy.Revision == "" || !standalone.ValidSelection(policy.Selection) {
		return none, ErrStandaloneStale
	}
	if err := tx.Commit(); err != nil {
		return none, err
	}
	settings := api.ApprovalSettings{PolicyRevision: policy.Revision, Selection: policy.Selection, AvailablePoints: standalone.WorkspacePoints()}
	return standalone.DesignSnapshot{History: rows, Current: current, Settings: settings}, nil
}

func readStandaloneHistory(ctx context.Context, tx *sql.Tx, author api.AuthenticatedCaller, profile, design string) ([]standaloneRevisionEnvelope, error) {
	prefix := standaloneRecordPrefix(profile, design)
	rows, err := tx.QueryContext(ctx, `SELECT record_key, payload FROM project_records
		WHERE project_id=? AND principal_id=? AND role=? AND record_type=?
		AND substr(record_key, 1, length(?))=? ORDER BY rowid ASC`,
		author.ProjectId, author.PrincipalId, string(author.Role), standaloneRevisionRecord, prefix, prefix)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records := make([]standaloneRevisionEnvelope, 0)
	for rows.Next() {
		var key string
		var payload []byte
		if err := rows.Scan(&key, &payload); err != nil {
			return nil, err
		}
		record, err := decode[standaloneRevisionEnvelope](payload)
		if err != nil {
			return nil, fmt.Errorf("decode standalone revision: %w", err)
		}
		if record.Design != design || record.Profile != profile ||
			key != standaloneRecordKey(record.Profile, record.Design, record.Revision.ID) {
			return nil, errors.New("stored standalone revision is outside its project, profile, or design scope")
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := validateStandaloneHistory(records); err != nil {
		return nil, err
	}
	if err := checkStandaloneDecisions(ctx, tx, author.ProjectId, records); err != nil {
		return nil, err
	}
	return records, nil
}

func standaloneRecordPrefix(profile, design string) string {
	return profile + ":" + design + ":"
}

func standaloneRecordKey(profile, design, id string) string {
	return standaloneRecordPrefix(profile, design) + id
}

func validateStandaloneHistory(records []standaloneRevisionEnvelope) error {
	if len(records) == 0 {
		return nil
	}
	first := records[0]
	approved := make([]string, 0, len(standaloneStageOrder))
	prior := ""
	seen := make(map[string]struct{}, len(records))
	for _, record := range records {
		revision := record.Revision
		if record.Design != first.Design || record.Profile != first.Profile ||
			!sameStandaloneInterview(record.Interview, first.Interview) {
			return errors.New("stored standalone history changed its immutable scope or interview")
		}
		if err := validateStandaloneRevision(revision); err != nil {
			return err
		}
		if _, duplicate := seen[revision.ID]; duplicate {
			return errors.New("stored standalone history contains a duplicate revision")
		}
		seen[revision.ID] = struct{}{}
		if revision.Parent != prior {
			return errors.New("stored standalone history has a broken parent chain")
		}
		if (first.Revision.PolicyRevision == "") != (revision.PolicyRevision == "") || !standaloneStageMatches(revision, len(approved)) ||
			!slices.Equal(revision.Inputs, approved) {
			return errors.New("stored standalone history does not follow approved stage order")
		}
		if err := validateStandaloneStoredStatus(revision); err != nil {
			return err
		}
		if revision.Status == "approved" {
			approved = append(approved, revision.ID)
		}
		prior = revision.ID
	}
	return nil
}
