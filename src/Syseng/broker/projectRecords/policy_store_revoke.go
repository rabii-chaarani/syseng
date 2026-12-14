package projectRecords

import (
	"context"
	"errors"

	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// RevokeCurrentPolicy removes the current revision for one provisioned scope.
func (store *PolicyStore) RevokeCurrentPolicy(ctx context.Context, caller sysengcontracts.AuthenticatedCaller, operation string) error {
	if store == nil {
		return errors.New("Project Records policy store is closed")
	}
	if !validCurrentPolicyCaller(caller) || !canonicalPolicyValue(operation) {
		return errors.New("current attempt policy revocation is invalid")
	}
	store.mu.RLock()
	defer store.mu.RUnlock()
	if store.db == nil {
		return errors.New("Project Records policy store is closed")
	}
	if _, authorized := store.authorized[currentPolicyScope(caller, operation)]; !authorized {
		return errors.New("current attempt policy revocation is outside the approved startup scope")
	}
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM project_records
		WHERE project_id=? AND principal_id=? AND role=? AND record_type=? AND record_key=?`,
		caller.ProjectId, caller.PrincipalId, string(caller.Role), currentAttemptPolicyRecord, operation); err != nil {
		return err
	}
	return tx.Commit()
}
