package repositoryAdapter

import (
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

const goModuleUseCase = "UC05"

func validateGoModuleRequest(call contracts.RepositoryEvidenceCall) error {
	if call.UseCaseId != goModuleUseCase || call.GoPackageDirectory == nil {
		return errors.New("Go module evidence requires a UC05 package directory")
	}
	if len(call.Selection) != 0 || call.TraceSelection != nil || call.TraceLinks != nil {
		return errors.New("UC05 Go module request includes unrelated evidence")
	}
	if err := validateGoModuleBinding(call); err != nil {
		return err
	}
	if !canonicalGoModuleDirectory(*call.GoPackageDirectory) {
		return errors.New("UC05 package directory is not canonical within the selected repository")
	}
	return nil
}

func canonicalGoModuleDirectory(directory string) bool {
	if directory == "." {
		return true
	}
	_, err := validateGitRelativePath(directory)
	return err == nil
}
