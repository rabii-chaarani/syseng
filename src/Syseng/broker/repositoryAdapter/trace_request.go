package repositoryAdapter

import (
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

const traceUseCase = "UC09"

func validateTraceRequest(call contracts.RepositoryEvidenceCall) error {
	if call.RelatedModel != nil || len(call.Selection) != 0 {
		return errors.New("UC09 requires only the pinned trace selection")
	}
	if call.Exchange == nil {
		return errors.New("UC09 repository evidence exchange is incomplete")
	}
	if (call.TraceSelection == nil) == (call.TraceLinks == nil) {
		return errors.New("UC09 repository evidence requires exactly one trace operation")
	}
	if call.TraceSelection != nil {
		if call.TraceSelection.EndpointKind != contracts.EndpointKindFunctionEndpoint {
			return errors.New("UC09 repository selection must identify a function endpoint")
		}
		return validateTraceBinding(call.Scope, *call.TraceSelection)
	}

	return validateTraceLinks(call.Scope, call.TraceLinks)
}
