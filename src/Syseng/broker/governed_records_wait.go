package broker

import "context"

type governedServiceEventKind uint8

const (
	governedOperationDone governedServiceEventKind = iota
	governedRecordsStopped
	governedPlanningStopped
	governedCallerStopped
)

type governedServiceEvent struct {
	kind governedServiceEventKind
	err  error
}

func waitForGovernedServices(ctx context.Context, cancel context.CancelFunc, operationDone, recordsDone, planningDone <-chan error) error {
	first := nextGovernedServiceEvent(ctx, operationDone, recordsDone, planningDone)
	cancel()
	results := collectGovernedServiceResults(first, operationDone, recordsDone, planningDone)
	return finishGovernedServiceResults(ctx, first, results)
}

func nextGovernedServiceEvent(ctx context.Context, operationDone, recordsDone, planningDone <-chan error) governedServiceEvent {
	select {
	case err := <-operationDone:
		return governedServiceEvent{kind: governedOperationDone, err: err}
	case err := <-recordsDone:
		return governedServiceEvent{kind: governedRecordsStopped, err: err}
	case err := <-planningDone:
		return governedServiceEvent{kind: governedPlanningStopped, err: err}
	case <-ctx.Done():
		return governedServiceEvent{kind: governedCallerStopped, err: ctx.Err()}
	}
}
