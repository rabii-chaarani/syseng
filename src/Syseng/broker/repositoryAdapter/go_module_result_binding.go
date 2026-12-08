package repositoryAdapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func goModuleBindingMatches(call contracts.RepositoryEvidenceCall, observed contracts.RepositoryEvidenceResult) bool {
	if observed.MatchedModel != nil && *observed.MatchedModel != *call.RelatedModel {
		return false
	}
	return !hasModuleGraphFields(observed) && !hasOtherModuleEvidence(observed)
}

func hasOtherModuleEvidence(observed contracts.RepositoryEvidenceResult) bool {
	return len(observed.Gaps) != 0 || observed.MatchedFeatureKey != nil || observed.Examination != nil ||
		observed.TraceSelection != nil || observed.TraceLinks != nil
}
