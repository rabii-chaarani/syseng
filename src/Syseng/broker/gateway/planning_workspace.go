package gateway

import (
	"context"
	"crypto/rand"
	"errors"
	"os"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

var errWorkspacePlan = errors.New("current, delivered UC02 plan required")

// WorkspaceSavedPlan checks publication and re-evaluates the original pin
// against the live planning rules without allocating or saving another plan.
func (g *OperationGateway) WorkspaceSavedPlan(ctx context.Context, caller api.AuthenticatedCaller, id string, start api.StartPlanning) (*bc.ImplementationPlan, error) {
	if err := validatePlanningContinuation(ctx, g, caller, api.ContinuePlanning{RequestId: id}); err != nil {
		return nil, err
	}
	if os.Getenv("SYSENG_ENABLE_WORKSPACE") != "1" || !bc.PlanningAdmissionEnabled() || !g.SolePlanningOwner || caller.Role != api.CallerRoleEngineer {
		return nil, errWorkspacePlan
	}
	if err := g.acquireAdmission(ctx); err != nil {
		return nil, err
	}
	defer g.releaseAdmission()
	proof := bc.PlanningAdmissionProof{Caller: caller, Exchange: bc.EvidenceExchange{InvocationId: rand.Text(), RequestId: "workspace"}, RequestIdentity: id, OwnerIdentity: id}
	snapshot, err := g.deliveredPlan(ctx, proof)
	if err != nil {
		return nil, err
	}
	return g.recheckPlan(ctx, proof, start, snapshot)
}
