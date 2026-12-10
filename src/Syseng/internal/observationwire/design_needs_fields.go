package observationwire

import (
	"bytes"
	"encoding/json"
	"errors"
)

func checkDesignNeedsFields(raw json.RawMessage) error {
	if raw == nil {
		return nil
	}
	fields, err := ExactJSONFields(raw, "problemContext", "affectedStakeholders", "desiredOutcomes",
		"rationale", "examples", "signsOfSuccess", "knownConstraints", "openQuestions")
	if err != nil {
		return err
	}
	for name, value := range fields {
		if name == "problemContext" {
			if bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
				return errors.New("design problem context cannot be null")
			}
			continue
		}
		if err := checkDesignMaterialReferences(value); err != nil {
			return err
		}
	}
	return nil
}
