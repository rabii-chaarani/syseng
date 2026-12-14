package discovery

import (
	"strings"
)

func (inputs caseInputs) checkCaseEvidence(record verificationRecord, owner string, issues obligationIssues) string {
	prefix := "verification case " + record.ID
	if owner == "" {
		issues[prefix+" has no model owner"] = true
	}
	issues.add(inputs.testPathIssue(record))
	if record.noteAcceptanceGaps(issues) {
		return verificationOutcome(record.ID, record)
	}
	return ""
}

func (record verificationRecord) noteAcceptanceGaps(issues obligationIssues) bool {
	required := []struct {
		missing bool
		name    string
	}{
		{strings.TrimSpace(record.Model) == "", "model element"},
		{strings.TrimSpace(record.Procedure) == "", "modeled procedure"},
		{len(record.Requirements) == 0 || containsBlank(record.Requirements), "linked requirements"},
	}
	complete := true
	for _, evidence := range required {
		if evidence.missing {
			issues["verification case "+record.ID+" has no "+evidence.name] = true
			complete = false
		}
	}
	return complete
}
