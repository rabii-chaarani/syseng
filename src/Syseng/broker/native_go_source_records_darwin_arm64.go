//go:build darwin && arm64

package broker

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	operationgateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	projectrecords "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func openNativeSourcePolicy(ctx context.Context, cfg NativeGoSourceConfig) (*projectrecords.PolicyStore, error) {
	path, err := nativeSourceRecordsPath(cfg.RecordsPath)
	if err != nil {
		return nil, err
	}
	store, err := projectrecords.OpenPolicyStore(ctx, path)
	if err != nil {
		return nil, err
	}
	if err := store.InitializeCurrentPolicies(ctx, cfg.Policies); err != nil {
		_ = store.Close()
		return nil, err
	}
	return store, nil
}

func runNativeGoSourceServices(parent context.Context, cfg NativeGoSourceConfig, providers nativeGoProviders, policy *projectrecords.PolicyStore, ready func() error) error {
	if cfg.PlanningEnabled {
		return runNativeGoSourcePlanningServices(parent, cfg, providers, policy, ready)
	}
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	connections := NewConnections()
	recordsStarted, recordsDone := make(chan struct{}), make(chan error, 1)
	go func() {
		recordsDone <- policy.RunWithReadiness(ctx, connections.SysengBrokerProjectRecordsAccess, recordsStarted)
	}()
	if err := waitForProjectRecords(ctx, cancel, recordsStarted, recordsDone); err != nil {
		return err
	}
	owner := &operationgateway.OperationGateway{Records: connections.SysengBrokerGatewayRecords, BindAgentCall: bindNativeSourceCall}
	owner.ToolAvailable = func(check context.Context, tool string) (bool, error) {
		return (cfg.Examination != nil && observationwire.IsExamination(tool) && observationwire.NativeExaminationEnabled() || cfg.Examination == nil && tool == nativeGoSourceTool || cfg.DesignEnabled && tool == observationwire.DesignOperation) && ctx.Err() == nil && check.Err() == nil, check.Err()
	}
	scope := CodexAttemptSession{Caller: cfg.Caller, ProfileID: cfg.ProfileID, SessionID: cfg.SessionID}
	attempts := &CodexAttemptRoutes{
		lifetime: ctx, scope: scope, owner: owner, slots: make(map[string]*codexAttemptSlot),
		observationPairTimeout: cfg.InvocationTimeout,
	}
	routes := nativeGoSourceRoutes{attempts: attempts, providers: providers, policy: policy, timeout: cfg.InvocationTimeout, reviewer: cfg.StandaloneReview, qualification: cfg.StandaloneQualification, draftWriter: nativeDraftWriter(cfg, policy)}
	if cfg.Examination != nil {
		dispatch, err := routes.examinationDispatcher(ctx, cfg)
		if err != nil {
			cancel()
			<-recordsDone
			return err
		}
		routes.examine = dispatch
	}
	socketsDone := make(chan error, 1)
	go func() { socketsDone <- serveNativeGoSourceSockets(ctx, cfg, routes, ready) }()
	return settleNativeGoServices(cancel, socketsDone, recordsDone)
}

func runNativeGoSourcePlanningServices(parent context.Context, cfg NativeGoSourceConfig, providers nativeGoProviders, policy *projectrecords.PolicyStore, ready func() error) error {
	if policy == nil {
		return errors.New("native Planning source host requires the live policy store")
	}
	start := func(ctx context.Context, _ string, port brokercontracts.ProjectRecordsPort) (<-chan struct{}, <-chan error) {
		recordsReady, recordsDone := make(chan struct{}), make(chan error, 1)
		go func() {
			recordsDone <- policy.RunWithReadiness(ctx, port, recordsReady)
		}()
		return recordsReady, recordsDone
	}
	return runGovernedWithRecords(parent, cfg.RecordsPath, start, func(ctx context.Context, owner *operationgateway.OperationGateway) error {
		if _, err := bindNativePlanningHost(ctx, cfg, owner, policy); err != nil {
			return err
		}
		scope := CodexAttemptSession{Caller: cfg.Caller, ProfileID: cfg.ProfileID, SessionID: cfg.SessionID}
		attempts := &CodexAttemptRoutes{
			lifetime: ctx, scope: scope, owner: owner, slots: make(map[string]*codexAttemptSlot),
			observationPairTimeout: cfg.InvocationTimeout,
		}
		routes := nativeGoSourceRoutes{attempts: attempts, providers: providers, policy: policy, timeout: cfg.InvocationTimeout, draftWriter: nativeDraftWriter(cfg, policy)}
		return serveNativeGoSourceSockets(ctx, cfg, routes, ready)
	})
}

func bindNativePlanningHost(ctx context.Context, cfg NativeGoSourceConfig, owner *operationgateway.OperationGateway, policy *projectrecords.PolicyStore) (*PlanningHost, error) {
	if ctx == nil || ctx.Err() != nil || !cfg.PlanningEnabled || !brokercontracts.PlanningAdmissionEnabled() ||
		cfg.PlanningEvidence == nil || cfg.BindPlanningHost == nil || policy == nil || owner == nil {
		return nil, errors.New("native Planning source host requires an active protected owner and planning evidence")
	}
	if owner.Records.Selection == nil || owner.Records.Records == nil || owner.Records.Update == nil || owner.Records.Commit == nil ||
		owner.Plans.Dispatch == nil || owner.Plans.Staged == nil || !owner.SolePlanningOwner || owner.PlanningOwner == nil || owner.PlanningLifetime == nil {
		return nil, errors.New("native Planning source host requires the exclusive Records and Plans owner")
	}
	if cfg.Caller.Role != contracts.CallerRoleAgent || cfg.Caller.ProjectId != cfg.PlanningEvidence.Scope.ProjectId {
		return nil, errors.New("native Planning source host evidence does not match the authenticated agent")
	}
	revision, rules, err := (modeladapter.Adapter{Scope: cfg.PlanningEvidence.Scope}).PlanningReaders(*cfg.PlanningEvidence)
	if err != nil {
		return nil, err
	}
	owner.PlanningInputs = policy
	owner.PlanningRevision = revision
	owner.PlanningRules = rules
	owner.BindAgentCall = bindNativeSourcePlanningCall
	toolAvailable := func(check context.Context, tool string) (bool, error) {
		available := tool == nativeGoSourceTool || cfg.DesignEnabled && tool == observationwire.DesignOperation ||
			tool == nativePlanningStartTool || tool == nativePlanningContinueTool
		return available && ctx.Err() == nil && check.Err() == nil, check.Err()
	}
	owner.ToolAvailable = toolAvailable
	host := &PlanningHost{
		owner: owner,
		endpoint: CatalogEndpoint{
			Enabled: true, Profile: cfg.ProfileID, Records: owner.Records, Policy: policy, ToolAvailable: toolAvailable,
		},
	}
	if err := cfg.BindPlanningHost(ctx, host); err != nil {
		return nil, err
	}
	return host, nil
}

func bindNativeSourcePlanningCall(call contracts.AgentCall) (string, string, error) {
	switch call.(type) {
	case contracts.StartPlanning, *contracts.StartPlanning, contracts.ContinuePlanning, *contracts.ContinuePlanning:
		return operationgateway.BindCatalogCall(call)
	default:
		return bindNativeSourceCall(call)
	}
}

func nativeDraftWriter(cfg NativeGoSourceConfig, store *projectrecords.PolicyStore) *projectrecords.DraftWriter {
	if !cfg.DesignEnabled || !observationwire.NativeDraftEnabled() || cfg.DraftRuleAnchor == nil || cfg.Caller.ProjectId != cfg.DraftRuleAnchor.Project {
		return nil
	}
	path, err := nativeSourceRecordsPath(cfg.RecordsPath)
	if err != nil || path != cfg.RecordsPath {
		return nil
	}
	return &projectrecords.DraftWriter{Store: store, Path: path, Anchor: *cfg.DraftRuleAnchor}
}
