package broker

import "errors"

type governedServiceResults struct {
	operation error
	records   error
	planning  error
}

func collectGovernedServiceResults(first governedServiceEvent, operationDone, recordsDone, planningDone <-chan error) governedServiceResults {
	results := governedServiceResults{}
	switch first.kind {
	case governedOperationDone:
		results.operation, results.records, results.planning = first.err, <-recordsDone, <-planningDone
	case governedRecordsStopped:
		results.records, results.operation, results.planning = first.err, <-operationDone, <-planningDone
	case governedPlanningStopped:
		results.planning, results.operation, results.records = first.err, <-operationDone, <-recordsDone
	default:
		results.operation, results.records, results.planning = <-operationDone, <-recordsDone, <-planningDone
	}
	return results
}

func markPrematureGovernedServiceStop(first governedServiceEvent, results governedServiceResults) governedServiceResults {
	if first.kind == governedRecordsStopped && results.records == nil {
		results.records = errors.New("project records stopped before the operation completed")
	}
	if first.kind == governedPlanningStopped && results.planning == nil {
		results.planning = errors.New("planning owner stopped before the operation completed")
	}
	return results
}
