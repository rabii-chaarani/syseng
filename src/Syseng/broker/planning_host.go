package broker

import (
	"context"
	"errors"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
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
	Evidence      *modeladapter.PlanningEvidenceProjection `json:"-"`
}

type PlanningHost struct {
	owner    *gateway.OperationGateway
	endpoint CatalogEndpoint
}

// WithPlanningHost binds both authenticated routes and recovery to the same
// exclusive owner, live policy service, and SQLite records lane.
func WithPlanningHost(ctx context.Context, path string, config PlanningHostConfig, serve func(context.Context, *PlanningHost) error) error {
	if ctx == nil || serve == nil || !bc.PlanningAdmissionEnabled() || strings.TrimSpace(path) == "" || strings.TrimSpace(config.Profile) == "" || config.ToolAvailable == nil {
		return errors.New("planning host requires enabled protected profile and providers")
	}
	revision, rules, err := planningHostInputReaders(config)
	if err != nil {
		return err
	}
	return runPlanningStore(ctx, path, config.Policies, func(ctx context.Context, g *gateway.OperationGateway, store *records.PolicyStore) error {
		g.PlanningRevision = revision
		g.PlanningRules = rules
		g.ToolAvailable = config.ToolAvailable
		g.BindAgentCall = gateway.BindCatalogCall
		endpoint := CatalogEndpoint{Enabled: true, Profile: config.Profile, Records: g.Records, Policy: store, ToolAvailable: g.ToolAvailable}
		return serve(ctx, &PlanningHost{owner: g, endpoint: endpoint})
	})
}

func planningHostInputReaders(config PlanningHostConfig) (planning.RevisionReader, planning.RuleReader, error) {
	if config.Evidence != nil {
		if config.Revision != nil || config.Rules != nil {
			return nil, nil, errors.New("planning host cannot mix protected evidence and callback readers")
		}
		for _, policy := range config.Policies {
			if policy.Caller.ProjectId != config.Evidence.Scope.ProjectId {
				return nil, nil, errors.New("planning host policy scope does not match protected model evidence")
			}
		}
		return (modeladapter.Adapter{Scope: config.Evidence.Scope}).PlanningReaders(*config.Evidence)
	}
	if config.Revision == nil || config.Rules == nil {
		return nil, nil, errors.New("planning host requires both revision and rule readers")
	}
	return config.Revision, config.Rules, nil
}
