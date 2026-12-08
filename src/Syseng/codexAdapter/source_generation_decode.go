package codexAdapter

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func decodeSourceGenerationRequest(tool string, arguments json.RawMessage) (contracts.GenerateSource, error) {
	fields, err := exactJSONFields(arguments, "model", "targetLanguage")
	if err != nil {
		return contracts.GenerateSource{}, fmt.Errorf("decode %s arguments: %w", tool, err)
	}
	if !validJSONUnicode(arguments) {
		return contracts.GenerateSource{}, fmt.Errorf("decode %s arguments: malformed Unicode", tool)
	}
	if model, ok := fields["model"]; ok {
		if _, err := exactJSONFields(model, "modelEntry", "snapshotKey"); err != nil {
			return contracts.GenerateSource{}, fmt.Errorf("decode %s model selection: %w", tool, err)
		}
	}
	language, present := fields["targetLanguage"]
	if !present || bytes.Equal(bytes.TrimSpace(language), []byte("null")) {
		return contracts.GenerateSource{}, errors.New("target language must be a JSON string")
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
