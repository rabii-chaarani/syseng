package main

// OpenSysML remains authoritative for ordering; local checks verify that its result is complete.
// Calculation values are JSON strings in the native report, so no task order is inferred here.
// Both calculations must be present before the compiler output is trusted.
// A malformed or incomplete schedule fails before the output plan is written.
// orderPlan validates the compiler's JSON calculations against the task graph.
func orderPlan(sysml string, files []string, tasks map[string]*taskRecord) ([]string, [][]string, error) {
	source, err := nativePlanSource(tasks)
	if err != nil {
		return nil, nil, err
	}
	checks, err := evaluatePlan(sysml, files, source)
	if err != nil {
		return nil, nil, err
	}
	linear, err := decodeCalculation(checks[0], "ordered task list")
	if err != nil {
		return nil, nil, err
	}
	tokens, err := decodeCalculation(checks[1], "parallel task batches")
	if err != nil {
		return nil, nil, err
	}
	batches, err := validateOpenSysMLOrder(tasks, linear, tokens)
	return linear, batches, err
}
