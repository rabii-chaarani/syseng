package broker

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (m *managedInstallation) profile() *gateway.ManagedFirstUse {
	return &gateway.ManagedFirstUse{Authority: m.controller, Journal: m.journal, Records: m.store}
}

func (m *managedInstallation) Read(ctx context.Context, d api.AgentDispatch) (*bc.ProjectRecordsResult, error) {
	live, cancel := context.WithCancel(ctx)
	defer cancel()
	admitted, dispatch, err := m.admit(live, d)
	if err != nil {
		return nil, err
	}
	return m.profile().ReadManagedHead(live, admitted, dispatch)
}

func (m *managedInstallation) Interview(ctx context.Context, d api.AgentDispatch) (string, error) {
	live, cancel := context.WithCancel(ctx)
	defer cancel()
	admitted, dispatch, err := m.admit(live, d)
	if err != nil {
		return "", err
	}
	_, state, err := runManagedInterview(live, dispatch, admitted, m.profile())
	return state, err
}
