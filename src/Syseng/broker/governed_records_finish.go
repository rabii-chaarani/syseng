package broker

import (
	"context"
	"errors"
)

func finishGovernedServiceResults(ctx context.Context, first governedServiceEvent, results governedServiceResults) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	results = markPrematureGovernedServiceStop(first, results)
	if errors.Is(results.records, context.Canceled) {
		results.records = nil
	}
	if errors.Is(results.planning, context.Canceled) {
		results.planning = nil
	}
	if (results.records != nil || results.planning != nil) && errors.Is(results.operation, context.Canceled) {
		results.operation = nil
	}
	return errors.Join(results.records, results.planning, results.operation)
}
