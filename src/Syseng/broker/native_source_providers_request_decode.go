package broker

import (
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func nativeGenerateSourceRequest(call contracts.AgentCall) (contracts.GenerateSource, error) {
	switch request := call.(type) {
	case contracts.GenerateSource:
		return request, nil
	case *contracts.GenerateSource:
		if request != nil {
			return *request, nil
		}
	}
	return contracts.GenerateSource{}, errors.New("native source provider requires a typed GenerateSource request")
}
