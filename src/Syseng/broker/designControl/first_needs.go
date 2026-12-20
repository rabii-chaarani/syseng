package designcontrol

import (
	"context"

	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
)

// InitializeFirstNeeds starts the private generated occurrence. A fresh
// recovery request gets a new admitted interview and cannot enter creation.
func InitializeFirstNeeds(ctx context.Context, ops first.Operations) (string, error) {
	providers := modelruntime.Providers{}
	bindFirstSelection(providers, ops)
	bindFirstWriter(providers, ops)
	bindFirstReads(providers, ops)
	machine, err := NewInitialScheduleInvocation(nil, providers)
	if err != nil {
		return "", err
	}
	if _, err = machine.Start(ctx); err != nil {
		return "", err
	}
	event := owner.StartFirstNeedsSchedule{Interview: ops.Interview()}
	snapshot, err := machine.SendStartFirstNeedsSchedule(ctx, event)
	if err != nil {
		return "", err
	}
	if snapshot.State == "awaitingSettlement" && snapshot.Slots["preflight"] == nil {
		snapshot, err = machine.SendRecheckFirstNeedsSettlement(ctx, ops.RecoveryRequest())
	}
	return snapshot.State, err
}
