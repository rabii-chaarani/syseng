package broker

import (
	"context"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
)

func runManagedInterview(ctx context.Context, dispatch brokercontracts.WorkflowDispatch, admitted *gateway.SourcePublication, managed *gateway.ManagedFirstUse) (*brokercontracts.StagedWorkflowResult, string, error) {
	connections := NewConnections()
	owner := connections.SysengBrokerDesignControlWork
	gatewayPort := connections.SysengBrokerGatewayDesign
	failed := make(chan error, 1)
	settled := make(chan string, 1)
	go receiveOpeningDesign(ctx, owner, failed, admitted, managed, settled)
	select {
	case <-ctx.Done():
		return nil, "", ctx.Err()
	case gatewayPort.Dispatch <- dispatch:
	}
	select {
	case <-ctx.Done():
		return nil, "", ctx.Err()
	case err := <-failed:
		return nil, "", err
	case staged := <-gatewayPort.Staged:
		return staged, <-settled, nil
	}
}
