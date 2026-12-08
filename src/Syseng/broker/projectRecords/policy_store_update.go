package projectRecords

import (
	"context"
	"database/sql"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// UpdateCurrentPolicy commits a new revision for an already provisioned scope.
func (store *PolicyStore) UpdateCurrentPolicy(ctx context.Context, policy CurrentAttemptPolicyConfig) error {
	if store == nil {
		return errors.New("Project Records policy store is closed")
	}
	if err := validateCurrentAttemptPolicyConfig(policy); err != nil {
		return err
	}
	store.mu.RLock()
	defer store.mu.RUnlock()
	if store.db == nil {
		return errors.New("Project Records policy store is closed")
	}
	if _, authorized := store.authorized[currentPolicyScope(policy.Caller, policy.Operation)]; !authorized {
		return errors.New("current attempt policy update is outside the approved startup scope")
	}
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := writeCurrentAttemptPolicy(ctx, tx, policy); err != nil {
		return err
	}
	return tx.Commit()
}
func writeCurrentAttemptPolicy(ctx context.Context, tx *sql.Tx, config CurrentAttemptPolicyConfig) error {
	policy := brokercontracts.StoredAttemptPolicy{
		ProjectId: config.Caller.ProjectId, Operation: config.Operation, PolicyRevision: config.PolicyRevision,
		Workflow: config.Workflow, Step: config.Step, RequiredTool: config.RequiredTool,
		RequiredStep: config.RequiredStep, StepPermits: config.StepPermits,
	}
	payload, err := encode(policy)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO project_records
		(project_id,principal_id,role,record_type,record_key,payload) VALUES(?,?,?,?,?,?)
		ON CONFLICT (project_id,principal_id,role,record_type,record_key)
		DO UPDATE SET payload=excluded.payload`,
		config.Caller.ProjectId, config.Caller.PrincipalId, string(config.Caller.Role), currentAttemptPolicyRecord, config.Operation, payload)
	if err != nil {
		return err
	}
	return markCurrentPolicyInitialized(ctx, tx, config.Caller, config.Operation)
}
