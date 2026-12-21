package broker

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
)

func runPlanningStore(ctx context.Context, path string, policies []records.CurrentAttemptPolicyConfig, operation func(context.Context, *gateway.OperationGateway, *records.PolicyStore) error) error {
	var store *records.PolicyStore
	start := func(ctx context.Context, path string, port bc.ProjectRecordsPort) (<-chan struct{}, <-chan error) {
		ready := make(chan struct{})
		done := make(chan error, 1)
		go func() {
			var err error
			store, err = records.OpenPolicyStore(ctx, path)
			if err == nil {
				defer store.Close()
				err = store.InitializeCurrentPolicies(ctx, policies)
			}
			if err == nil {
				err = store.RunWithReadiness(ctx, port, ready)
			}
			done <- err
		}()
		return ready, done
	}
	return runGovernedWithRecords(ctx, path, start, func(ctx context.Context, g *gateway.OperationGateway) error {
		g.PlanningInputs = store
		return operation(ctx, g, store)
	})
}
