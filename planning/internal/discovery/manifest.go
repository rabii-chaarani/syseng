package discovery

import (
	"bytes"
	"encoding/json"
	"fmt"
)

type generatedManifest struct {
	Model        string               `json:"model"`
	NativeReplay *bool                `json:"nativeReplay"`
	Files        map[string]string    `json:"files"`
	Verification []verificationRecord `json:"verification"`
}

type verificationRecord struct {
	ID           string   `json:"id"`
	Model        string   `json:"model"`
	Owner        []string `json:"owner"`
	Path         []string `json:"path"`
	Procedure    string   `json:"procedure"`
	Requirements []string `json:"requirements"`
	GoTestPassed *bool    `json:"goTestPassed"`
}

func decodeManifest(data []byte) (generatedManifest, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return generatedManifest{}, nil
	}
	fields, err := manifestFields(data)
	if err != nil {
		return generatedManifest{}, fmt.Errorf("invalid generated Go manifest: %w", err)
	}
	verification, ok := fields["verification"]
	if !ok || bytes.Equal(bytes.TrimSpace(verification), []byte("null")) {
		return generatedManifest{}, fmt.Errorf("generated Go manifest verification must be an array")
	}
	data, err = json.Marshal(fields)
	if err != nil {
		return generatedManifest{}, fmt.Errorf("encode generated Go manifest: %w", err)
	}
	var parsed generatedManifest
	if err := json.Unmarshal(data, &parsed); err != nil {
		return generatedManifest{}, fmt.Errorf("invalid generated Go manifest: %w", err)
	}
	return parsed, nil
}
