package projectRecords

import (
	"context"
	"database/sql"
	"errors"
	"reflect"

	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const standaloneFinal = "standalone-final"

func currentStandaloneFinal(ctx context.Context, tx *sql.Tx, a api.AgentAttempt, id string) (st.Checkpoint, error) {
	var data []byte
	err := tx.QueryRowContext(ctx, `SELECT payload FROM project_records WHERE project_id=? AND principal_id=? AND role=? AND record_type=? AND record_key=?`, a.Caller.ProjectId, a.Caller.PrincipalId, string(a.Caller.Role), standaloneFinal, standaloneRecordKey(a.ProfileId, id, "current")).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return st.Checkpoint{}, nil
	}
	if err != nil {
		return st.Checkpoint{}, err
	}
	return decode[st.Checkpoint](data)
}

// The status path can only read the current checkpoint inside the caller's fence.
func (s *PolicyStore) StandaloneFinalStatus(ctx context.Context, a api.AgentAttempt, id string) (st.Checkpoint, error) {
	f, release, err := currentStandaloneFence(ctx, s, a, id)
	if err != nil {
		return st.Checkpoint{}, err
	}
	defer release()
	return currentStandaloneFinal(ctx, f.tx, a, id)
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
	if head.Stage != standaloneStageOrder[len(standaloneStageOrder)-2] || head.Status != "approved" || next.Assembly != head.Fingerprint || next.Key == "" || next.Key == "current" || next.Key == previous.Key || next.Parent != previous.Key || next.Qualification == "" || next.Reviewer.Role != api.CallerRoleEngineer || next.Reviewer.ProjectId != a.Caller.ProjectId || !validCaller(next.Reviewer) {
		return errDraftDenied
	}
	current, err := currentStandaloneFinal(ctx, f.tx, a, id)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(current, previous) {
		return ErrStandaloneStale
	}
	if current.Key != "" && (current.Reviewer != next.Reviewer || current.Assembly != next.Assembly) {
		return ErrStandaloneStale
	}
	switch next.Phase {
	case "agreed", "declined":
		if current.Phase == "complete" || next.Attempt != "" || len(next.Presentation) != 0 {
			return errDraftDenied
		}
	case "running":
		if current.Phase != "agreed" || next.Attempt == "" || next.Qualification != current.Qualification {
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
