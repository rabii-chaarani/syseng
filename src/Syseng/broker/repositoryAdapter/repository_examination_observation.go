package repositoryAdapter

import (
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func scopedRepositoryExamination(call contracts.RepositoryEvidenceCall, observed contracts.RepositoryEvidenceResult) contracts.RepositoryEvidenceResult {
	if observed.Examination != nil && observed.Examination.SnapshotId != call.Scope.SnapshotId {
		observed.Examination = nil
		observed.Gaps = append(append(modelvalue.List[string](nil), observed.Gaps...), "repository examination snapshot does not match the request")
	}
	return observed
}
