package observationwire

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func validateSourceGenerationFields(tool string, fields map[string]json.RawMessage) error {
	if model, ok := fields["model"]; ok {
		if _, err := ExactJSONFields(model, "modelEntry", "snapshotKey"); err != nil {
			return fmt.Errorf("decode %s model selection: %w", tool, err)
		}
	}
	language, present := fields["targetLanguage"]
	if !present || bytes.Equal(bytes.TrimSpace(language), []byte("null")) {
		return errors.New("target language must be a JSON string")
	}
	return nil
}

func SourceGenerationFingerprint(request contracts.GenerateSource) (string, error) {
	return CatalogFingerprint(SourceGenerationOperation, request)
}

// CatalogFingerprint binds an independently decoded typed call to its catalog operation.
func CatalogFingerprint(operation string, request contracts.AgentCall) (string, error) {
	encoded, err := json.Marshal(request)
	if err != nil {
		return "", err
	}
	input := make([]byte, 0, len(operation)+1+len(encoded))
	input = append(input, operation...)
	input = append(input, 0)
	input = append(input, encoded...)
	digest := sha256.Sum256(input)
	return hex.EncodeToString(digest[:]), nil
}
