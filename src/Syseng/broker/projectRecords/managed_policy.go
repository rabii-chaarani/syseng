//go:build darwin && arm64

package projectRecords

import (
	"context"
)

func managedPolicy(s installation) CurrentAttemptPolicyConfig {
	return CurrentAttemptPolicyConfig{Caller: s.Caller, Operation: "syseng_design", Workflow: "NativeDesign",
		PolicyRevision: s.State.PolicyRevision, Step: "Design", RequiredStep: "Design", RequiredTool: "syseng_design", StepPermits: true}
}

// Reopening the deployment must never seed a missing, revoked or rolled
// back policy. The actual revision is checked again inside the fence.
func OpenManagedPolicyStore(ctx context.Context, s installation) (*PolicyStore, error) {
	if err := managedFiles(s, false); err != nil {
		return nil, err
	}
	return openPolicyRows(ctx, s)
}

func openPolicyRows(ctx context.Context, s installation) (*PolicyStore, error) {
	policy := managedPolicy(s)
	scopes, err := approvedPolicyScopes([]CurrentAttemptPolicyConfig{policy})
	if err != nil {
		return nil, err
	}
	db, err := openProtectedFile(ctx, s.Records)
	if err != nil {
		return nil, err
	}
	current, err := readCurrentAttemptPolicy(ctx, db, s.Caller, policy.Operation)
	if err != nil || current == nil || current.PolicyRevision != policy.PolicyRevision {
		db.Close()
		return nil, errFirstState
	}
	return &PolicyStore{db: db, authorized: scopes, live: true}, nil
}
