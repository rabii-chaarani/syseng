package artifactgeneration

import (
	"fmt"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func sourceGenerationRequest(dispatch brokercontracts.WorkflowDispatch) (sysengcontracts.GenerateSource, error) {
	switch request := dispatch.Request.(type) {
	case sysengcontracts.GenerateSource:
		return request, nil
	case *sysengcontracts.GenerateSource:
		if request != nil {
			return *request, nil
		}
	}
	return sysengcontracts.GenerateSource{}, fmt.Errorf("UC05 unexpected workflow request %T", dispatch.Request)
}
