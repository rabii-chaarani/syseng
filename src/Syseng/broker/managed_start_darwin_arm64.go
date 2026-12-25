package broker

import (
	"context"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func (m *managedInstallation) start(ctx context.Context) (func(), error) {
	lifetime, cancel := context.WithCancel(ctx)
	lanes := NewConnections()
	ready, done := make(chan struct{}), make(chan error, 1)
	go func() { done <- m.store.RunWithReadiness(lifetime, lanes.SysengBrokerProjectRecordsAccess, ready) }()
	if err := waitForProjectRecords(lifetime, cancel, ready, done); err != nil {
		cancel()
		return nil, err
	}
	m.gate = &gateway.OperationGateway{Records: lanes.SysengBrokerGatewayRecords, BindAgentCall: managedFingerprint,
		ToolAvailable: func(_ context.Context, tool string) (bool, error) {
			return tool == observationwire.DesignOperation, nil
		}}
	return func() { cancel(); <-done }, nil
}

func managedFingerprint(c api.AgentCall) (string, string, error) {
	call, ok := c.(api.DesignCall)
	if !ok {
		return "", "", errors.New("not a managed interview")
	}
	fp, err := observationwire.NativeDesignFingerprint(call)
	return observationwire.DesignOperation, fp, err
}
