package modeladapter

import (
	"errors"
	"fmt"
)

func (m *scenarioAPIModel) inputSpec(input apiElement) (scenarioInputSpec, error) {
	if (input.Direction != "in" && input.Direction != "inout") || input.Name == "" {
		return scenarioInputSpec{}, errors.New("OpenSysML scenario input projection is incomplete")
	}
	typeName, err := m.typeName(input.TypedBy)
	if err != nil {
		return scenarioInputSpec{}, fmt.Errorf("scenario input %s: %w", input.Name, err)
	}
	minimum, maximum, err := m.inputMultiplicity(input)
	if err != nil {
		return scenarioInputSpec{}, err
	}
	hasDefault, err := m.hasValidatedDefault(input)
	if err != nil {
		return scenarioInputSpec{}, err
	}
	unique := input.IsUnique == nil || *input.IsUnique
	return scenarioInputSpec{name: input.Name, typeName: typeName, minimum: minimum, maximum: maximum, unique: unique, hasDefault: hasDefault}, nil
}
