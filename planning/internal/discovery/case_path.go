package discovery

import (
	"strings"
)

func (inputs caseInputs) testPathIssue(record verificationRecord) string {
	path := joinedPath(record.Path)
	if path == "" {
		return "verification case " + record.ID + " has no generated test path"
	}
	if owners := inputs.verification.byPath[path]; len(owners) > 1 {
		return "verification cases " + strings.Join(owners, ", ") + " share one generated test path"
	}
	if !isSHA256(inputs.manifest.Files[path]) {
		return "verification case " + record.ID + " test path is not bound to a generated source hash"
	}
	return ""
}

func verificationOutcome(caseID string, record verificationRecord) string {
	return "Model-backed case " + caseID + " passes through procedure " + record.Procedure +
		" for model element " + record.Model + " and requirements " + strings.Join(record.Requirements, ", ") + "."
}
