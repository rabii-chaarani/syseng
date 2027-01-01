package projectRecords

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const intakeRecord = "workspace-examination"

type examinationIntake struct {
	Engineer api.AuthenticatedCaller
	Snapshot string
	Request  api.ExaminationIntake
	Gaps     []string
}

// The agent operation has no intake parameter. Allow only one immutable
// request for a given authenticated agent, project, revision and exact scope.
func intakeID(agent api.AuthenticatedCaller, pin, scope string) string {
	key, _ := json.Marshal([]string{agent.ProjectId, agent.PrincipalId, pin, scope})
	return fmt.Sprintf("%x", sha256.Sum256(key))
}

func loadIntake(ctx context.Context, tx *sql.Tx, agent api.AuthenticatedCaller, id string) (*examinationIntake, error) {
	return readRecord[examinationIntake](ctx, tx, agent.ProjectId, agent.PrincipalId, string(agent.Role), intakeRecord, id)
}

func (s *PolicyStore) WorkspaceExamination(ctx context.Context, who, agent api.AuthenticatedCaller, pin, id string, q *api.StartExamination) (api.WorkspaceStatus, error) {
	var none api.WorkspaceStatus
	if s == nil || !validCaller(who) || who.Role != api.CallerRoleEngineer || !validCurrentPolicyCaller(agent) || agent.ProjectId != who.ProjectId || !canonicalPolicyValue(pin) {
		return none, errExamination
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.db == nil || s.head != nil {
		return none, errExamination
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return none, err
	}
	defer tx.Rollback()
	if q != nil {
		id = intakeID(agent, pin, q.Scope)
		if err := createIntake(ctx, tx, agent, who, pin, id, *q); err != nil {
			return none, err
		}
	}
	status, err := readIntake(ctx, tx, agent, who, pin, id, q)
	if err != nil {
		return none, err
	}
	return status, tx.Commit()
}

func readIntake(ctx context.Context, tx *sql.Tx, agent, who api.AuthenticatedCaller, pin, id string, q *api.StartExamination) (api.WorkspaceStatus, error) {
	var none api.WorkspaceStatus
	r, err := loadIntake(ctx, tx, agent, id)
	if err != nil {
		return none, err
	}
	if r == nil || r.Engineer != who || r.Snapshot != pin || r.Request.Id != id || intakeID(agent, pin, r.Request.Scope) != id {
		return none, errExamination
	}
	if q != nil && (q.Scope != r.Request.Scope || !slices.Equal(q.Intent, r.Request.Intent)) {
		return none, errExamination
	}
	return r.status(ctx, tx, agent)
}

func createIntake(ctx context.Context, tx *sql.Tx, agent, who api.AuthenticatedCaller, pin, id string, q api.StartExamination) error {
	if q.Repository.SnapshotKey != pin || !canonicalPolicyValue(q.Scope) {
		return errExamination
	}
	r := examinationIntake{Engineer: who, Snapshot: pin, Request: api.ExaminationIntake{Id: id, Scope: q.Scope, Intent: q.Intent}}
	raw, err := encode(r)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO project_records(project_id,principal_id,role,record_type,record_key,payload)
 VALUES(?,?,?,?,?,?) ON CONFLICT(project_id,principal_id,role,record_type,record_key) DO NOTHING`, agent.ProjectId, agent.PrincipalId, agent.Role, intakeRecord, id, raw)
	return err
}
