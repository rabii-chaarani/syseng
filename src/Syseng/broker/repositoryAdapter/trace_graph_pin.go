package repositoryAdapter

import (
	"errors"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func traceGraphPin(binding contracts.TraceEvidenceBinding) (string, bool, error) {
	if binding.Graph.Generation != nil {
		if strings.TrimSpace(*binding.Graph.Generation) == "" || (binding.Graph.Unavailable != nil && *binding.Graph.Unavailable) {
			return "", false, errors.New("UC09 trace graph pin is invalid")
		}
		return *binding.Graph.Generation, false, nil
	}
	if binding.Graph.Unavailable != nil && *binding.Graph.Unavailable {
		return "", true, nil
	}
	return "", false, errors.New("UC09 trace graph pin is unavailable")
}
