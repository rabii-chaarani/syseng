package designcontrol

import brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func hasWorkingReviewDraft(design *brokercontracts.UC01ReviewLedger, stage string) bool {
	if design == nil {
		return false
	}
	matches := 0
	for _, draft := range design.Working {
		if draft.Revision.StageName == stage {
			matches++
		}
	}
	return matches == 1
}
