package modeladapter

import (
	"encoding/json"
	"errors"
	"fmt"
)

func (m *scenarioAPIModel) typeName(data json.RawMessage) (string, error) {
	references, err := apiReferences(data)
	if err != nil {
		return "", err
	}
	if len(references) != 1 {
		return "", errors.New("input must have exactly one declared type")
	}
	name := m.typeNames[references[0].ID]
	if name == "" {
		return "", errors.New("input type is absent from the OpenSysML projection")
	}
	return name, nil
}

func apiReferences(data json.RawMessage) ([]apiReference, error) {
	var references []apiReference
	if err := json.Unmarshal(data, &references); err == nil && references != nil {
		return references, nil
	}
	var reference apiReference
	if err := json.Unmarshal(data, &reference); err != nil {
		return nil, fmt.Errorf("decode OpenSysML reference: %w", err)
	}
	if reference.ID == "" {
		return nil, errors.New("OpenSysML reference is missing its identifier")
	}
	return []apiReference{reference}, nil
}
