package projectRecords

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
)

// OpenWorkspaceRecords never provisions a schema, activates agent scopes or repairs missing permissions.
func OpenWorkspaceRecords(ctx context.Context, path string, policies []CurrentAttemptPolicyConfig) (*PolicyStore, error) {
	if !filepath.IsAbs(path) || len(policies) == 0 {
		return nil, ErrStandaloneStale
	}
	if _, err := approvedPolicyScopes(policies); err != nil {
		return nil, err
	}
	dsn, err := policySQLiteURL(path)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dsn+"&mode=rw")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	store := &PolicyStore{db: db, workspacePolicies: slices.Clone(policies)}
	if !store.WorkspacePermitted(ctx) {
		return nil, errors.Join(ErrStandaloneStale, store.Close())
	}
	return store, nil
}

func (s *PolicyStore) WorkspacePermitted(ctx context.Context) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.db == nil || len(s.workspacePolicies) == 0 {
		return false
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return false
	}
	defer tx.Rollback()
	return workspacePermitted(ctx, tx, s.workspacePolicies) && tx.Commit() == nil
}

func workspacePermitted(ctx context.Context, tx *sql.Tx, policies []CurrentAttemptPolicyConfig) bool {
	for _, p := range policies {
		if p.Caller != policies[0].Caller || !p.StepPermits || p.RequiredTool != p.Operation || p.Step != p.RequiredStep {
			return false
		}
		initialized, err := currentPolicyInitialized(ctx, tx, p.Caller, p.Operation)
		if err != nil || !initialized {
			return false
		}
		v, err := readCurrentAttemptPolicy(ctx, tx, p.Caller, p.Operation)
		if err != nil || v == nil || v.PolicyRevision != p.PolicyRevision || v.Workflow != p.Workflow || v.Step != p.Step || v.RequiredTool != p.RequiredTool || v.RequiredStep != p.RequiredStep || !v.StepPermits {
			return false
		}
	}
	return true
}
