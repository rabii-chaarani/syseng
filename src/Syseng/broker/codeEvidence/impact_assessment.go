package codeevidence

import (
	"slices"

	codecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
)

const (
	impactCompleteReported = "completeReported"
	impactPartialReported  = "partialReported"
)

type impactAssessment struct {
	trace                    codecontracts.ImpactReport
	unresolvedChangeEvidence []string
	incomplete               bool
}

type impactTerminal struct {
	state      string
	assessment impactAssessment
}

func retainImpactTerminal(trace codecontracts.ImpactReport, unresolvedChangeEvidence []string) impactTerminal {
	assessment := impactAssessment{trace: trace, unresolvedChangeEvidence: slices.Clone(unresolvedChangeEvidence)}
	assessment.incomplete = trace.Incomplete || len(assessment.unresolvedChangeEvidence) > 0
	if assessment.incomplete {
		return impactTerminal{state: impactPartialReported, assessment: assessment}
	}
	return impactTerminal{state: impactCompleteReported, assessment: assessment}
}
