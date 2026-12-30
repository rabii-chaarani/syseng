package repositoryAdapter

import (
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func validateRepositoryOperation(call contracts.RepositoryEvidenceCall) error {
	if call.Uc12 != nil {
		return validateImpactRequest(call)
	}
	if call.UseCaseId == goModuleUseCase || call.GoPackageDirectory != nil {
		return validateGoModuleRequest(call)
	}
	if call.UseCaseId == traceUseCase {
		return validateTraceRequest(call)
	}
	if call.TraceSelection != nil || call.TraceLinks != nil {
		return errors.New("trace evidence requires UC09")
	}
	if call.UseCaseId == investigationUseCase && !validFeatureBinding(call) {
		return errors.New("incomplete investigation binding")
	}
	return nil
}
