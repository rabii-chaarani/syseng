package main

// verificationRecord keeps the input verification task and attaches its scaffold cases.
func verificationRecord(base *taskRecord, caseIDs []string, cases map[string]caseRecord) (*taskRecord, error) {
	verification := cloneTask(base)
	if err := setTaskField(verification, "phase", "verification"); err != nil {
		return nil, err
	}
	if err := setTaskField(verification, "verificationTests", caseRecords(caseIDs, cases)); err != nil {
		return nil, err
	}
	return verification, nil
}
