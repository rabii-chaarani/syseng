package broker

import (
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func validateNativeSourceFingerprint(request contracts.GenerateSource, attempt contracts.AgentAttempt) error {
	fingerprint, err := observationwire.SourceGenerationFingerprint(request)
	if err != nil || fingerprint != *attempt.RequestFingerprint {
		return errors.New("native source provider request differs from its admitted fingerprint")
	}
	return nil
}
