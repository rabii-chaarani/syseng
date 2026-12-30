//go:build !syseng_codebasegraph || !darwin || !arm64

package projectRecords

import bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

const codebaseGraphBuild = false

func checkPilotPolicy(path string, _ DraftRuleAnchor, _ draftRuleEnrollment, _ draftRulePolicy) error {
	if reservedManagedStore(path) {
		return errDraftDenied
	}
	return nil
}

func checkPilotWork(_ string, _ bc.UC01AffectedDraft) error { return nil }
