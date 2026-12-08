package broker

import "github.com/rabii-chaarani/syseng/src/Syseng/contracts"

func nativeSourceRequest(invocationID string, call contracts.AgentDispatch) (contracts.GenerateSource, error) {
	if err := validateNativeSourceAttempt(invocationID, call.Attempt); err != nil {
		return contracts.GenerateSource{}, err
	}
	request, err := nativeGenerateSourceRequest(call.Request)
	if err != nil {
		return contracts.GenerateSource{}, err
	}
	if err := validateNativeSourceFingerprint(request, call.Attempt); err != nil {
		return contracts.GenerateSource{}, err
	}
	return request, nil
}
