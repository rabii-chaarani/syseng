package broker

import (
	"context"
	"errors"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/planning"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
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
