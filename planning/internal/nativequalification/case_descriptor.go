package nativequalification

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
)

type caseIdentity struct {
	ID      string `json:"id"`
	UseCase string `json:"useCase"`
}

// descriptorIdentity decodes only the identity fields and lets the caller keep
// the complete original record, including descriptor-specific extensions.
func descriptorIdentity(raw json.RawMessage) (string, string, error) {
	var identity caseIdentity
	if err := jsonv2.Unmarshal(raw, &identity); err != nil {
		return "", "", fmt.Errorf("verification case descriptor must be an object: %w", err)
	}
	if identity.ID == "" || identity.UseCase == "" {
		return "", "", fmt.Errorf("verification case descriptor requires id and useCase")
	}
	return identity.ID, identity.UseCase, nil
}
