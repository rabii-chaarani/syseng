package modeladapter

import (
	"encoding/json"
	"errors"
)

func (m *scenarioAPIModel) bound(reference apiReference, defaultValue int, infinityAllowed bool) (int, error) {
	if reference.ID == "" {
		return defaultValue, nil
	}
	bound, ok := m.byID[reference.ID]
	if !ok {
		return 0, errors.New("bound is absent from the OpenSysML projection")
	}
	if bound.Type == "LiteralInfinity" && infinityAllowed {
		return -1, nil
	}
	if bound.Type != "LiteralInteger" || len(bound.Value) == 0 {
		return 0, errors.New("bound is not an integer literal")
	}
	var value int64
	if err := json.Unmarshal(bound.Value, &value); err != nil || value < 0 {
		return 0, errors.New("bound is not a non-negative integer")
	}
	return int(value), nil
}
