package repositoryAdapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func hasUnrelatedTraceEvidence(call contracts.RepositoryEvidenceCall, observed contracts.RepositoryEvidenceResult) bool {
	return observed.MatchedModel != nil || observed.MatchedFeatureKey != nil || len(observed.Features) != 0 ||
		len(observed.Links) != 0 || observed.Change != nil || observed.Dependencies != nil ||
		len(observed.EditTargets) != 0 || observed.Examination != nil || observed.GoModule != nil || len(observed.Gaps) != 0 ||
		(call.TraceSelection != nil && observed.TraceLinks != nil) || (call.TraceLinks != nil && observed.TraceSelection != nil)
}
