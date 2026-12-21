package broker

import (
	"context"
	"errors"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/planning"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// PlanningHostConfig is supplied by the protected launcher. Neither revision
// evidence nor rule resolution is accepted from MCP or command arguments.
type PlanningHostConfig struct {
	Profile       string
	Policies      []records.CurrentAttemptPolicyConfig
	ToolAvailable func(context.Context, string) (bool, error)
	Revision      planning.RevisionReader
	Rules         planning.RuleReader
}

type PlanningHost struct {
	owner    *gateway.OperationGateway
	endpoint CatalogEndpoint
}

// WithPlanningHost binds both authenticated routes and recovery to the same
// exclusive owner, live policy service, and SQLite records lane.
func WithPlanningHost(ctx context.Context, path string, config PlanningHostConfig, serve func(context.Context, *PlanningHost) error) error {
	if ctx == nil || serve == nil || !bc.PlanningAdmissionEnabled() || strings.TrimSpace(path) == "" || strings.TrimSpace(config.Profile) == "" || config.ToolAvailable == nil || config.Revision == nil || config.Rules == nil {
		return errors.New("planning host requires enabled protected profile and providers")
	}
	return runPlanningStore(ctx, path, config.Policies, func(ctx context.Context, g *gateway.OperationGateway, store *records.PolicyStore) error {
		g.PlanningRevision = config.Revision
		g.PlanningRules = config.Rules
		g.ToolAvailable = config.ToolAvailable
		g.BindAgentCall = gateway.BindCatalogCall
		endpoint := CatalogEndpoint{Enabled: true, Profile: config.Profile, Records: g.Records, Policy: store, ToolAvailable: g.ToolAvailable}
		return serve(ctx, &PlanningHost{owner: g, endpoint: endpoint})
	})
}

func runPlanningStore(ctx context.Context, path string, policies []records.CurrentAttemptPolicyConfig, operation func(context.Context, *gateway.OperationGateway, *records.PolicyStore) error) error {
	var store *records.PolicyStore
	start := func(ctx context.Context, path string, port bc.ProjectRecordsPort) (<-chan struct{}, <-chan error) {
		ready := make(chan struct{})
		done := make(chan error, 1)
		go func() {
			var err error
			store, err = records.OpenPolicyStore(ctx, path)
			if err == nil {
				defer store.Close()
				err = store.InitializeCurrentPolicies(ctx, policies)
			}
			if err == nil {
				err = store.RunWithReadiness(ctx, port, ready)
			}
			done <- err
		}()
		return ready, done
	}
	return runGovernedWithRecords(ctx, path, start, func(ctx context.Context, g *gateway.OperationGateway) error {
		g.PlanningInputs = store
		return operation(ctx, g, store)
	})
}

func (h *PlanningHost) Engineer(ctx context.Context, port api.EngineerWorkflowPort, caller api.AuthenticatedCaller, received <-chan api.PlanningReply) error {
	return DispatchEngineerPlanning(ctx, port, caller, h.owner, received)
}

func (h *PlanningHost) Agent(ctx context.Context, host api.HostObservationPort, call api.AgentDispatch, publish func(context.Context, api.WorkflowReply) error, received <-chan api.PlanningReply) error {
	return h.endpoint.DispatchPlanning(ctx, host, call, h.owner, publish, received)
}

// Receipt handles independently retained caller observations after restart.
func (h *PlanningHost) Receipt(ctx context.Context, caller api.AuthenticatedCaller, observed api.PlanningReply) error {
	return h.owner.ReconcilePlanningReceipt(ctx, caller, observed)
}
