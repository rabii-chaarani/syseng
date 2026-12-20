package main

import (
	"bytes"
	"encoding/json"
	"fmt"
)

func manifestModelRevision(manifest []byte) (string, error) {
	var pin struct {
		Model string `json:"model"`
	}
	if len(bytes.TrimSpace(manifest)) == 0 {
		return "", nil
	}
	if err := json.Unmarshal(manifest, &pin); err != nil {
		return "", fmt.Errorf("read generated Go manifest model pin: %w", err)
	}
	return pin.Model, nil
}

func combineUnresolved(existing, additional string) string {
	if existing == "" {
		return additional
	}
	return existing + "; " + additional
}
