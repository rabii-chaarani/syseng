package broker

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func validateNativeSourceAttempt(invocationID string, attempt contracts.AgentAttempt) error {
	if strings.TrimSpace(invocationID) == "" || !utf8.ValidString(invocationID) {
		return errors.New("native source provider requires an invocation")
	}
	if attempt.Caller.Role != contracts.CallerRoleAgent || strings.TrimSpace(attempt.Caller.PrincipalId) == "" ||
		strings.TrimSpace(attempt.Caller.ProjectId) == "" || attempt.Operation != observationwire.SourceGenerationOperation ||
		attempt.RequestFingerprint == nil || strings.TrimSpace(*attempt.RequestFingerprint) == "" {
		return errors.New("native source provider requires an admitted source-generation attempt")
	}
	return nil
}
