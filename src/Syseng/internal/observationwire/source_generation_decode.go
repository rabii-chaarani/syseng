package observationwire

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const SourceGenerationOperation = "syseng_generate_source"

func DecodeSourceGenerationRequest(tool string, arguments json.RawMessage) (contracts.GenerateSource, error) {
	fields, err := ExactJSONFields(arguments, "model", "targetLanguage")
	if err != nil {
		return contracts.GenerateSource{}, fmt.Errorf("decode %s arguments: %w", tool, err)
	}
	if !ValidJSONUnicode(arguments) {
		return contracts.GenerateSource{}, fmt.Errorf("decode %s arguments: malformed Unicode", tool)
	}
	if err := validateSourceGenerationFields(tool, fields); err != nil {
		return contracts.GenerateSource{}, err
	}
	var request contracts.GenerateSource
	if err := json.Unmarshal(arguments, &request); err != nil {
		return contracts.GenerateSource{}, fmt.Errorf("decode %s arguments: %w", tool, err)
	}
	if strings.TrimSpace(request.Model.ModelEntry) == "" || strings.TrimSpace(request.Model.SnapshotKey) == "" {
		return contracts.GenerateSource{}, errors.New("model entry and snapshot key are required")
	}
	return request, nil
}
