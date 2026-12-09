//go:build darwin && arm64

package broker

import (
	"context"
	operationgateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	projectrecords "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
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
		return (tool == nativeGoSourceTool || cfg.DesignEnabled && tool == observationwire.DesignOperation) && ctx.Err() == nil && check.Err() == nil, check.Err()
	}
	scope := CodexAttemptSession{Caller: cfg.Caller, ProfileID: cfg.ProfileID, SessionID: cfg.SessionID}
	attempts := &CodexAttemptRoutes{
		lifetime: ctx, scope: scope, owner: owner, slots: make(map[string]*codexAttemptSlot),
		observationPairTimeout: cfg.InvocationTimeout,
	}
	routes := nativeGoSourceRoutes{attempts: attempts, providers: providers, policy: policy, timeout: cfg.InvocationTimeout}
	socketsDone := make(chan error, 1)
	go func() { socketsDone <- serveNativeGoSourceSockets(ctx, cfg, routes, ready) }()
	return settleNativeGoServices(cancel, socketsDone, recordsDone)
}
