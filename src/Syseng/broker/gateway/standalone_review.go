package gateway

import (
	"context"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

// StandaloneReviewEffect binds the store transaction to the enrolled source
// scope. Decision authority comes only from the authenticated reviewer child.
func (g *OperationGateway) StandaloneReviewEffect(ctx context.Context, store CurrentSourcePolicy, a api.AgentAttempt, revision string, use func(context.Context) error) error {
	if g == nil || store == nil || !observationwire.StandaloneDesignEnabled() || a.ProfileId != "installed-codex" || a.Operation != "syseng_design" || a.Caller.Role != api.CallerRoleAgent || revision == "" {
		return errNativeDraft
	}
	if err := g.acquireAdmission(ctx); err != nil {
		return err
	}
	defer g.releaseAdmission()
	found, err := store.WithCurrentPolicy(ctx, a, func(f context.Context, p bc.StoredAttemptPolicy) error {
		if p.PolicyRevision != revision || p.ProjectId != a.Caller.ProjectId || p.Operation != a.Operation || p.RequiredTool != a.Operation || p.Workflow != "NativeDesign" || p.RequiredStep != p.Step || !p.StepPermits {
			return errNativeDraft
		}
		return use(f)
	})
	if err != nil {
		return err
	}
	if !found {
		return errNativeDraft
	}
	return nil
}
