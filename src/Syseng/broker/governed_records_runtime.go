package broker

import (
	"context"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	operationgateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	planningowner "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning"
	projectrecords "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
)

func runGovernedRecords(ctx context.Context, sqlitePath string, operation func(context.Context, *operationgateway.OperationGateway) error) error {
	if brokercontracts.PlanningAdmissionEnabled() {
		return runPlanningStore(ctx, sqlitePath, nil, func(ctx context.Context, g *operationgateway.OperationGateway, _ *projectrecords.PolicyStore) error {
			return operation(ctx, g)
		})
	}
	return runGovernedWithRecords(ctx, sqlitePath, startProjectRecords, operation)
}

type startRecords func(context.Context, string, brokercontracts.ProjectRecordsPort) (<-chan struct{}, <-chan error)

func runGovernedWithRecords(ctx context.Context, sqlitePath string, start startRecords, operation func(context.Context, *operationgateway.OperationGateway) error) error {
	var ownsPlanningStore bool
	if brokercontracts.PlanningSaveReceiptsEnabled() {
		release, err := holdPlanningStoreOwner(ctx, sqlitePath)
		if err != nil {
			return err
		}
		defer release()
		ownsPlanningStore = true
	}
	connections := NewConnections()
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	recordsReady, recordsDone := start(runCtx, sqlitePath, connections.SysengBrokerProjectRecordsAccess)
	if err := waitForProjectRecords(ctx, cancel, recordsReady, recordsDone); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		cancel()
		<-recordsDone
		return err
	}
	owner := new(planningowner.Owner)
	planningDone := startPlanningOwner(runCtx, connections.SysengBrokerPlanningWork, owner)
	gateway := &operationgateway.OperationGateway{
		Records:           connections.SysengBrokerGatewayRecords,
		Plans:             connections.SysengBrokerGatewayPlans,
		SolePlanningOwner: ownsPlanningStore,
		PlanningLifetime:  runCtx, PlanningOwner: owner,
	}
	operationDone := startGovernedOperation(runCtx, operation, gateway)
	return waitForGovernedServices(ctx, cancel, operationDone, recordsDone, planningDone)
}

func startProjectRecords(ctx context.Context, sqlitePath string, port brokercontracts.ProjectRecordsPort) (<-chan struct{}, <-chan error) {
	ready, done := make(chan struct{}), make(chan error, 1)
	go func() { done <- projectrecords.RunWithReadiness(ctx, sqlitePath, port, ready) }()
	return ready, done
}

func startPlanningOwner(ctx context.Context, port brokercontracts.WorkflowDispatchPort, owner *planningowner.Owner) chan error {
	done := make(chan error, 1)
	go func() { done <- owner.Run(ctx, port) }()
	return done
}

func startGovernedOperation(ctx context.Context, operation func(context.Context, *operationgateway.OperationGateway) error, gateway *operationgateway.OperationGateway) chan error {
	done := make(chan error, 1)
	go func() { done <- operation(ctx, gateway) }()
	return done
}
