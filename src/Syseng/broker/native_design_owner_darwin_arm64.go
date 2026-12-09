package broker

import (
	"context"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func dispatchOpeningDesign(ctx context.Context, dispatch brokercontracts.WorkflowDispatch) (*brokercontracts.StagedWorkflowResult, error) {
	connections := NewConnections()
	owner := connections.SysengBrokerDesignControlWork
	gatewayPort := connections.SysengBrokerGatewayDesign
	failed := make(chan error, 1)
	go receiveOpeningDesign(ctx, owner, failed)
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case gatewayPort.Dispatch <- dispatch:
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case err := <-failed:
		return nil, err
	case staged := <-gatewayPort.Staged:
		return staged, nil
	}
}
