package repositoryAdapter

import (
	"errors"
	"path"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func validateGoModuleBinding(call contracts.RepositoryEvidenceCall) error {
	exchange := call.Exchange
	if exchange == nil || strings.TrimSpace(exchange.InvocationId) == "" || strings.TrimSpace(exchange.RequestId) == "" {
		return errors.New("UC05 Go module exchange is incomplete")
	}
	related := call.RelatedModel
	if related == nil || related.Scope != call.Scope {
		return errors.New("UC05 Go module scope differs from the bound model selection")
	}
	if _, err := validateGitRelativePath(related.ModelEntry); err != nil || !strings.EqualFold(path.Ext(related.ModelEntry), ".sysml") {
		return errors.New("UC05 bound model entry is not a canonical SysML source path")
	}
	return nil
}

func repositoryProviderCall(call contracts.RepositoryEvidenceCall) contracts.RepositoryEvidenceCall {
	if call.UseCaseId == goModuleUseCase {
		exchange, model, directory := *call.Exchange, *call.RelatedModel, *call.GoPackageDirectory
		call.Exchange, call.RelatedModel, call.GoPackageDirectory = &exchange, &model, &directory
	}
	return call
}
