package artifactgeneration

import (
	"fmt"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func sourceGenerationRequest(dispatch brokercontracts.WorkflowDispatch) (sysengcontracts.GenerateSource, error) {
	var request sysengcontracts.GenerateSource
	switch call := dispatch.Request.(type) {
	case sysengcontracts.GenerateSource:
		request = call
	case *sysengcontracts.GenerateSource:
		if call != nil {
			request = *call
		} else {
			return sysengcontracts.GenerateSource{}, fmt.Errorf("UC05 unexpected workflow request %T", dispatch.Request)
		}
	default:
		return sysengcontracts.GenerateSource{}, fmt.Errorf("UC05 unexpected workflow request %T", dispatch.Request)
	}
	if failure := dispatch.SourceGenerationSelectionReadFailure; failure != nil && failure.ModelEntry != request.Model.ModelEntry {
		return sysengcontracts.GenerateSource{}, fmt.Errorf("UC05 selection read failure does not match the requested model entry")
	}
	return request, nil
}
