package projectRecords

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"reflect"
	"strings"

	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const standaloneFinal = "standalone-final"

func currentStandaloneFinal(ctx context.Context, tx *sql.Tx, author api.AuthenticatedCaller, profile, id string) (st.Checkpoint, error) {
	var data []byte
	err := tx.QueryRowContext(ctx, `SELECT payload FROM project_records WHERE project_id=? AND principal_id=? AND role=? AND record_type=? AND record_key=?`, author.ProjectId, author.PrincipalId, string(author.Role), standaloneFinal, standaloneRecordKey(profile, id, "current")).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return st.Checkpoint{}, nil
	}
	if err != nil {
		return st.Checkpoint{}, err
	}
	checkpoint, err := decode[st.Checkpoint](data)
	if err != nil {
		return st.Checkpoint{}, err
	}
	var archived []byte
	if err := tx.QueryRowContext(ctx, `SELECT payload FROM project_records WHERE project_id=? AND principal_id=? AND role=? AND record_type=? AND record_key=?`, author.ProjectId, author.PrincipalId, string(author.Role), standaloneFinal, standaloneRecordKey(profile, id, checkpoint.Key)).Scan(&archived); err != nil || !bytes.Equal(data, archived) {
		return st.Checkpoint{}, ErrStandaloneStale
	}
	return checkpoint, nil
}

// The status path can only read the current checkpoint inside the caller's fence.
func (s *PolicyStore) StandaloneFinalStatus(ctx context.Context, a api.AgentAttempt, id string) (st.Checkpoint, error) {
	f, release, err := currentStandaloneFence(ctx, s, a, id)
	if err != nil {
		return st.Checkpoint{}, err
	}
	defer release()
	return currentStandaloneFinal(ctx, f.tx, a.Caller, a.ProfileId, id)
}

// Transition compares both the complete reviewed source and the previous
// checkpoint in the writer transaction. Human interaction runs outside it.
func (s *PolicyStore) TransitionStandalone(ctx context.Context, a api.AgentAttempt, id string, rows []st.Revision, previous, next st.Checkpoint) error {
	f, release, err := currentStandaloneFence(ctx, s, a, id)
	if err != nil {
		return err
	}
	defer release()
	records, err := loadStandaloneEnvelopes(ctx, f.tx, a, id)
	if err != nil {
		return err
	}
	if len(rows) == 0 || len(records) != len(rows) {
		return ErrStandaloneStale
	}
	for i, r := range records {
		if !reflect.DeepEqual(r.Revision, rows[i]) {
			return ErrStandaloneStale
		}
	}
	head := rows[len(rows)-1]
	stages := st.StagesFor(rows[0])
	if head.Stage != stages[len(stages)-2] || head.Status != "approved" || next.Assembly != head.Fingerprint || next.Key == "" || next.Key == "current" || next.Key == previous.Key || next.Parent != previous.Key || next.Qualification == "" || next.Reviewer.Role != api.CallerRoleEngineer || next.Reviewer.ProjectId != a.Caller.ProjectId || !validCaller(next.Reviewer) {
		return errDraftDenied
	}
	current, err := currentStandaloneFinal(ctx, f.tx, a.Caller, a.ProfileId, id)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(current, previous) {
		return ErrStandaloneStale
	}
	if current.Key != "" && (current.Reviewer != next.Reviewer || current.Assembly != next.Assembly) {
		return ErrStandaloneStale
	}
	if head.PolicyRevision != "" {
		policy, err := readWorkspacePolicy(ctx, f.tx, a.Caller.ProjectId)
		if err != nil {
			return err
		}
		if !currentFinalPolicy(current, next, policy) {
			return ErrStandaloneStale
		}
	} else if next.PolicyRevision != "" || next.ScenarioOrigin != "" || next.FinalOrigin != "" {
		return errDraftDenied
	}
	switch next.Phase {
	case "agreed", "declined":
		if current.Phase == "complete" || len(next.Outcomes) != 0 || next.Attempt != "" || len(next.Presentation) != 0 {
			return errDraftDenied
		}
	case "running":
		if current.Phase != "agreed" || len(next.Outcomes) != 0 || len(next.Presentation) != 0 || next.Attempt == "" || next.Qualification != current.Qualification {
			return errDraftDenied
		}
	case "presented":
		if current.Phase != "running" || next.Attempt != current.Attempt || next.Qualification != current.Qualification || len(next.Outcomes) == 0 {
			return errDraftDenied
		}
		if _, _, err = validateFinalReviewState(next.Presentation, next.Attempt, false); err != nil {
			return err
		}
	case "complete", "withheld":
		if current.Phase != "presented" || next.Qualification != current.Qualification || next.Attempt != current.Attempt || !reflect.DeepEqual(next.Outcomes, current.Outcomes) {
			return errDraftDenied
		}
		if next.FinalOrigin == api.DecisionRouteAutomatic {
			if next.Phase != "complete" || !bytes.Equal(current.Presentation, next.Presentation) {
				return errDraftDenied
			}
			break
		}
		_, approved, e := validateFinalReviewState(next.Presentation, next.Attempt, true)
		if e != nil || approved != (next.Phase == "complete") {
			return errDraftDenied
		}
	default:
		return errDraftDenied
	}
	data, err := encode(next)
	if err != nil {
		return err
	}
	_, err = f.tx.ExecContext(ctx, `INSERT INTO project_records(project_id,principal_id,role,record_type,record_key,payload) VALUES(?,?,?,?,?,?)`, a.Caller.ProjectId, a.Caller.PrincipalId, string(a.Caller.Role), standaloneFinal, standaloneRecordKey(a.ProfileId, id, next.Key), data)
	if err != nil {
		return err
	}
	_, err = f.tx.ExecContext(ctx, `INSERT INTO project_records(project_id,principal_id,role,record_type,record_key,payload) VALUES(?,?,?,?,?,?) ON CONFLICT(project_id,principal_id,role,record_type,record_key) DO UPDATE SET payload=excluded.payload`, a.Caller.ProjectId, a.Caller.PrincipalId, string(a.Caller.Role), standaloneFinal, standaloneRecordKey(a.ProfileId, id, "current"), data)
	return err
}

func currentFinalPolicy(current, next st.Checkpoint, policy selectionRecord) bool {
	if next.PolicyRevision == "" || next.PolicyRevision != policy.Revision || !st.ValidSelection(policy.Selection) || len(next.Terms) == 0 {
		return false
	}
	origin := func(point string) api.DecisionRoute {
		if st.RequiresReview(policy.Selection, point) {
			return api.DecisionRouteHumanReview
		}
		return api.DecisionRouteAutomatic
	}
	if next.Phase == "agreed" || next.Phase == "declined" {
		return next.ScenarioPolicyRevision == policy.Revision && next.AgreementKey == "" && next.FinalOrigin == "" && next.ScenarioOrigin == origin("Scenario agreement") &&
			(next.Phase != "declined" || next.ScenarioOrigin == api.DecisionRouteHumanReview)
	}
	if next.ScenarioPolicyRevision != current.ScenarioPolicyRevision || next.ScenarioOrigin != current.ScenarioOrigin || !reflect.DeepEqual(next.Terms, current.Terms) ||
		next.ScenarioOrigin != api.DecisionRouteHumanReview && next.ScenarioOrigin != origin("Scenario agreement") {
		return false
	}
	if next.Phase == "running" {
		return next.AgreementKey == current.Key && next.FinalOrigin == ""
	}
	if current.PolicyRevision != next.PolicyRevision || next.AgreementKey == "" || next.AgreementKey != current.AgreementKey || !next.Matches(next.Terms) {
		return false
	}
	if next.Phase == "presented" {
		return next.FinalOrigin == ""
	}
	return next.FinalOrigin == origin("Final validation")
}

// Keep immutable history. Reopen only the affected decision and its dependants.
func retireStandaloneFinal(ctx context.Context, tx *sql.Tx, project string, selection api.ApprovalSelection) error {
	rows, err := tx.QueryContext(ctx, `SELECT rowid,principal_id,role,record_key,payload FROM project_records
		WHERE project_id=? AND record_type=? AND record_key LIKE '%:current'`, project, standaloneFinal)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var principal, role, key string
		var data []byte
		if err := rows.Scan(&id, &principal, &role, &key, &data); err != nil {
			return err
		}
		c, err := decode[st.Checkpoint](data)
		if err != nil {
			return err
		}
		if c.PolicyRevision == "" {
			continue
		}
		if c.ScenarioOrigin == api.DecisionRouteAutomatic && st.RequiresReview(selection, "Scenario agreement") {
			if _, err = tx.ExecContext(ctx, `DELETE FROM project_records WHERE rowid=?`, id); err != nil {
				return err
			}
			continue
		}
		if c.Phase == "presented" || c.Phase == "running" || c.FinalOrigin == api.DecisionRouteAutomatic && st.RequiresReview(selection, "Final validation") {
			agreed := strings.TrimSuffix(key, "current") + c.AgreementKey
			if c.AgreementKey == "" {
				return errDraftDenied
			}
			_, err = tx.ExecContext(ctx, `UPDATE project_records SET payload=(SELECT payload FROM project_records
				WHERE project_id=? AND principal_id=? AND role=? AND record_type=? AND record_key=?) WHERE rowid=?`, project, principal, role, standaloneFinal, agreed, id)
			if err != nil {
				return err
			}
		}
	}
	return rows.Err()
}
