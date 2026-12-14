package codexAdapter

import (
	"encoding/json"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func decodeSourceGenerationRequest(tool string, arguments json.RawMessage) (contracts.GenerateSource, error) {
	return observationwire.DecodeSourceGenerationRequest(tool, arguments)
}
